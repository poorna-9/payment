package models

import "time"

type TxStatus string

const (
	TxApproved TxStatus = "APPROVED"
	TxDeclined TxStatus = "DECLINED"
)

type Transaction struct {
	ID          string
	OrderID     string
	CardNumber  string
	MerchantID  string
	AmountCents int64
	Status      TxStatus
	Reason      string
	Network     Network
	CreatedAt   time.Time
}
