package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func newCheckoutServer() *Server {
	return NewServer().
		Auth(func(ctx context.Context, creds AuthCredentials) (context.Context, error) {
			if !strings.HasPrefix(creds.BasicAuthUsername, "sk_test_") {
				return nil, &APIError{ErrorCode: http.StatusUnauthorized, Description: "missing sk_test_ secret key"}
			}
			return ctx, nil
		}).
		CreateCheckoutSession(func(_ context.Context, req CreateCheckoutSessionRequest) (CreateCheckoutSessionResponse, error) {
			if req.Amount <= 0 {
				return CreateCheckoutSessionResponse{}, NewStatusError(http.StatusBadRequest, StripeError{
					Code:    "parameter_invalid_integer",
					Message: "amount must be strictly positive",
				})
			}
			id := "cs_test_default"
			if req.IdempotencyKey != nil && *req.IdempotencyKey != "" {
				id = "cs_test_" + *req.IdempotencyKey
			}
			reqID := "req_" + id
			return CreateCheckoutSessionResponse{
				RequestID: &reqID,
				CheckoutSession: CheckoutSession{
					ID:            id,
					URL:           fmt.Sprintf("https://checkout.example.test/pay/%s", id),
					CustomerEmail: req.CustomerEmail,
					Amount:        req.Amount,
					Currency:      req.Currency,
				},
			}, nil
		})
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: BasicAuthTransport{Base: http.DefaultTransport, Username: "sk_test_demo"},
	})
	log.Fatal(http.ListenAndServe(":8082", newCheckoutServer()))
}
