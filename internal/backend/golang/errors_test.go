package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestTypedErrorsAndRFC9457ProblemDetailsE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"info": { "title": "Typed Errors & Problem Details", "version": "1.0.0" },
		"paths": {
			"/orders": {
				"post": {
					"operationId": "createOrder",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": {
									"type": "object",
									"required": ["mode"],
									"properties": { "mode": { "type": "string" } }
								}
							}
						}
					},
					"responses": {
						"201": {
							"description": "Created",
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/Order" }
								}
							}
						},
						"404": {
							"description": "Not found",
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/NotFoundError" }
								}
							}
						},
						"409": {
							"description": "RFC 9457 conflict with default ProblemDetails",
							"content": {
								"application/problem+json": {}
							}
						},
						"422": {
							"description": "Inline validation error",
							"content": {
								"application/json": {
									"schema": {
										"type": "object",
										"required": ["field", "reason"],
										"properties": {
											"field": { "type": "string" },
											"reason": { "type": "string" }
										}
									}
								}
							}
						},
						"4XX": {
							"description": "Client error range",
							"content": {
								"application/problem+json": {
									"schema": { "$ref": "#/components/schemas/RateLimitProblem" }
								}
							}
						},
						"default": {
							"description": "Fallback error",
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/FallbackError" }
								}
							}
						}
					}
				}
			},
			"/events": {
				"get": {
					"operationId": "streamEvents",
					"parameters": [
						{ "name": "topic", "in": "query", "required": true, "schema": { "type": "string" } }
					],
					"responses": {
						"200": {
							"content": {
								"text/event-stream": {
									"itemSchema": { "$ref": "#/components/schemas/Order" }
								}
							}
						},
						"400": {
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/NotFoundError" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"Order": {
					"type": "object",
					"required": ["id"],
					"properties": { "id": { "type": "string" } }
				},
				"NotFoundError": {
					"type": "object",
					"required": ["resource", "id"],
					"properties": {
						"resource": { "type": "string" },
						"id": { "type": "string" }
					}
				},
				"RateLimitProblem": {
					"type": "object",
					"required": ["title", "retry_after"],
					"properties": {
						"title": { "type": "string" },
						"retry_after": { "type": "integer" }
					}
				},
				"FallbackError": {
					"type": "object",
					"required": ["code", "trace_id"],
					"properties": {
						"code": { "type": "string" },
						"trace_id": { "type": "string" }
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "errsdk"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/errsdk\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)

	harness := `package errsdk

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTypedErrorRoundTrip(t *testing.T) {
	t.Parallel()
	var onErrorCalls atomic.Int32

	srv := NewServer(Handlers{
		OnError: func(r *http.Request, err error) {
			onErrorCalls.Add(1)
		},
		CreateOrder: func(ctx context.Context, req CreateOrderRequest) (CreateOrderResponse, error) {
			switch req.Mode {
			case "ok":
				return CreateOrderResponse{Order: Order{ID: "ord_1"}}, nil
			case "404":
				return CreateOrderResponse{}, NewStatusError(http.StatusNotFound, NotFoundError{
					Resource: "sku",
					ID:       "missing-9",
				})
			case "409":
				typ := "https://example.com/probs/conflict"
				title := "Duplicate Order"
				status := int64(http.StatusConflict)
				detail := "Order already exists"
				return CreateOrderResponse{}, NewProblemError(http.StatusConflict, ProblemDetails{
					Type:   &typ,
					Title:  &title,
					Status: &status,
					Detail: &detail,
					Extensions: map[string]json.RawMessage{
						"existing_id": json.RawMessage(` + "`" + `"ord_existing"` + "`" + `),
					},
				})
			case "422":
				return CreateOrderResponse{}, NewStatusError(http.StatusUnprocessableEntity, CreateOrder422Error{
					Field:  "quantity",
					Reason: "must be positive",
				})
			case "429":
				return CreateOrderResponse{}, NewProblemError(http.StatusTooManyRequests, RateLimitProblem{
					Title:      "Slow Down",
					RetryAfter: 30,
				})
			case "502":
				return CreateOrderResponse{}, NewStatusError(http.StatusBadGateway, FallbackError{
					Code:    "UPSTREAM_FAIL",
					TraceID: "tr-77",
				})
			default:
				return CreateOrderResponse{}, errors.New("unexpected db crash")
			}
		},
		StreamEvents: func(ctx context.Context, req StreamEventsRequest) iter.Seq2[StreamEventsResponse, error] {
			return func(yield func(StreamEventsResponse, error) bool) {
				if req.Topic == "bad" {
					yield(StreamEventsResponse{}, NewStatusError(http.StatusBadRequest, NotFoundError{
						Resource: "topic",
						ID:       "bad",
					}))
					return
				}
				yield(StreamEventsResponse{Order: Order{ID: "ord_stream"}}, nil)
			}
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	// 1. Happy path
	res, err := cli.CreateOrder(ctx, CreateOrderRequest{Mode: "ok"})
	if err != nil || res.ID != "ord_1" {
		t.Fatalf("happy path failed: res=%+v err=%v", res, err)
	}

	// 2. Exact $ref 404 + backward-compatible APIError unwrap
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "404"})
	var nfErr *StatusError[NotFoundError]
	if !errors.As(err, &nfErr) || nfErr.StatusCode != 404 || nfErr.Body.Resource != "sku" || nfErr.Body.ID != "missing-9" {
		t.Fatalf("expected StatusError[NotFoundError], got %#v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != 404 {
		t.Fatalf("expected StatusError to unwrap to *APIError(404), got %#v", apiErr)
	}

	// 3. Built-in RFC 9457 ProblemDetails with Extensions on 409
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "409"})
	var probErr *StatusError[ProblemDetails]
	if !errors.As(err, &probErr) || probErr.StatusCode != 409 {
		t.Fatalf("expected StatusError[ProblemDetails], got %#v", err)
	}
	if !strings.HasPrefix(probErr.ContentType, "application/problem+json") {
		t.Fatalf("expected application/problem+json, got %q", probErr.ContentType)
	}
	if probErr.Body.Title == nil || *probErr.Body.Title != "Duplicate Order" {
		t.Fatalf("unexpected problem title: %+v", probErr.Body)
	}
	if string(probErr.Body.Extensions["existing_id"]) != ` + "`" + `"ord_existing"` + "`" + ` {
		t.Fatalf("unexpected problem extensions: %+v", probErr.Body.Extensions)
	}

	// 4. Hoisted inline 422 struct
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "422"})
	var valErr *StatusError[CreateOrder422Error]
	if !errors.As(err, &valErr) || valErr.Body.Field != "quantity" || valErr.Body.Reason != "must be positive" {
		t.Fatalf("expected StatusError[CreateOrder422Error], got %#v", err)
	}

	// 5. 4XX range match (429)
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "429"})
	var rlErr *StatusError[RateLimitProblem]
	if !errors.As(err, &rlErr) || rlErr.StatusCode != 429 || rlErr.Body.RetryAfter != 30 {
		t.Fatalf("expected StatusError[RateLimitProblem], got %#v", err)
	}

	// 6. default match (502)
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "502"})
	var fbErr *StatusError[FallbackError]
	if !errors.As(err, &fbErr) || fbErr.StatusCode != 502 || fbErr.Body.TraceID != "tr-77" {
		t.Fatalf("expected StatusError[FallbackError], got %#v", err)
	}

	// 7. Streaming pre-flight typed 400 error
	var streamErr error
	for _, err := range cli.StreamEvents(ctx, StreamEventsRequest{Topic: "bad"}) {
		streamErr = err
	}
	var badTopic *StatusError[NotFoundError]
	if !errors.As(streamErr, &badTopic) || badTopic.StatusCode != 400 || badTopic.Body.ID != "bad" {
		t.Fatalf("expected typed stream error StatusError[NotFoundError], got %#v", streamErr)
	}

	// Verify none of the typed errors triggered OnError
	if onErrorCalls.Load() != 0 {
		t.Fatalf("typed StatusErrors must not invoke OnError, got %d calls", onErrorCalls.Load())
	}

	// 8. Untyped internal error invokes OnError and returns 500
	_, err = cli.CreateOrder(ctx, CreateOrderRequest{Mode: "crash"})
	var crashAPI *APIError
	if !errors.As(err, &crashAPI) || crashAPI.ErrorCode != 500 {
		t.Fatalf("expected 500 error, got %#v", err)
	}
	if onErrorCalls.Load() != 1 {
		t.Fatalf("expected OnError called once, got %d", onErrorCalls.Load())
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

func TestDiffTypedErrorResponses(t *testing.T) {
	t.Parallel()
	oldDoc, err := openapi.ParseAndUpgrade([]byte(`{
		"openapi": "3.2.1",
		"info": { "title": "ErrDiff", "version": "1.0" },
		"paths": {
			"/items": {
				"get": {
					"operationId": "listItems",
					"responses": {
						"200": { "content": { "application/json": { "schema": { "type": "string" } } } },
						"404": { "content": { "application/json": { "schema": { "$ref": "#/components/schemas/ErrA" } } } }
					}
				}
			}
		},
		"components": {
			"schemas": {
				"ErrA": { "type": "object", "properties": { "msg": { "type": "string" } } }
			}
		}
	}`), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("parse old: %v", err)
	}

	newDoc, err := openapi.ParseAndUpgrade([]byte(`{
		"openapi": "3.2.1",
		"info": { "title": "ErrDiff", "version": "2.0" },
		"paths": {
			"/items": {
				"get": {
					"operationId": "listItems",
					"responses": {
						"200": { "content": { "application/json": { "schema": { "type": "string" } } } },
						"404": { "content": { "application/problem+json": { "schema": { "$ref": "#/components/schemas/ErrB" } } } },
						"429": { "content": { "application/problem+json": {} } }
					}
				}
			}
		},
		"components": {
			"schemas": {
				"ErrA": { "type": "object", "properties": { "msg": { "type": "string" } } },
				"ErrB": { "type": "object", "properties": { "detail": { "type": "string" } } }
			}
		}
	}`), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("parse new: %v", err)
	}

	rep := openapi.Diff(oldDoc, newDoc)
	var breakingErrs, addedErrs int
	for _, c := range rep.Changes {
		if c.Scope == "errorResponse" {
			if c.Breaking {
				breakingErrs++
			} else if c.Kind == openapi.ChangeAdded {
				addedErrs++
			}
		}
	}
	if breakingErrs < 2 || addedErrs != 1 {
		t.Fatalf("unexpected errorResponse diff changes (breaking=%d, added=%d):\n%s", breakingErrs, addedErrs, rep.String())
	}
}
