package main

import (
	"context"
	"fmt"
	"iter"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"
)

func newTasksHandlers() Handlers {
	var mu sync.Mutex
	store := map[string]Task{}

	return Handlers{
		Auth: func(ctx context.Context, creds AuthCredentials) (context.Context, error) {
			if creds.BearerAuth != "demo-token" {
				return nil, &APIError{ErrorCode: http.StatusUnauthorized, Description: "invalid bearer token"}
			}
			return ctx, nil
		},
		Health: func(_ context.Context, _ HealthRequest) (HealthResponse, error) {
			return HealthResponse{Result: "ok"}, nil
		},
		CreateTask: func(_ context.Context, req CreateTaskRequest) (CreateTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			id := fmt.Sprintf("t_%d", len(store)+1)
			if req.IdempotencyKey != nil && *req.IdempotencyKey != "" {
				id = "idem_" + *req.IdempotencyKey
			}
			prio := TaskPriorityMedium
			if req.Priority != nil {
				prio = *req.Priority
			}
			t := Task{
				ID:       id,
				Title:    req.Title,
				Done:     req.Done != nil && *req.Done,
				Priority: prio,
				Assignee: req.Assignee,
				Labels:   req.Labels,
			}
			store[id] = t
			return CreateTaskResponse{Task: t}, nil
		},
		ListTasks: func(_ context.Context, req ListTasksRequest) (ListTasksResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			out := make([]Task, 0, len(store))
			for _, t := range store {
				if req.Done != nil && t.Done != *req.Done {
					continue
				}
				if req.Priority != nil && t.Priority != *req.Priority {
					continue
				}
				out = append(out, t)
				if req.Limit != nil && int64(len(out)) >= *req.Limit {
					break
				}
			}
			return ListTasksResponse{Result: out}, nil
		},
		StreamTaskEvents: func(_ context.Context, _ StreamTaskEventsRequest) iter.Seq2[StreamTaskEventsResponse, error] {
			return func(yield func(StreamTaskEventsResponse, error) bool) {
				mu.Lock()
				keys := make([]string, 0, len(store))
				for k := range store {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				snapshot := make([]Task, 0, len(keys))
				for _, k := range keys {
					snapshot = append(snapshot, store[k])
				}
				mu.Unlock()

				for _, t := range snapshot {
					if !yield(StreamTaskEventsResponse{Task: t}, nil) {
						return
					}
				}
			}
		},
		GetTask: func(_ context.Context, req GetTaskRequest) (GetTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			t, ok := store[req.ID]
			if !ok {
				return GetTaskResponse{}, &APIError{ErrorCode: http.StatusNotFound, Description: "task not found"}
			}
			return GetTaskResponse{Task: t}, nil
		},
		UpdateTask: func(_ context.Context, req UpdateTaskRequest) (UpdateTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			t, ok := store[req.ID]
			if !ok {
				return UpdateTaskResponse{}, &APIError{ErrorCode: http.StatusNotFound, Description: "task not found"}
			}
			if req.Title != nil {
				t.Title = *req.Title
			}
			if req.Done != nil {
				t.Done = *req.Done
			}
			if req.Priority != nil {
				t.Priority = *req.Priority
			}
			if req.Assignee != nil {
				t.Assignee = req.Assignee
			}
			store[req.ID] = t
			return UpdateTaskResponse{Task: t}, nil
		},
		DeleteTask: func(_ context.Context, req DeleteTaskRequest) (DeleteTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			delete(store, req.ID)
			return DeleteTaskResponse{}, nil
		},
		WebhookSecret: "whsec_demo",
		Webhook: func(_ context.Context, task *Task) error {
			fmt.Printf("webhook received: %s (%v)\n", task.Title, task.Done)
			return nil
		},
	}
}

func newTasksServer() http.Handler {
	return NewServer(newTasksHandlers())
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: BearerAuthTransport{Base: http.DefaultTransport, Token: "demo-token"},
	})
	log.Println("ready on :8080")
	log.Fatal(http.ListenAndServe(":8080", newTasksServer()))
}
