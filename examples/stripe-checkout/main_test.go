package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStripeFormUrlencodedBasicAuthAndResponseHeader(t *testing.T) {
	ts := httptest.NewServer(newCheckoutServer())
	defer ts.Close()

	cli := NewClient(&http.Client{
		Transport: BasicAuthTransport{
			Base:     ts.Client().Transport,
			Username: "sk_test_12345",
			Password: "",
		},
	})
	cli.BaseURL = ts.URL
	ctx := context.Background()

	idem := "order_42"
	email := "buyer@example.com"
	res, err := cli.CreateCheckoutSession(ctx, CreateCheckoutSessionRequest{
		IdempotencyKey: &idem,
		SuccessURL:     "https://merchant.example.test/thanks",
		CustomerEmail:  &email,
		Amount:         2500,
		Currency:       "usd",
	})
	if err != nil {
		t.Fatalf("CreateCheckoutSession failed: %v", err)
	}
	if res.ID != "cs_test_order_42" || res.CustomerEmail == nil || *res.CustomerEmail != email {
		t.Fatalf("unexpected session payload: %+v", res)
	}
	if res.RequestID == nil || *res.RequestID != "req_cs_test_order_42" {
		t.Fatalf("expected typed Request-Id response header, got %+v", res.RequestID)
	}

	// Negative amount triggers typed 400 StatusError[StripeError]
	_, err = cli.CreateCheckoutSession(ctx, CreateCheckoutSessionRequest{
		SuccessURL: "https://merchant.example.test/thanks",
		Amount:     -100,
		Currency:   "usd",
	})
	var sErr *StatusError[StripeError]
	if !errors.As(err, &sErr) || sErr.StatusCode != http.StatusBadRequest || sErr.Body.Code != "parameter_invalid_integer" {
		t.Fatalf("expected *StatusError[StripeError](400), got %T (%v)", err, err)
	}
}
