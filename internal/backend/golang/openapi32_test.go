package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestOpenAPI32QueryJSONSeqAdditionalOpsAndDefaultMappingE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"$self": "https://api.example.com/openapi.json",
		"info": { "title": "OpenAPI 3.2 Suite", "version": "3.2.1" },
		"paths": {
			"/events/search": {
				"query": {
					"operationId": "queryEvents",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": {
									"type": "object",
									"required": ["filter"],
									"properties": { "filter": { "type": "string" } }
								}
							}
						}
					},
					"responses": {
						"200": {
							"summary": "JSON-Seq event stream",
							"content": {
								"application/json-seq": {
									"$ref": "#/components/mediaTypes/EventSeq"
								}
							}
						}
					}
				}
			},
			"/logs/stream": {
				"get": {
					"operationId": "streamLogs",
					"responses": {
						"200": {
							"content": {
								"application/jsonl": {
									"itemSchema": { "$ref": "#/components/schemas/LogLine" }
								}
							}
						}
					}
				}
			},
			"/cache/{key}": {
				"additionalOperations": {
					"PURGE": {
						"operationId": "purgeCache",
						"parameters": [
							{ "name": "key", "in": "path", "required": true, "schema": { "type": "string" } }
						],
						"responses": {
							"204": {}
						}
					}
				}
			}
		},
		"components": {
			"mediaTypes": {
				"EventSeq": {
					"itemSchema": { "$ref": "#/components/schemas/Event" }
				}
			},
			"schemas": {
				"LogLine": {
					"type": "object",
					"required": ["msg"],
					"properties": { "msg": { "type": "string" } }
				},
				"KnownEvent": {
					"type": "object",
					"required": ["kind", "id"],
					"properties": {
						"kind": { "type": "string" },
						"id": { "type": "integer" }
					}
				},
				"FallbackEvent": {
					"type": "object",
					"properties": {
						"kind": { "type": "string" },
						"note": { "type": "string" }
					}
				},
				"Event": {
					"oneOf": [
						{ "$ref": "#/components/schemas/KnownEvent" },
						{ "$ref": "#/components/schemas/FallbackEvent" }
					],
					"discriminator": {
						"propertyName": "kind",
						"mapping": {
							"known": "#/components/schemas/KnownEvent"
						},
						"defaultMapping": "#/components/schemas/FallbackEvent"
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "oas32"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/oas32\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)

	harness := `package oas32

import (
	"context"
	"encoding/json"
	"iter"
	"net/http/httptest"
	"testing"
)

func TestRoundTrip32(t *testing.T) {
	t.Parallel()
	purged := ""
	srv := NewServer(Handlers{
		QueryEvents: func(ctx context.Context, req QueryEventsRequest) iter.Seq2[QueryEventsResponse, error] {
			return func(yield func(QueryEventsResponse, error) bool) {
				if !yield(QueryEventsResponse{Event: Event{Value: KnownEvent{Kind: "known", ID: 42}}}, nil) {
					return
				}
			}
		},
		StreamLogs: func(ctx context.Context, req StreamLogsRequest) iter.Seq2[StreamLogsResponse, error] {
			return func(yield func(StreamLogsResponse, error) bool) {
				_ = yield(StreamLogsResponse{LogLine: LogLine{Msg: "alpha"}}, nil)
				_ = yield(StreamLogsResponse{LogLine: LogLine{Msg: "beta"}}, nil)
			}
		},
		PurgeCache: func(ctx context.Context, req PurgeCacheRequest) (PurgeCacheResponse, error) {
			purged = req.Key
			return PurgeCacheResponse{}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL

	ctx := context.Background()

	// 1. HTTP QUERY + RFC 7464 application/json-seq stream + components.mediaTypes $ref
	var ids []int64
	for ev, err := range cli.QueryEvents(ctx, QueryEventsRequest{Filter: "active"}) {
		if err != nil {
			t.Fatalf("QueryEvents stream err: %v", err)
		}
		ke, ok := ev.Value.(KnownEvent)
		if !ok {
			t.Fatalf("expected KnownEvent, got %T", ev.Value)
		}
		ids = append(ids, ke.ID)
	}
	if len(ids) != 1 || ids[0] != 42 {
		t.Fatalf("unexpected QueryEvents ids: %v", ids)
	}

	// 2. OpenAPI 3.2 application/jsonl itemSchema stream
	var logs []string
	for ln, err := range cli.StreamLogs(ctx, StreamLogsRequest{}) {
		if err != nil {
			t.Fatalf("StreamLogs err: %v", err)
		}
		logs = append(logs, ln.Msg)
	}
	if len(logs) != 2 || logs[0] != "alpha" || logs[1] != "beta" {
		t.Fatalf("unexpected logs: %v", logs)
	}

	// 3. additionalOperations custom HTTP verb (PURGE)
	if _, err := cli.PurgeCache(ctx, PurgeCacheRequest{Key: "user:7"}); err != nil {
		t.Fatalf("PurgeCache err: %v", err)
	}
	if purged != "user:7" {
		t.Fatalf("expected purged=user:7, got %q", purged)
	}

	// 4. OpenAPI 3.2 discriminator.defaultMapping fallback (unknown tag + missing tag)
	var unknownTag Event
	if err := json.Unmarshal([]byte(` + "`" + `{"kind":"future_v2","note":"graceful"}` + "`" + `), &unknownTag); err != nil {
		t.Fatalf("Unmarshal unknown tag: %v", err)
	}
	fb, ok := unknownTag.Value.(FallbackEvent)
	if !ok || fb.Note == nil || *fb.Note != "graceful" {
		t.Fatalf("expected FallbackEvent for unknown tag, got %#v", unknownTag.Value)
	}

	var missingTag Event
	if err := json.Unmarshal([]byte(` + "`" + `{"note":"no-disc-prop"}` + "`" + `), &missingTag); err != nil {
		t.Fatalf("Unmarshal missing tag: %v", err)
	}
	if fb2, ok := missingTag.Value.(FallbackEvent); !ok || fb2.Note == nil || *fb2.Note != "no-disc-prop" {
		t.Fatalf("expected FallbackEvent when discriminator property omitted, got %#v", missingTag.Value)
	}
}
`
	_ = os.WriteFile(filepath.Join(dir, "roundtrip_test.go"), []byte(harness), 0o644)

	cmd := exec.Command("go", "test", "-race", "-v", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated SDK test failed: %v\n%s", err, string(out))
	}
}
