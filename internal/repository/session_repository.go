package repository

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const sessionKeyPrefix = "checkout_session:"

type SessionRepository struct {
	client *redis.Client
}

func NewSessionRepository(client *redis.Client) *SessionRepository {
	return &SessionRepository{client: client}
}

func (r *SessionRepository) CreateSession(ctx context.Context, sessionID, orderID string, ttl time.Duration) error {
	return r.client.Set(ctx, sessionKeyPrefix+sessionID, orderID, ttl).Err()
}

func (r *SessionRepository) GetOrderID(ctx context.Context, sessionID string) (string, error) {
	orderID, err := r.client.Get(ctx, sessionKeyPrefix+sessionID).Result()
	if errors.Is(err, redis.Nil) {
		return "", errors.New("session not found or expired")
	}
	if err != nil {
		return "", err
	}
	return orderID, nil
}
