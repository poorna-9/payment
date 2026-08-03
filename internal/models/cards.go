package models

type Network string

const (
	NetworkOurs       Network = "OURS"
	NetworkVisa       Network = "VISA"
	NetworkMastercard Network = "MASTERCARD"
	NetworkAmex       Network = "AMEX"
	NetworkRupay      Network = "RUPAY"
)

type CardStatus string

const (
	CardActive  CardStatus = "ACTIVE"
	CardBlocked CardStatus = "BLOCKED"
)

type cardtype string

const (
	CardTypeCredit cardtype = "CREDIT"
	CardTypeDebit  cardtype = "DEBIT"
)

type Card struct {
	Number      string
	CVV         string
	ExpiryMonth int
	ExpiryYear  int
	AccountID   string
	Network     Network
	CardType    cardtype
	Status      CardStatus
}
