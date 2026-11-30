package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestStreamingSSENDJSONAndBinaryDownload(t *testing.T) {
	t.Parallel()
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Stream API", Version: "1.0.0"},
		Paths: map[string]*openapi.PathItem{
			"/events/sse": {
				Post: &openapi.Operation{
					OperationID: "streamSSE",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"prompt"},
									Properties: map[string]*openapi.Schema{
										"prompt": {Type: "string"},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "SSE token stream",
							Content: map[string]*openapi.MediaType{
								"text/event-stream": {
									Schema: &openapi.Schema{Ref: "#/components/schemas/TokenChunk"},
								},
							},
						},
					},
				},
			},
			"/events/ndjson": {
				Get: &openapi.Operation{
					OperationID: "streamLogs",
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "NDJSON log lines",
							Content: map[string]*openapi.MediaType{
								"application/x-ndjson": {
									Schema: &openapi.Schema{Type: "string"},
								},
							},
						},
					},
				},
			},
			"/files/{id}": {
				Get: &openapi.Operation{
					OperationID: "downloadFile",
					Parameters: []openapi.Parameter{
						{Name: "id", In: "path", Required: true, Schema: &openapi.Schema{Type: "string"}},
					},
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "Binary payload",
							Content: map[string]*openapi.MediaType{
								"application/octet-stream": {
									Schema: &openapi.Schema{Type: "string", Format: "binary"},
								},
							},
						},
					},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"TokenChunk": {
					Type:     "object",
					Required: []string{"seq", "text"},
					Properties: map[string]*openapi.Schema{
						"seq":  {Type: "integer", Format: "int64"},
						"text": {Type: "string"},
					},
				},
			},
		},
	}

	fullCode, err := golang.Generate(doc, golang.Options{Package: "streamapi"})
	if err != nil {
		t.Fatalf("Generate full: %v", err)
	}
	contractCode, err := golang.Generate(doc, golang.Options{Package: "contract", Components: map[string]bool{"none": true}})
	if err != nil {
		t.Fatalf("Generate contract: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/streamapi\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "streamapi_gen.go"), fullCode, 0o644)
	_ = os.MkdirAll(filepath.Join(tmp, "contract"), 0o755)
	_ = os.WriteFile(filepath.Join(tmp, "contract", "contract_gen.go"), contractCode, 0o644)

	testSrc := `package streamapi_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/streamapi"
	_ "example.com/streamapi/contract"
)

func TestSSENDJSONAndBinary(t *testing.T) {
	t.Parallel()
	srv := streamapi.NewServer(streamapi.Handlers{
		StreamSSE: func(_ context.Context, req streamapi.StreamSSERequest) iter.Seq2[streamapi.StreamSSEResponse, error] {
			return func(yield func(streamapi.StreamSSEResponse, error) bool) {
				if req.Prompt == "deny" {
					yield(streamapi.StreamSSEResponse{}, &streamapi.APIError{ErrorCode: http.StatusForbidden, Description: "denied"})
					return
				}
				for i, tok := range []string{"hello", " ", "world"} {
					if !yield(streamapi.StreamSSEResponse{
						TokenChunk: streamapi.TokenChunk{Seq: int64(i), Text: tok},
					}, nil) {
						return
					}
				}
			}
		},
		StreamLogs: func(_ context.Context, _ streamapi.StreamLogsRequest) iter.Seq2[streamapi.StreamLogsResponse, error] {
			return func(yield func(streamapi.StreamLogsResponse, error) bool) {
				for _, line := range []string{"boot", "ready", "done"} {
					if !yield(streamapi.StreamLogsResponse{Result: line}, nil) {
						return
					}
				}
			}
		},
		DownloadFile: func(_ context.Context, req streamapi.DownloadFileRequest) (streamapi.DownloadFileResponse, error) {
			if req.ID == "missing" {
				return streamapi.DownloadFileResponse{}, &streamapi.APIError{ErrorCode: http.StatusNotFound, Description: "not found"}
			}
			return streamapi.DownloadFileResponse{
				Body:        io.NopCloser(bytes.NewReader([]byte("PNG_DATA_" + req.ID))),
				ContentType: "image/png",
			}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := streamapi.NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	// 1. SSE happy path
	var gotText string
	for ev, err := range cli.StreamSSE(ctx, streamapi.StreamSSERequest{Prompt: "hi"}) {
		if err != nil {
			t.Fatalf("StreamSSE error: %v", err)
		}
		gotText += ev.Text
	}
	if gotText != "hello world" {
		t.Fatalf("SSE got %q, want %q", gotText, "hello world")
	}

	// 2. Pre-stream 403 APIError preserved via errors.As
	var gotErr error
	for _, err := range cli.StreamSSE(ctx, streamapi.StreamSSERequest{Prompt: "deny"}) {
		gotErr = err
	}
	var apiErr *streamapi.APIError
	if !errors.As(gotErr, &apiErr) || apiErr.ErrorCode != http.StatusForbidden {
		t.Fatalf("expected 403 APIError, got %v", gotErr)
	}

	// 3. NDJSON with early break
	var logs []string
	for ev, err := range cli.StreamLogs(ctx, streamapi.StreamLogsRequest{}) {
		if err != nil {
			t.Fatalf("StreamLogs error: %v", err)
		}
		logs = append(logs, ev.Result)
		if len(logs) == 2 {
			break
		}
	}
	if len(logs) != 2 || logs[0] != "boot" || logs[1] != "ready" {
		t.Fatalf("unexpected NDJSON logs: %v", logs)
	}

	// 4. Streaming binary download
	dl, err := cli.DownloadFile(ctx, streamapi.DownloadFileRequest{ID: "42"})
	if err != nil {
		t.Fatalf("DownloadFile failed: %v", err)
	}
	defer dl.Body.Close()
	data, err := io.ReadAll(dl.Body)
	if err != nil || string(data) != "PNG_DATA_42" || dl.ContentType != "image/png" {
		t.Fatalf("unexpected binary download: data=%q ct=%q err=%v", data, dl.ContentType, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "streamapi_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("streamapi test failed: %v\n%s", err, string(out))
	}
}
