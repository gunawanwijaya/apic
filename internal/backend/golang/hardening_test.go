package golang_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestHardenedOpenAPI31BooleanSchemasNullableRefsEnumParamsAndFileMaps(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.1.0",
		"info": { "title": "Hardened API", "version": "1.0.0" },
		"paths": {
			"/ping": {
				"get": {
					"operationId": "ping",
					"responses": {
						"200": {
							"description": "Public by default when no global security",
							"content": { "application/json; charset=utf-8": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/records": {
				"post": {
					"operationId": "createRecord",
					"security": [{ "bearerAuth": [] }],
					"parameters": [
						{
							"name": "role",
							"in": "query",
							"required": true,
							"schema": { "$ref": "#/components/schemas/Role" }
						}
					],
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/Record" }
							}
						}
					},
					"responses": {
						"200": {
							"description": "Echoed record",
							"content": { "application/json": { "schema": { "$ref": "#/components/schemas/Record" } } }
						}
					}
				}
			},
			"/bundle": {
				"post": {
					"operationId": "uploadMapBundle",
					"requestBody": {
						"required": true,
						"content": {
							"multipart/form-data": {
								"schema": {
									"type": "object",
									"required": ["files", "wrapped"],
									"properties": {
										"files": {
											"type": "object",
											"additionalProperties": { "$ref": "#/components/schemas/UploadFile" }
										},
										"wrapped": { "$ref": "#/components/schemas/ComposedUpload" }
									}
								}
							}
						}
					},
					"responses": {
						"200": {
							"description": "Total bytes",
							"content": { "application/json": { "schema": { "type": "integer", "format": "int64" } } }
						}
					}
				}
			}
		},
		"components": {
			"securitySchemes": {
				"bearerAuth": { "type": "http", "scheme": "bearer" }
			},
			"schemas": {
				"Role": {
					"type": "string",
					"enum": ["admin", "viewer"]
				},
				"Owner": {
					"type": "object",
					"additionalProperties": false,
					"required": ["handle"],
					"properties": {
						"handle": { "type": "string" }
					}
				},
				"Record": {
					"type": "object",
					"additionalProperties": false,
					"required": ["nickname", "owner"],
					"properties": {
						"nickname": { "type": ["string", "null"] },
						"owner": {
							"anyOf": [
								{ "$ref": "#/components/schemas/Owner" },
								{ "type": "null" }
							]
						},
						"extra": {
							"type": "object",
							"additionalProperties": true
						}
					}
				},
				"UploadFile": {
					"type": "string",
					"format": "binary",
					"x-apic-kind": "file"
				},
				"BaseUpload": {
					"type": "object",
					"required": ["doc"],
					"properties": {
						"doc": { "$ref": "#/components/schemas/UploadFile" }
					}
				},
				"ComposedUpload": {
					"allOf": [
						{ "$ref": "#/components/schemas/BaseUpload" },
						{
							"type": "object",
							"required": ["tag"],
							"properties": { "tag": { "type": "string" } }
						}
					]
				}
			}
		}
	}`

	var doc openapi.Document
	if err := json.Unmarshal([]byte(rawSpec), &doc); err != nil {
		t.Fatalf("Unmarshal spec: %v", err)
	}

	code, err := golang.Generate(&doc, golang.Options{Package: "hardened"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/hardened\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "hardened_gen.go"), code, 0o644)

	testSrc := `package hardened_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/hardened"
)

