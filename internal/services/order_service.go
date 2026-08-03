package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
)

const checkoutSessionTTL = 1 * time.Hour

type OrderService struct {
	orderRepo    *repository.OrderRepository
	merchantRepo *repository.MerchantRepository
	sessionRepo  *repository.SessionRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, merchantRepo *repository.MerchantRepository, sessionRepo *repository.SessionRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, merchantRepo: merchantRepo, sessionRepo: sessionRepo}
}

type CreateOrderResult struct {
	Order     *models.Order
	SessionID string
}

func (s *OrderService) CreateOrder(ctx context.Context, apiKey, apiSecret string, amountCents int64, currency, receipt, callbackURL string) (*CreateOrderResult, error) {
	merchant, err := s.merchantRepo.GetMerchantByAPIKey(apiKey)
	if err != nil {
		return nil, errors.New("invalid api key")
	}
	if subtle.ConstantTimeCompare([]byte(merchant.SecretKey), []byte(apiSecret)) != 1 {
		return nil, errors.New("invalid api secret")
	}
	if amountCents <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if callbackURL == "" {
		return nil, errors.New("callback_url is required")
	}

	order := &models.Order{
		ID:          "order_" + randomHex(10),
		MerchantID:  merchant.ID,
		AmountCents: amountCents,
		Currency:    currency,
		Receipt:     receipt,
		CallbackURL: callbackURL,
		Status:      models.OrderCreated,
		CreatedAt:   time.Now(),
	}
	if err := s.orderRepo.CreateOrder(order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	sessionID := uuid.NewString()
	if err := s.sessionRepo.CreateSession(ctx, sessionID, order.ID, checkoutSessionTTL); err != nil {
		return nil, fmt.Errorf("create checkout session: %w", err)
	}

	return &CreateOrderResult{Order: order, SessionID: sessionID}, nil
}

func (s *OrderService) GetOrder(orderID string) (*models.Order, error) {
	return s.orderRepo.GetOrderByID(orderID)
}

func (s *OrderService) ValidateCheckoutSession(ctx context.Context, orderID, sessionID string) (*models.Order, error) {
	storedOrderID, err := s.sessionRepo.GetOrderID(ctx, sessionID)
	if err != nil {
		return nil, errors.New("invalid or expired session")
	}
	if storedOrderID != orderID {
		return nil, errors.New("session does not match order")
	}

	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	if order.Status != models.OrderCreated {
		return nil, fmt.Errorf("order is not payable (status: %s)", order.Status)
	}
	return order, nil
}
