// examples/rest-openapi/main_test.go
package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTasksServerAndWebhook(t *testing.T) {
	// Unregistered handlers return 501 Not Implemented instead of 404
	rec501 := httptest.NewRecorder()
	NewServer().ServeHTTP(rec501, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"x"}`)))
	if rec501.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", rec501.Code)
	}

	var gotWebhookID string
	srv := NewServer().
		CreateTask(func(_ context.Context, req CreateTaskRequest) (CreateTaskResponse, error) {
			done := req.Done != nil && *req.Done
			return CreateTaskResponse{Task: Task{ID: "t_1", Title: req.Title, Done: done}}, nil
		}).
		Webhook("s3cr3t", func(_ context.Context, evt *Task) error {
			gotWebhookID = evt.ID
			return nil
		})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL

	resp, err := cli.CreateTask(context.Background(), CreateTaskRequest{Title: "Ship examples", Done: new(true)})
	if err != nil || resp.ID != "t_1" || !resp.Done {
		t.Fatalf("CreateTask failed: resp=%+v err=%v", resp, err)
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"id":"t_9","title":"Done","done":true}`))
	req.Header.Set("X-Webhook-Secret", "s3cr3t")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotWebhookID != "t_9" {
		t.Fatalf("webhook failed: status=%d gotID=%q", rec.Code, gotWebhookID)
	}
	_ = errors.As
}
