package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const otpKeyPrefix = "payment_otp:"

type OTPData struct {
	OrderID    string `json:"order_id"`
	CardNumber string `json:"card_number"`
	Code       string `json:"code"`
}

type OTPRepository struct {
	client *redis.Client
}

func NewOTPRepository(client *redis.Client) *OTPRepository {
	return &OTPRepository{client: client}
}

func (r *OTPRepository) Store(ctx context.Context, reference string, data OTPData, ttl time.Duration) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, otpKeyPrefix+reference, bytes, ttl).Err()
}

func (r *OTPRepository) Get(ctx context.Context, reference string) (*OTPData, error) {
	val, err := r.client.Get(ctx, otpKeyPrefix+reference).Result()
	if errors.Is(err, redis.Nil) {
		return nil, errors.New("otp reference not found or expired")
	}
	if err != nil {
		return nil, err
	}
	var data OTPData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *OTPRepository) Delete(ctx context.Context, reference string) error {
	return r.client.Del(ctx, otpKeyPrefix+reference).Err()
}
