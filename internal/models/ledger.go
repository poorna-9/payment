package models

import "time"

type EntryType string

const (
	Debit  EntryType = "DEBIT"
	Credit EntryType = "CREDIT"
)

type LedgerEntry struct {
	ID            string
	TransactionID string
	AccountID     string
	Type          EntryType
	AmountCents   int64
	SettlementID  *string
	CreatedAt     time.Time
}
