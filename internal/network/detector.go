package network

import (
	"strings"

	"github.com/poorna-9/payment/internal/models"
)

func DetectNetwork(cardNumber string) models.Network {
	switch {
	case strings.HasPrefix(cardNumber, "9"):
		return models.NetworkOurs
	case strings.HasPrefix(cardNumber, "4"):
		return models.NetworkVisa
	case isMastercardBIN(cardNumber):
		return models.NetworkMastercard
	case isRuPayBIN(cardNumber):
		return models.NetworkRupay
	default:
		return models.Network("UNKNOWN")
	}
}

func isMastercardBIN(cardNumber string) bool {
	if len(cardNumber) < 4 {
		return false
	}
	prefix2 := cardNumber[:2]
	prefix4 := cardNumber[:4]
	return (prefix2 >= "51" && prefix2 <= "55") || (prefix4 >= "2221" && prefix4 <= "2720")
}

func isRuPayBIN(cardNumber string) bool {
	if len(cardNumber) < 3 {
		return false
	}
	prefix2 := cardNumber[:2]
	prefix3 := cardNumber[:3]
	return prefix2 == "60" || prefix2 == "65" || prefix2 == "81" || prefix2 == "82" || prefix3 == "508"
}
