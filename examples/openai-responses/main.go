package main

import (
	"context"
	"iter"
	"log"
	"net/http"
	"strings"
	"time"
)

func newResponsesServer() *Server {
	return NewServer().
		Auth(func(ctx context.Context, creds AuthCredentials) (context.Context, error) {
			if creds.BearerAuth != "sk-openai-demo" {
				return nil, &APIError{ErrorCode: http.StatusUnauthorized, Description: "invalid bearer token"}
			}
			return ctx, nil
		}).
		StreamResponse(func(_ context.Context, req StreamResponseRequest) iter.Seq2[StreamResponseResponse, error] {
			return func(yield func(StreamResponseResponse, error) bool) {
				if strings.TrimSpace(req.Input) == "" {
					yield(StreamResponseResponse{}, NewProblemError(http.StatusUnprocessableEntity, ProblemDetails{
						Status: new(int64(http.StatusUnprocessableEntity)),
						Title:  new("Validation Failed"),
						Detail: new("input prompt must not be empty"),
					}))
					return
				}
				chunks := []StreamEventVariant{
					TextDeltaEvent{Type: "response.output_text.delta", Delta: "Hello "},
					TextDeltaEvent{Type: "response.output_text.delta", Delta: "from OAS 3.2!"},
					CompletedEvent{Type: "response.completed", TotalTokens: 6},
				}
				for _, ev := range chunks {
					if !yield(StreamResponseResponse{StreamEvent: StreamEvent{Value: ev}}, nil) {
						return
					}
				}
			}
		}).
		QueryResponses(func(_ context.Context, req QueryResponsesRequest) (QueryResponsesResponse, error) {
			if req.Filter == "recent" {
				return QueryResponsesResponse{Result: []string{"resp_01", "resp_02"}}, nil
			}
			return QueryResponsesResponse{Result: []string{}}, nil
		})
}

func main() {
	_ = NewClient(&http.Client{
		Timeout:   15 * time.Second,
		Transport: BearerAuthTransport{Base: http.DefaultTransport, Token: "sk-openai-demo"},
	})
	log.Fatal(http.ListenAndServe(":8084", newResponsesServer()))
}
