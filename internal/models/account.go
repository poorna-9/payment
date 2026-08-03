package models

type Branch struct {
	ID       string `gorm:"primaryKey"`
	Name     string
	Address  string
	District string
	State    string
	Country  string
	Code     string
	IFSC     string
	MICR     string
	Contact  string
	Email    string
}

type Account struct {
	ID           string `gorm:"primaryKey" json:"id"`
	BranchID     string `json:"branch_id"`
	OwnerName    string `json:"owner_name"`
	BalanceCents int64  `json:"balance_cents"`
	PhoneNumber  string
}
