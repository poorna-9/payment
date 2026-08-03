// services/webhook.go
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/poorna-9/payment/internal/models"
)

var webhookHTTPClient = &http.Client{Timeout: 10 * time.Second}

const (
	webhookMaxAttempts = 3
	webhookRetryDelay  = 2 * time.Second
)

type WebhookEvent struct {
	Event       string          `json:"event"`
	OrderID     string          `json:"order_id"`
	PaymentID   string          `json:"payment_id"`
	Status      models.TxStatus `json:"status"`
	AmountCents int64           `json:"amount_cents"`
	Currency    string          `json:"currency"`
	Reason      string          `json:"reason,omitempty"`
	Signature   string          `json:"signature"`
	CreatedAt   time.Time       `json:"created_at"`
}

func sendPaymentWebhook(webhookURL string, event WebhookEvent) {
	if webhookURL == "" {
		return
	}

	go func() {
		body, err := json.Marshal(event)
		if err != nil {
			log.Printf("[WEBHOOK] marshal failed order=%s: %v", event.OrderID, err)
			return
		}

		for attempt := 1; attempt <= webhookMaxAttempts; attempt++ {
			if err := postWebhook(webhookURL, body, event.Signature); err != nil {
				log.Printf("[WEBHOOK] delivery attempt %d/%d failed order=%s url=%s: %v",
					attempt, webhookMaxAttempts, event.OrderID, webhookURL, err)
				if attempt < webhookMaxAttempts {
					time.Sleep(webhookRetryDelay)
				}
				continue
			}
			log.Printf("[WEBHOOK] delivered order=%s payment=%s status=%s url=%s",
				event.OrderID, event.PaymentID, event.Status, webhookURL)
			return
		}
		log.Printf("[WEBHOOK] gave up after %d attempts order=%s url=%s",
			webhookMaxAttempts, event.OrderID, webhookURL)
	}()
}

func postWebhook(webhookURL string, body []byte, signature string) error {
	ctx, cancel := context.WithTimeout(context.Background(), webhookHTTPClient.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", signature)

	resp, err := webhookHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhookStatusError{status: resp.StatusCode}
	}
	return nil
}

type webhookStatusError struct{ status int }

func (e *webhookStatusError) Error() string {
	return "non-2xx webhook response: " + http.StatusText(e.status)
}
