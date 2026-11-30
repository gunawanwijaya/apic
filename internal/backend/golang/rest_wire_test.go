package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestRESTWireFormCookiesExplodeQueryStringTimeAndRespHeadersE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"info": { "title": "REST Wire Completeness", "version": "1.0.0" },
		"paths": {
			"/oauth/token": {
				"post": {
					"operationId": "issueToken",
					"parameters": [
						{ "name": "session_id", "in": "cookie", "required": true, "schema": { "type": "string" } },
						{ "name": "debug_level", "in": "cookie", "schema": { "type": "integer" } }
					],
					"requestBody": {
						"required": true,
						"content": {
							"application/x-www-form-urlencoded": {
								"schema": {
									"type": "object",
									"required": ["grant_type", "expires_at"],
									"properties": {
										"grant_type": { "type": "string" },
										"scopes": { "type": "array", "items": { "type": "string" } },
										"expires_in": { "type": "integer" },
										"expires_at": { "type": "string", "format": "date-time" },
										"metadata": { "type": "object", "additionalProperties": { "type": "string" } }
									}
								}
							}
						}
					},
					"responses": {
						"200": {
							"description": "Issued token",
							"headers": {
								"X-RateLimit-Remaining": { "$ref": "#/components/headers/RateLimitRemaining" },
								"ETag": { "required": true, "schema": { "type": "string" } },
								"X-Expires-At": { "schema": { "type": "string", "format": "date-time" } },
								"X-Scopes": { "explode": false, "schema": { "type": "array", "items": { "type": "string" } } }
							},
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/TokenResult" }
								}
							}
						}
					}
				}
			},
			"/items": {
				"get": {
					"operationId": "listItems",
					"parameters": [
						{ "name": "tags", "in": "query", "style": "form", "explode": false, "schema": { "type": "array", "items": { "type": "string" } } },
						{ "name": "ids", "in": "query", "style": "pipeDelimited", "explode": false, "schema": { "type": "array", "items": { "type": "integer" } } },
						{
							"name": "filter",
							"in": "querystring",
							"content": {
								"application/x-www-form-urlencoded": {
									"schema": { "$ref": "#/components/schemas/SearchFilter" }
								}
							}
						}
					],
					"responses": {
						"200": {
							"description": "OK",
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/ListSummary" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"headers": {
				"RateLimitRemaining": {
					"schema": { "type": "integer" }
				}
			},
			"schemas": {
				"TokenResult": {
					"type": "object",
					"required": ["access_token", "issued_at"],
					"properties": {
						"access_token": { "type": "string" },
						"issued_at": { "type": "string", "format": "date-time" }
					}
				},
				"SearchFilter": {
					"type": "object",
					"properties": {
						"q": { "type": "string" },
						"limit": { "type": "integer" },
						"since": { "type": "string", "format": "date-time" }
					}
				},
				"ListSummary": {
					"type": "object",
					"required": ["count", "echo_q"],
					"properties": {
						"count": { "type": "integer" },
						"echo_q": { "type": "string" }
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "wire"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/wire\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)

	harness := `package wire

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRESTWireRoundTrip(t *testing.T) {
	t.Parallel()
	var seenCT string
	var seenRawQuery string

	fixedTime := time.Date(2026, 11, 28, 16, 30, 0, 0, time.UTC)
	expHeaderTime := fixedTime.Add(time.Hour)

	srv := NewServer(Handlers{
		IssueToken: func(ctx context.Context, req IssueTokenRequest) (IssueTokenResponse, error) {
			if req.SessionID != "sess-xyz" {
				t.Errorf("cookie session_id = %q, want sess-xyz", req.SessionID)
			}
			if req.DebugLevel == nil || *req.DebugLevel != 3 {
				t.Errorf("cookie debug_level = %v, want 3", req.DebugLevel)
			}
			if req.GrantType != "client_credentials" {
				t.Errorf("grant_type = %q", req.GrantType)
			}
			if !reflect.DeepEqual(req.Scopes, []string{"read", "write"}) {
				t.Errorf("scopes = %v", req.Scopes)
			}
			if req.ExpiresIn == nil || *req.ExpiresIn != 3600 {
				t.Errorf("expires_in = %v", req.ExpiresIn)
			}
			if !req.ExpiresAt.Equal(fixedTime) {
				t.Errorf("expires_at = %v, want %v", req.ExpiresAt, fixedTime)
			}
			if req.Metadata["env"] != "prod" {
				t.Errorf("metadata = %v", req.Metadata)
			}
			rem := int64(99)
			return IssueTokenResponse{
				TokenResult: TokenResult{
					AccessToken: "tok_123",
					IssuedAt:    fixedTime,
				},
				ETag:                "W/\"v1\"",
				XRateLimitRemaining: &rem,
				XExpiresAt:          &expHeaderTime,
				XScopes:             []string{"read", "write"},
			}, nil
		},
		ListItems: func(ctx context.Context, req ListItemsRequest) (ListItemsResponse, error) {
			if !reflect.DeepEqual(req.Tags, []string{"go", "openapi", "sdk"}) {
				t.Errorf("tags = %v", req.Tags)
			}
			if !reflect.DeepEqual(req.IDs, []int64{10, 20, 30}) {
				t.Errorf("ids = %v", req.IDs)
			}
			if req.Filter == nil || req.Filter.Q == nil || *req.Filter.Q != "compiler" {
				t.Errorf("querystring filter = %+v", req.Filter)
			}
			if req.Filter.Limit == nil || *req.Filter.Limit != 50 {
				t.Errorf("querystring limit = %+v", req.Filter)
			}
			if req.Filter.Since == nil || !req.Filter.Since.Equal(fixedTime) {
				t.Errorf("querystring since = %+v", req.Filter)
			}
			return ListItemsResponse{
				ListSummary: ListSummary{
					Count: int64(len(req.IDs)),
					EchoQ: *req.Filter.Q,
				},
			}, nil
		},
	})

	spy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			seenCT = r.Header.Get("Content-Type")
		}
		if r.URL.Path == "/items" {
			seenRawQuery = r.URL.RawQuery
		}
		srv.ServeHTTP(w, r)
	})

	ts := httptest.NewServer(spy)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL

	ctx := context.Background()
	dbg := int64(3)
	expIn := int64(3600)

	tokResp, err := cli.IssueToken(ctx, IssueTokenRequest{
		SessionID:  "sess-xyz",
		DebugLevel: &dbg,
		GrantType:  "client_credentials",
		Scopes:     []string{"read", "write"},
		ExpiresIn:  &expIn,
		ExpiresAt:  fixedTime,
		Metadata:   map[string]string{"env": "prod"},
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	if !strings.HasPrefix(seenCT, "application/x-www-form-urlencoded") {
		t.Fatalf("expected application/x-www-form-urlencoded, got %q", seenCT)
	}
	if tokResp.AccessToken != "tok_123" || !tokResp.IssuedAt.Equal(fixedTime) {
		t.Fatalf("unexpected token body: %+v", tokResp.TokenResult)
	}
	if tokResp.ETag != "W/\"v1\"" || tokResp.XRateLimitRemaining == nil || *tokResp.XRateLimitRemaining != 99 {
		t.Fatalf("unexpected response headers: ETag=%q rem=%v", tokResp.ETag, tokResp.XRateLimitRemaining)
	}
	if tokResp.XExpiresAt == nil || !tokResp.XExpiresAt.Equal(expHeaderTime) {
		t.Fatalf("unexpected X-Expires-At: %v", tokResp.XExpiresAt)
	}
	if !reflect.DeepEqual(tokResp.XScopes, []string{"read", "write"}) {
		t.Fatalf("unexpected X-Scopes: %v", tokResp.XScopes)
	}

	qStr := "compiler"
	limit := int64(50)
	listResp, err := cli.ListItems(ctx, ListItemsRequest{
		Tags: []string{"go", "openapi", "sdk"},
		IDs:  []int64{10, 20, 30},
		Filter: &SearchFilter{
			Q:     &qStr,
			Limit: &limit,
			Since: &fixedTime,
		},
	})
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	if !strings.Contains(seenRawQuery, "tags=go%2Copenapi%2Csdk") || !strings.Contains(seenRawQuery, "ids=10%7C20%7C30") {
		t.Fatalf("expected explode:false CSV & pipe-delimited wire query, got %q", seenRawQuery)
	}
	if listResp.Count != 3 || listResp.EchoQ != "compiler" {
		t.Fatalf("unexpected list response: %+v", listResp)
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
