package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAIResponsesSSEItemSchemaQueryVerbAndProblemDetails(t *testing.T) {
	ts := httptest.NewServer(newResponsesServer())
	defer ts.Close()

	cli := NewClient(&http.Client{
		Transport: BearerAuthTransport{Base: ts.Client().Transport, Token: "sk-openai-demo"},
	})
	cli.BaseURL = ts.URL
	ctx := context.Background()

	// 1. Stream SSE itemSchema discriminated union events via iter.Seq2
	var sb strings.Builder
	var totalTokens int64
	for ev, err := range cli.StreamResponse(ctx, StreamResponseRequest{
		Model: "gpt-5",
		Input: "Say hi",
	}) {
		if err != nil {
			t.Fatalf("StreamResponse failed: %v", err)
		}
		switch v := ev.StreamEvent.Value.(type) {
		case TextDeltaEvent:
			sb.WriteString(v.Delta)
		case CompletedEvent:
			totalTokens = v.TotalTokens
		}
	}
	if sb.String() != "Hello from OAS 3.2!" || totalTokens != 6 {
		t.Fatalf("unexpected SSE stream result: text=%q tokens=%d", sb.String(), totalTokens)
	}

	// 2. OpenAPI 3.2 defaultMapping fallback for unknown discriminator tag
	var fallback StreamEvent
	if err := json.Unmarshal([]byte(`{"type":"response.future_event"}`), &fallback); err != nil {
		t.Fatalf("Unmarshal unknown discriminator event failed: %v", err)
	}
	if u, ok := fallback.Value.(UnknownEvent); !ok || u.Type != "response.future_event" {
		t.Fatalf("expected UnknownEvent fallback, got %#v", fallback.Value)
	}

	// 3. HTTP QUERY method round-trip (RFC 10008 / OpenAPI 3.2)
	qr, err := cli.QueryResponses(ctx, QueryResponsesRequest{Filter: "recent"})
	if err != nil || len(qr.Result) != 2 || qr.Result[0] != "resp_01" {
		t.Fatalf("QueryResponses failed: %+v err=%v", qr, err)
	}

	// 4. Pre-stream 422 application/problem+json decoded into *StatusError[ProblemDetails]
	for _, err := range cli.StreamResponse(ctx, StreamResponseRequest{Model: "gpt-5", Input: "   "}) {
		var prob *StatusError[ProblemDetails]
		if !errors.As(err, &prob) || prob.StatusCode != http.StatusUnprocessableEntity || prob.Body.Status == nil || *prob.Body.Status != http.StatusUnprocessableEntity {
			t.Fatalf("expected *StatusError[ProblemDetails](422), got %T (%v)", err, err)
		}
	}
}
