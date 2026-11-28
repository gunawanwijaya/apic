package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type bearerTransport struct {
	base  http.RoundTripper
	token string
}

func (t bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(r)
}

func newTasksServer() *Server {
	var mu sync.Mutex
	store := map[string]Task{}

	return NewServer().
		CreateTask(func(_ context.Context, req CreateTaskRequest) (CreateTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			id := fmt.Sprintf("t_%d", len(store)+1)
			if req.IdempotencyKey != nil && *req.IdempotencyKey != "" {
				id = "idem_" + *req.IdempotencyKey
			}
			t := Task{ID: id, Title: req.Title, Done: req.Done != nil && *req.Done}
			store[id] = t
			return CreateTaskResponse{Task: t}, nil
		}).
		ListTasks(func(_ context.Context, req ListTasksRequest) (ListTasksResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			out := make([]Task, 0, len(store))
			for _, t := range store {
				if req.Done != nil && t.Done != *req.Done {
					continue
				}
				out = append(out, t)
				if req.Limit != nil && int64(len(out)) >= *req.Limit {
					break
				}
			}
			return ListTasksResponse{Result: out}, nil
		}).
		GetTask(func(_ context.Context, req GetTaskRequest) (GetTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			t, ok := store[req.ID]
			if !ok {
				return GetTaskResponse{}, &APIError{ErrorCode: http.StatusNotFound, Description: "task not found"}
			}
			return GetTaskResponse{Task: t}, nil
		}).
		UpdateTask(func(_ context.Context, req UpdateTaskRequest) (UpdateTaskResponse, error) {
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
			store[req.ID] = t
			return UpdateTaskResponse{Task: t}, nil
		}).
		DeleteTask(func(_ context.Context, req DeleteTaskRequest) (DeleteTaskResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			delete(store, req.ID)
			return DeleteTaskResponse{}, nil
		}).
		Webhook("whsec_demo", func(_ context.Context, task *Task) error {
			fmt.Printf("webhook received: %s (%v)\n", task.Title, task.Done)
			return nil
		})
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: bearerTransport{base: http.DefaultTransport, token: "demo-token"},
	})
	log.Println("ready on :8080")
	log.Fatal(http.ListenAndServe(":8080", newTasksServer()))
}
