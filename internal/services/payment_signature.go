// services/payment_signature.go
package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"

	"github.com/poorna-9/payment/internal/models"
)

func signPaymentResult(orderID, paymentID string, status models.TxStatus, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(orderID + "|" + paymentID + "|" + string(status)))
	return hex.EncodeToString(mac.Sum(nil))
}

func verifyPaymentSignature(orderID, paymentID string, status models.TxStatus, secret, provided string) bool {
	expected := signPaymentResult(orderID, paymentID, status, secret)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}
