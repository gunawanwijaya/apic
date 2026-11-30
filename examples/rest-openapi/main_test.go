package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRESTCRUDAuthStreamingEnumsAndWebhook(t *testing.T) {
	// 1. Unwired GET /tasks returns 501 Not Implemented instead of 404
	rec501 := httptest.NewRecorder()
	NewServer(Handlers{}).ServeHTTP(rec501, httptest.NewRequest(http.MethodGet, "/tasks", nil))
	if rec501.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501 for unwired GET /tasks, got %d", rec501.Code)
	}

	var gotWebhookID string
	h := newTasksHandlers()
	h.WebhookSecret = "s3cr3t"
	h.Webhook = func(_ context.Context, evt *Task) error {
		gotWebhookID = evt.ID
		return nil
	}
	srv := NewServer(h)

	// 2. Verify POST /tasks enforces Bearer auth (401 without token, 201 with token)
	rec401 := httptest.NewRecorder()
	srv.ServeHTTP(rec401, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"No auth"}`)))
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rec401.Code)
	}

	rec201 := httptest.NewRecorder()
	req201 := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Wire check"}`))
	req201.Header.Set("Authorization", "Bearer demo-token")
	req201.Header.Set("Idempotency-Key", "k1")
	srv.ServeHTTP(rec201, req201)
	if rec201.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d (%s)", rec201.Code, rec201.Body.String())
	}

	ts := httptest.NewServer(srv)
	defer ts.Close()
	baseRT := ts.Client().Transport
	ctx := context.Background()

	// 3. Public /health route works without credentials
	pubCli := NewClient(&http.Client{Transport: baseRT})
	pubCli.BaseURL = ts.URL
	if h, err := pubCli.Health(ctx, HealthRequest{}); err != nil || h.Result != "ok" {
		t.Fatalf("public Health failed: %+v err=%v", h, err)
	}

	// 4. Authenticated client using generated BearerAuthTransport
	cli := NewClient(&http.Client{
		Transport: BearerAuthTransport{Base: baseRT, Token: "demo-token"},
	})
	cli.BaseURL = ts.URL

	created, err := cli.CreateTask(ctx, CreateTaskRequest{
		IdempotencyKey: new("abc/123"),
		CreateTaskInput: CreateTaskInput{
			Title:    "Ship v0.3",
			Done:     new(false),
			Priority: new(TaskPriorityHigh),
			Assignee: nil,
			Labels:   map[string]string{"milestone": "v0.3"},
		},
	})
	if err != nil || created.ID != "idem_abc/123" || created.Priority != TaskPriorityHigh || created.Assignee != nil {
		t.Fatalf("CreateTask failed: %+v err=%v", created, err)
	}

	// 5. GetTask with URL-escaped path param ("idem_abc/123")
	fetched, err := cli.GetTask(ctx, GetTaskRequest{ID: created.ID})
	if err != nil || fetched.Title != "Ship v0.3" || fetched.Labels["milestone"] != "v0.3" {
		t.Fatalf("GetTask failed: %+v err=%v", fetched, err)
	}

	// 6. Patch UpdateTask + ListTasks filtered by typed TaskPriority enum query param
	updated, err := cli.UpdateTask(ctx, UpdateTaskRequest{
		ID:       created.ID,
		Done:     new(true),
		Assignee: new("gunawan"),
	})
	if err != nil || !updated.Done || updated.Assignee == nil || *updated.Assignee != "gunawan" {
		t.Fatalf("UpdateTask failed: %+v err=%v", updated, err)
	}

	listed, err := cli.ListTasks(ctx, ListTasksRequest{
		Done:     new(true),
		Priority: new(TaskPriorityHigh),
		Limit:    new(int64(1)),
	})
	if err != nil || len(listed.Result) != 1 || listed.Result[0].ID != created.ID {
		t.Fatalf("ListTasks failed: %+v err=%v", listed, err)
	}

	// 7. StreamTaskEvents over iter.Seq2 SSE
	var streamedIDs []string
	for ev, err := range cli.StreamTaskEvents(ctx, StreamTaskEventsRequest{}) {
		if err != nil {
			t.Fatalf("StreamTaskEvents failed: %v", err)
		}
		streamedIDs = append(streamedIDs, ev.ID)
	}
	if len(streamedIDs) != 2 {
		t.Fatalf("expected 2 streamed SSE events, got %v", streamedIDs)
	}

	// 8. DeleteTask (204 No Content) + 404 verification
	if _, err := cli.DeleteTask(ctx, DeleteTaskRequest{ID: created.ID}); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}
	_, err = cli.GetTask(ctx, GetTaskRequest{ID: created.ID})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %v", err)
	}

	// 9. Webhook secret verification
	whReq := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"id":"t_99","title":"Hook","done":true,"priority":"low","assignee":null}`))
	whReq.Header.Set("X-Webhook-Secret", "s3cr3t")
	whRec := httptest.NewRecorder()
	srv.ServeHTTP(whRec, whReq)
	if whRec.Code != http.StatusOK || gotWebhookID != "t_99" {
		t.Fatalf("webhook failed: status=%d gotID=%q", whRec.Code, gotWebhookID)
	}
}
