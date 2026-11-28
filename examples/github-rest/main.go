package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

func newGitHubServer(clock func() time.Time) *Server {
	var mu sync.Mutex
	var issues []Issue

	return NewServer().
		Auth(func(ctx context.Context, creds AuthCredentials) (context.Context, error) {
			if creds.BearerAuth != "ghp_demo" {
				return nil, &APIError{ErrorCode: http.StatusUnauthorized, Description: "bad credentials"}
			}
			return ctx, nil
		}).
		CreateRepoIssue(func(_ context.Context, req CreateRepoIssueRequest) (CreateRepoIssueResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			iss := Issue{
				Number:    int64(len(issues) + 1),
				Title:     req.Title,
				Assignee:  req.Assignee,
				CreatedAt: clock().UTC(),
			}
			issues = append(issues, iss)
			return CreateRepoIssueResponse{Issue: iss}, nil
		}).
		ListRepoIssues(func(_ context.Context, req ListRepoIssuesRequest) (ListRepoIssuesResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			var out []Issue
			for _, iss := range issues {
				if req.Since != nil && iss.CreatedAt.Before(*req.Since) {
					continue
				}
				out = append(out, iss)
			}
			etag := fmt.Sprintf(`W/"%s-%s-%d"`, req.Owner, req.Repo, len(out))
			return ListRepoIssuesResponse{ETag: &etag, Result: out}, nil
		})
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   10 * time.Second,
		Transport: BearerAuthTransport{Base: http.DefaultTransport, Token: "ghp_demo"},
	})
	log.Fatal(http.ListenAndServe(":8083", newGitHubServer(time.Now)))
}
