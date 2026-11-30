package golang_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestZeroVendorLeakInBackend(t *testing.T) {
	t.Parallel()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(path, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(string(raw)), "telegram") {
			t.Errorf("vendor leak: %s contains 'telegram'", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpenAPI31SchemasEnumsMapsAllOfAnyOf(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.1.0",
		"info": { "title": "Schema31 API", "version": "1.0.0" },
		"paths": {
			"/items": {
				"post": {
					"operationId": "createItem",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/Item" }
							}
						}
					},
					"responses": {
						"200": {
							"description": "Status",
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/ItemStatus" }
								}
							}
						}
					}
				}
			},
			"/counts": {
				"get": {
					"operationId": "getCounts",
					"responses": {
						"200": {
							"description": "Counts map",
							"content": {
								"application/json": {
									"schema": {
										"type": "object",
										"additionalProperties": { "type": "integer", "format": "int64" }
									}
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"ItemStatus": {
					"type": "string",
					"enum": ["pending", "done"]
				},
				"BaseMeta": {
					"type": "object",
					"required": ["id"],
					"properties": {
						"id": { "type": "string" }
					}
				},
				"Item": {
					"allOf": [
						{ "$ref": "#/components/schemas/BaseMeta" },
						{
							"type": "object",
							"required": ["status", "nickname", "choice"],
							"properties": {
								"status": { "$ref": "#/components/schemas/ItemStatus" },
								"nickname": { "type": ["string", "null"] },
								"labels": {
									"type": "object",
									"additionalProperties": { "type": "string" }
								},
								"choice": {
									"anyOf": [
										{ "type": "string" },
										{ "type": "integer", "format": "int64" }
									]
								}
							}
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

	code, err := golang.Generate(&doc, golang.Options{Package: "schema31"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/schema31\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "schema31_gen.go"), code, 0o644)

	testSrc := `package schema31_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"example.com/schema31"
)

func TestRoundTrip(t *testing.T) {
	t.Parallel()
	srv := schema31.NewServer(schema31.Handlers{
		CreateItem: func(_ context.Context, req schema31.CreateItemRequest) (schema31.CreateItemResponse, error) {
			if req.ID != "1" || req.Nickname != nil || req.Status != schema31.ItemStatusPending || req.Labels["env"] != "prod" {
				t.Fatalf("unexpected request: %+v", req)
			}
			return schema31.CreateItemResponse{Result: schema31.ItemStatusDone}, nil
		},
		GetCounts: func(_ context.Context, _ schema31.GetCountsRequest) (schema31.GetCountsResponse, error) {
			return schema31.GetCountsResponse{Result: map[string]int64{"a": 3}}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	cli := schema31.NewClient(ts.Client())
	cli.BaseURL = ts.URL

	resp, err := cli.CreateItem(context.Background(), schema31.CreateItemRequest{
		Item: schema31.Item{
			BaseMeta: schema31.BaseMeta{ID: "1"},
			Status:   schema31.ItemStatusPending,
			Nickname: nil,
			Labels:   map[string]string{"env": "prod"},
			Choice:   schema31.StringOrInt64{String: new("ok")},
		},
	})
	if err != nil || resp.Result != schema31.ItemStatusDone {
		t.Fatalf("CreateItem failed: resp=%+v err=%v", resp, err)
	}

	counts, err := cli.GetCounts(context.Background(), schema31.GetCountsRequest{})
	if err != nil || counts.Result["a"] != 3 {
		t.Fatalf("GetCounts failed: counts=%+v err=%v", counts, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "schema31_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("schema31 test failed: %v\n%s", err, string(out))
	}
}