func TestHardenedEndToEnd(t *testing.T) {
	t.Parallel()
	// 1. Required nullable fields marshal explicit "null" on wire
	rawRec, err := json.Marshal(hardened.Record{Nickname: nil, Owner: nil})
	if err != nil {
		t.Fatalf("Marshal Record: %v", err)
	}
	if !strings.Contains(string(rawRec), "\"nickname\":null") || !strings.Contains(string(rawRec), "\"owner\":null") {
		t.Fatalf("expected explicit null keys for required nullable fields, got %s", rawRec)
	}

	srv := hardened.NewServer(hardened.Handlers{
		Auth: func(ctx context.Context, c hardened.AuthCredentials) (context.Context, error) {
			if c.BearerAuth != "ok_tok" {
				return nil, &hardened.APIError{ErrorCode: http.StatusUnauthorized, Description: "bad token"}
			}
			return ctx, nil
		},
		Ping: func(_ context.Context, _ hardened.PingRequest) (hardened.PingResponse, error) {
			return hardened.PingResponse{Result: "pong"}, nil
		},
		CreateRecord: func(_ context.Context, req hardened.CreateRecordRequest) (hardened.CreateRecordResponse, error) {
			if req.Role != hardened.RoleAdmin {
				t.Fatalf("expected RoleAdmin, got %q", req.Role)
			}
			return hardened.CreateRecordResponse{
				Record: hardened.Record{
					Nickname: req.Nickname,
					Owner:    req.Owner,
					Extra:    req.Extra,
				},
			}, nil
		},
		UploadMapBundle: func(_ context.Context, req hardened.UploadMapBundleRequest) (hardened.UploadMapBundleResponse, error) {
			var n int64
			for _, f := range req.Files {
				b, err := io.Copy(io.Discard, f)
				if err != nil {
					return hardened.UploadMapBundleResponse{}, err
				}
				n += b
			}
			b, err := io.Copy(io.Discard, req.Wrapped.Doc)
			if err != nil {
				return hardened.UploadMapBundleResponse{}, err
			}
			return hardened.UploadMapBundleResponse{Result: n + b}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	ctx := context.Background()
	baseRT := ts.Client().Transport

	unauthCli := hardened.NewClient(&http.Client{Transport: baseRT})
	unauthCli.BaseURL = ts.URL

	// 2. Ping is public (no global security, no op security)
	pong, err := unauthCli.Ping(ctx, hardened.PingRequest{})
	if err != nil || pong.Result != "pong" {
		t.Fatalf("Ping failed: %+v err=%v", pong, err)
	}

	// 3. CreateRecord requires bearerAuth
	_, err = unauthCli.CreateRecord(ctx, hardened.CreateRecordRequest{Role: hardened.RoleAdmin})
	var apiErr *hardened.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on protected CreateRecord, got %v", err)
	}

	authCli := hardened.NewClient(&http.Client{
		Transport: hardened.BearerAuthTransport{Base: baseRT, Token: "ok_tok"},
	})
	authCli.BaseURL = ts.URL

	rec, err := authCli.CreateRecord(ctx, hardened.CreateRecordRequest{
		Role: hardened.RoleAdmin,
		Record: hardened.Record{
			Nickname: nil,
			Owner:    &hardened.Owner{Handle: "ada"},
			Extra:    map[string]json.RawMessage{"k": json.RawMessage("123")},
		},
	})
	if err != nil || rec.Nickname != nil || rec.Owner == nil || rec.Owner.Handle != "ada" || string(rec.Extra["k"]) != "123" {
		t.Fatalf("CreateRecord mismatch: %+v err=%v", rec, err)
	}

	// 4. map[string]InputFile + allOf embedded InputFile multipart upload
	up, err := unauthCli.UploadMapBundle(ctx, hardened.UploadMapBundleRequest{
		Files: map[string]hardened.InputFile{
			"a": {Filename: "a.bin", Reader: bytes.NewReader([]byte("12345"))},
			"b": {Filename: "b.bin", Reader: bytes.NewReader([]byte("678"))},
		},
		Wrapped: hardened.ComposedUpload{
			BaseUpload: hardened.BaseUpload{
				Doc: hardened.InputFile{Filename: "doc.bin", Reader: bytes.NewReader([]byte("90"))},
			},
			Tag: "v1",
		},
	})
	if err != nil || up.Result != 10 {
		t.Fatalf("UploadMapBundle got %+v err=%v, want 10 bytes", up, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "hardened_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hardened test failed: %v\n%s", err, string(out))
	}
}
