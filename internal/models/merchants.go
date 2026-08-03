package models

type Merchant struct {
	ID                string `gorm:"primaryKey"`
	Name              string
	APIKey            string `gorm:"uniqueIndex"`
	SecretKey         string
	ClearingAccountID string
	WebhookURL        string
}
