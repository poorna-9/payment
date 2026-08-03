package config

import (
	"log"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(cfg *Config) *redis.Client {
	db, err := strconv.Atoi(cfg.RedisDB)
	if err != nil {
		log.Fatalf("invalid REDIS_DB value: %v", err)
	}
	return redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       db,
	})
}
