package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"time"

	"github.com/poorna-9/payment/internal/repository"
)

const otpTTL = 5 * time.Minute

type OTPService struct {
	otpRepo *repository.OTPRepository
}

func NewOTPService(otpRepo *repository.OTPRepository) *OTPService {
	return &OTPService{otpRepo: otpRepo}
}

func generateOTPCode() string {
	b := make([]byte, 6)
	rand.Read(b)
	out := make([]byte, 6)
	for i, v := range b {
		out[i] = byte('0' + int(v)%10)
	}
	return string(out)
}

func (s *OTPService) GenerateAndSend(ctx context.Context, phoneNumber, orderID, cardNumber string) (string, error) {
	reference := "otp_" + randomHex(8)
	data := repository.OTPData{
		OrderID:    orderID,
		CardNumber: cardNumber,
		Code:       generateOTPCode(),
	}
	if err := s.otpRepo.Store(ctx, reference, data, otpTTL); err != nil {
		return "", fmt.Errorf("store otp: %w", err)
	}

	log.Printf("[OTP SIMULATED SEND] to=%s order=%s code=%s", phoneNumber, orderID, data.Code)

	return reference, nil
}

func (s *OTPService) Verify(ctx context.Context, reference, code string) (*repository.OTPData, error) {
	data, err := s.otpRepo.Get(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired otp")
	}
	if data.Code != code {
		return nil, fmt.Errorf("incorrect otp")
	}
	_ = s.otpRepo.Delete(ctx, reference)
	return data, nil
}
