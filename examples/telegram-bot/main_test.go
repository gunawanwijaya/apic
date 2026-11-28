package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestBotHandler_Mockgen(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := NewMockAPI(ctrl)

	mock.EXPECT().
		SendMessage(gomock.Any(), SendMessageRequest{
			ChatID:          &Int64OrString{Int64: new(int64(42))},
			Text:            "echo: ping",
			ReplyParameters: &ReplyParameters{MessageID: new(int64(7))},
		}).
		Return(SendMessageResponse{
			Message: Message{MessageID: 8, Chat: Chat{ID: 42, Type: "private"}, Text: new("echo: ping")},
		}, nil)

	bot := &BotHandler{API: mock}
	err := bot.HandleUpdate(context.Background(), &Update{
		UpdateID: 10,
		Message: &Message{
			MessageID: 7,
			Chat:      Chat{ID: 42, Type: "private"},
			Text:      new("ping"),
		},
	})
	if err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
}

func TestWireRoundTrip_FluentServerAndWebhook(t *testing.T) {
	// 1. Unwired GetMe returns 501 Not Implemented (not 404)
	unwired := httptest.NewServer(NewServer())
	defer unwired.Close()
	unwiredHC := unwired.Client()
	unwiredHC.Transport = ServerVarTransport{
		Base: unwiredHC.Transport,
		Vars: map[string]string{"token": "123:TOK"},
	}
	unwiredCli := NewClient(unwiredHC)
	unwiredCli.BaseURL = unwired.URL + "/bot{token}"

	_, err := unwiredCli.GetMe(context.Background(), GetMeRequest{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotImplemented {
		t.Fatalf("expected 501 APIError for unwired GetMe, got %v", err)
	}

	// 2. Chained Server + Webhook + Multipart upload round-trip
	var gotToken string
	var gotBytes []byte
	srv := NewServer().
		SendPhoto(func(ctx context.Context, req SendPhotoRequest) (SendPhotoResponse, error) {
			gotToken = ServerAuthToken(ctx)
			if req.Photo.InputFile != nil {
				gotBytes, _ = io.ReadAll(req.Photo.InputFile)
			}
			return SendPhotoResponse{
				Message: Message{MessageID: 99, Chat: Chat{ID: *req.ChatID.Int64, Type: "private"}},
			}, nil
		})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	hc := ts.Client()
	hc.Transport = ServerVarTransport{
		Base: hc.Transport,
		Vars: map[string]string{"token": "123:SECRET_TOKEN"},
	}
	cli := NewClient(hc)
	cli.BaseURL = ts.URL + "/bot{token}"

	srv.Webhook("wh_secret", (&BotHandler{API: cli}).HandleUpdate)

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{
		"update_id": 1,
		"message": {"message_id": 5, "date": 1700000000, "chat": {"id": 77, "type": "private"}, "text": "/photo"}
	}`))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "wh_secret")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("webhook status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotToken != "123:SECRET_TOKEN" {
		t.Fatalf("expected path token 123:SECRET_TOKEN, got %q", gotToken)
	}
	if string(gotBytes) != "hello from apic" {
		t.Fatalf("expected uploaded bytes %q, got %q", "hello from apic", string(gotBytes))
	}
}
