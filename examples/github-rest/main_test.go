package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGitHubMultiFileRefsTimeETagAndTreeShaking(t *testing.T) {
	now := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	step := 0
	ts := httptest.NewServer(newGitHubServer(func() time.Time {
		step++
		return now.Add(time.Duration(step) * time.Hour)
	}))
	defer ts.Close()

	cli := NewClient(&http.Client{
		Transport: BearerAuthTransport{Base: ts.Client().Transport, Token: "ghp_demo"},
	})
	cli.BaseURL = ts.URL
	ctx := context.Background()

	if _, err := cli.CreateRepoIssue(ctx, CreateRepoIssueRequest{
		Owner: "gunawanwijaya",
		Repo:  "apic",
		Title: "Older issue",
	}); err != nil {
		t.Fatalf("CreateRepoIssue 1 failed: %v", err)
	}
	assignee := "octocat"
	if _, err := cli.CreateRepoIssue(ctx, CreateRepoIssueRequest{
		Owner:    "gunawanwijaya",
		Repo:     "apic",
		Title:    "Newer issue",
		Assignee: &assignee,
	}); err != nil {
		t.Fatalf("CreateRepoIssue 2 failed: %v", err)
	}

	cutoff := now.Add(90 * time.Minute)
	listed, err := cli.ListRepoIssues(ctx, ListRepoIssuesRequest{
		Owner: "gunawanwijaya",
		Repo:  "apic",
		Since: &cutoff,
	})
	if err != nil || len(listed.Result) != 1 || listed.Result[0].Title != "Newer issue" {
		t.Fatalf("ListRepoIssues time filter failed: %+v err=%v", listed, err)
	}
	if listed.ETag == nil || *listed.ETag != `W/"gunawanwijaya-apic-1"` {
		t.Fatalf("expected typed ETag header, got %+v", listed.ETag)
	}

	// Verify -methods tree-shaking pruned UnusedPullRequest from github_gen.go
	src, err := os.ReadFile("github_gen.go")
	if err != nil {
		t.Fatalf("ReadFile github_gen.go: %v", err)
	}
	if strings.Contains(string(src), "UnusedPullRequest") {
		t.Fatalf("expected UnusedPullRequest to be tree-shaken from github_gen.go")
	}
}
