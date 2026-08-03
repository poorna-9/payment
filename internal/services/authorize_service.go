package service

import (
	"context"
	"fmt"
	"time"

	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/network"

	"github.com/poorna-9/payment/internal/repository"

	"gorm.io/gorm"
)

type AuthorizationService struct {
	db              *gorm.DB
	orderRepo       *repository.OrderRepository
	cardRepo        *repository.CardRepository
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
	merchantRepo    *repository.MerchantRepository
	otpService      *OTPService
}

func NewAuthorizationService(
	db *gorm.DB,
	orderRepo *repository.OrderRepository,
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
	merchantRepo *repository.MerchantRepository,
	otpService *OTPService,
) *AuthorizationService {
	return &AuthorizationService{db, orderRepo, cardRepo, accountRepo, transactionRepo, merchantRepo, otpService}
}

type AuthorizeRequest struct {
	OrderID     string
	CardNumber  string
	CVV         string
	ExpiryMonth int
	ExpiryYear  int
}

type AuthorizeResult struct {
	PaymentID    string
	OrderID      string
	Status       models.TxStatus
	Reason       string
	OTPReference string
	RedirectURL  string
}

const TxOTPRequired models.TxStatus = "OTP_REQUIRED"

func (s *AuthorizationService) Authorize(req AuthorizeRequest) (*AuthorizeResult, error) {
	order, err := s.orderRepo.GetOrderByID(req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}
	if order.Status != models.OrderCreated {
		return nil, fmt.Errorf("order %s is not payable (status=%s)", order.ID, order.Status)
	}

	detectedNetwork := network.DetectNetwork(req.CardNumber)
	if detectedNetwork != models.NetworkOurs {
		// return s.authorizeExternal(order, req, detectedNetwork)
	}

	card, err := s.cardRepo.GetCardByNumber(req.CardNumber)
	if err != nil {
		return s.decline(order, req.CardNumber, detectedNetwork, "card not found")
	}
	if card.CVV != req.CVV || card.ExpiryMonth != req.ExpiryMonth || card.ExpiryYear != req.ExpiryYear {
		return s.decline(order, card.Number, detectedNetwork, "card details do not match")
	}
	if card.Status != models.CardActive {
		return s.decline(order, card.Number, detectedNetwork, "card is not active")
	}
	account, err := s.accountRepo.GetAccountByID(card.AccountID)
	if err != nil {
		return s.decline(order, card.Number, detectedNetwork, "account not found")
	}
	if account.BalanceCents < order.AmountCents {
		return s.decline(order, card.Number, detectedNetwork, "insufficient funds")
	}
	if account.PhoneNumber == "" {
		return s.decline(order, card.Number, detectedNetwork, "no registered phone number for otp")
	}

	reference, err := s.otpService.GenerateAndSend(context.Background(), account.PhoneNumber, order.ID, card.Number)
	if err != nil {
		return nil, fmt.Errorf("send otp: %w", err)
	}

	return &AuthorizeResult{
		OrderID:      order.ID,
		Status:       TxOTPRequired,
		OTPReference: reference,
	}, nil
}

