package models

import "time"

type OrderStatus string

const (
	OrderCreated OrderStatus = "CREATED"
	OrderPaid    OrderStatus = "PAID"
	OrderFailed  OrderStatus = "FAILED"
)

type Order struct {
	ID          string `gorm:"primaryKey"`
	MerchantID  string
	AmountCents int64
	Currency    string
	Receipt     string
	Status      OrderStatus
	CreatedAt   time.Time
	CallbackURL string
}
