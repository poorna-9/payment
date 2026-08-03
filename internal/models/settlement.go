package models

import "time"

type SettlementStatus string

const (
	SettlementPending   SettlementStatus = "PENDING"
	SettlementCompleted SettlementStatus = "COMPLETED"
	SettlementFailed    SettlementStatus = "FAILED"
)

type Settlement struct {
	ID          string `gorm:"primaryKey"`
	MerchantID  string
	AmountCents int64
	PeriodStart time.Time
	PeriodEnd   time.Time
	Status      SettlementStatus
	CreatedAt   time.Time
	SettledAt   *time.Time
}