func (s *AuthorizationService) ConfirmPayment(ctx context.Context, otpReference, code string) (*AuthorizeResult, error) {
	data, err := s.otpService.Verify(ctx, otpReference, code)
	if err != nil {
		return nil, err
	}

	order, err := s.orderRepo.GetOrderByID(data.OrderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}
	if order.Status != models.OrderCreated {
		return nil, fmt.Errorf("order %s is not payable (status=%s)", order.ID, order.Status)
	}

	card, err := s.cardRepo.GetCardByNumber(data.CardNumber)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}
	account, err := s.accountRepo.GetAccountByID(card.AccountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if account.BalanceCents < order.AmountCents {
		return s.decline(order, card.Number, card.Network, "insufficient funds")
	}
	merchant, err := s.merchantRepo.GetMerchantByID(order.MerchantID)
	if err != nil {
		return nil, fmt.Errorf("merchant not found: %w", err)
	}

	paymentID := "pay_" + randomHex(8)
	now := time.Now()

	err = s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.Account{}).
			Where("id = ?", account.ID).
			Update("balance_cents", gorm.Expr("balance_cents - ?", order.AmountCents)).Error
		if err != nil {
			return err
		}
		newerr := tx.Model(&models.Account{}).
			Where("id = ?", merchant.ClearingAccountID).
			Update("balance_cents", gorm.Expr("balance_cents + ?", order.AmountCents)).Error
		if newerr != nil {
			return newerr
		}
		entries := []*models.LedgerEntry{
			{
				ID:            "ledg_" + randomHex(8),
				TransactionID: paymentID,
				AccountID:     account.ID,
				Type:          models.Debit,
				AmountCents:   order.AmountCents,
				CreatedAt:     now,
			},
			{
				ID:            "ledg_" + randomHex(8),
				TransactionID: paymentID,
				AccountID:     merchant.ClearingAccountID,
				Type:          models.Credit,
				AmountCents:   order.AmountCents,
				CreatedAt:     now,
			},
		}
		if err := tx.Create(&entries).Error; err != nil {
			return err
		}
		payment := &models.Transaction{
			ID:          paymentID,
			OrderID:     order.ID,
			CardNumber:  card.Number,
			MerchantID:  merchant.ID,
			AmountCents: order.AmountCents,
			Status:      models.TxApproved,
			Network:     card.Network,
			CreatedAt:   now,
		}
		if err := tx.Create(payment).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Order{}).
			Where("id = ?", order.ID).
			Update("status", models.OrderPaid).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("confirm payment: %w", err)
	}
	signature := signPaymentResult(order.ID, paymentID, models.TxApproved, merchant.SecretKey)
	redirectURL := fmt.Sprintf("%s?order_id=%s&payment_id=%s&status=%s&signature=%s",
		order.CallbackURL, order.ID, paymentID, models.TxApproved, signature)

	sendPaymentWebhook(merchant.WebhookURL, WebhookEvent{
		Event:       "payment.approved",
		OrderID:     order.ID,
		PaymentID:   paymentID,
		Status:      models.TxApproved,
		AmountCents: order.AmountCents,
		Currency:    order.Currency,
		Signature:   signature,
		CreatedAt:   now,
	})

	return &AuthorizeResult{PaymentID: paymentID, OrderID: order.ID, Status: models.TxApproved, RedirectURL: redirectURL}, nil
}

func (s *AuthorizationService) decline(order *models.Order, cardNumber string, net models.Network, reason string) (*AuthorizeResult, error) {
	paymentID := "pay_" + randomHex(8)
	txRecord := &models.Transaction{
		ID:          paymentID,
		OrderID:     order.ID,
		CardNumber:  cardNumber,
		MerchantID:  order.MerchantID,
		AmountCents: order.AmountCents,
		Status:      models.TxDeclined,
		Reason:      reason,
		Network:     net,
		CreatedAt:   time.Now(),
	}
	_ = s.transactionRepo.CreateTransaction(txRecord)

	var redirectURL string
	if merchant, merr := s.merchantRepo.GetMerchantByID(order.MerchantID); merr == nil {
		signature := signPaymentResult(order.ID, paymentID, models.TxDeclined, merchant.SecretKey)
		redirectURL = fmt.Sprintf("%s?order_id=%s&payment_id=%s&status=%s&signature=%s",
			order.CallbackURL, order.ID, paymentID, models.TxDeclined, signature)

		sendPaymentWebhook(merchant.WebhookURL, WebhookEvent{
			Event:       "payment.declined",
			OrderID:     order.ID,
			PaymentID:   paymentID,
			Status:      models.TxDeclined,
			AmountCents: order.AmountCents,
			Currency:    order.Currency,
			Reason:      reason,
			Signature:   signature,
			CreatedAt:   txRecord.CreatedAt,
		})
	}

	return &AuthorizeResult{
		PaymentID:   paymentID,
		OrderID:     order.ID,
		Status:      models.TxDeclined,
		Reason:      reason,
		RedirectURL: redirectURL,
	}, nil
}
