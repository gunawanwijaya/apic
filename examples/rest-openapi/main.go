// examples/rest-openapi/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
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

func main() {
	cli := NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: bearerTransport{base: http.DefaultTransport, token: "demo-token"},
	})

	srv := NewServer().
		CreateTask(func(_ context.Context, req CreateTaskRequest) (CreateTaskResponse, error) {
			done := req.Done != nil && *req.Done
			return CreateTaskResponse{Task: Task{ID: "t_1", Title: req.Title, Done: done}}, nil
		}).
		Webhook("whsec_demo", func(_ context.Context, task *Task) error {
			fmt.Printf("webhook received: %s (%v)\n", task.Title, task.Done)
			return nil
		})

	_ = cli
	log.Println("ready on :8080")
	log.Fatal(http.ListenAndServe(":8080", srv))
}
