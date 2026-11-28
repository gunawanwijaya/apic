package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRESTCRUDParametersStatusCodesAndWebhook(t *testing.T) {
	// 1. Unwired GET /tasks returns 501 Not Implemented instead of 404
	rec501 := httptest.NewRecorder()
	NewServer().ServeHTTP(rec501, httptest.NewRequest(http.MethodGet, "/tasks", nil))
	if rec501.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501 for unwired GET /tasks, got %d", rec501.Code)
	}

	var gotWebhookID string
	srv := newTasksServer().Webhook("s3cr3t", func(_ context.Context, evt *Task) error {
		gotWebhookID = evt.ID
		return nil
	})

	// Verify POST /tasks returns HTTP 201 Created on wire
	rec201 := httptest.NewRecorder()
	req201 := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Wire check"}`))
	req201.Header.Set("Idempotency-Key", "k1")
	srv.ServeHTTP(rec201, req201)
	if rec201.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d (%s)", rec201.Code, rec201.Body.String())
	}

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	// 2. CreateTask with header + body
	created, err := cli.CreateTask(ctx, CreateTaskRequest{
		IdempotencyKey: new("abc/123"),
		Title:          "Ship REST support",
		Done:           new(false),
	})
	if err != nil || created.ID != "idem_abc/123" {
		t.Fatalf("CreateTask failed: %+v err=%v", created, err)
	}

	// 3. GetTask with URL-escaped path param ("idem_abc/123")
	fetched, err := cli.GetTask(ctx, GetTaskRequest{ID: created.ID})
	if err != nil || fetched.Title != "Ship REST support" || fetched.Done {
		t.Fatalf("GetTask failed: %+v err=%v", fetched, err)
	}

	// 4. Patch UpdateTask (path param + JSON body)
	updated, err := cli.UpdateTask(ctx, UpdateTaskRequest{
		ID:   created.ID,
		Done: new(true),
	})
	if err != nil || !updated.Done {
		t.Fatalf("UpdateTask failed: %+v err=%v", updated, err)
	}

	// 5. ListTasks with typed query params (?done=true&limit=1)
	listed, err := cli.ListTasks(ctx, ListTasksRequest{
		Done:  new(true),
		Limit: new(int64(1)),
	})
	if err != nil || len(listed.Result) != 1 || listed.Result[0].ID != created.ID {
		t.Fatalf("ListTasks failed: %+v err=%v", listed, err)
	}

	// 6. DeleteTask (204 No Content) + 404 verification
	if _, err := cli.DeleteTask(ctx, DeleteTaskRequest{ID: created.ID}); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}
	_, err = cli.GetTask(ctx, GetTaskRequest{ID: created.ID})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %v", err)
	}

	// 7. Webhook secret verification
	whReq := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"id":"t_99","title":"Hook","done":true}`))
	whReq.Header.Set("X-Webhook-Secret", "s3cr3t")
	whRec := httptest.NewRecorder()
	srv.ServeHTTP(whRec, whReq)
	if whRec.Code != http.StatusOK || gotWebhookID != "t_99" {
		t.Fatalf("webhook failed: status=%d gotID=%q", whRec.Code, gotWebhookID)
	}
}
