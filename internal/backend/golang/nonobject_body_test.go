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

func TestNonObjectJSONRequestBodiesE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"info": { "title": "Non-Object Bodies API", "version": "1.0.0" },
		"paths": {
			"/tags/batch": {
				"post": {
					"operationId": "createTagsBatch",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": {
									"type": "array",
									"items": { "$ref": "#/components/schemas/Tag" }
								}
							}
						}
					},
					"responses": {
						"200": {
							"description": "Count",
							"content": {
								"application/json": {
									"schema": { "type": "integer", "format": "int64" }
								}
							}
						}
					}
				}
			},
			"/kv": {
				"post": {
					"operationId": "putMap",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": {
									"type": "object",
									"additionalProperties": { "type": "string" }
								}
							}
						}
					},
					"responses": {
						"200": {
							"description": "Echoed map",
							"content": {
								"application/json": {
									"schema": {
										"type": "object",
										"additionalProperties": { "type": "string" }
									}
								}
							}
						}
					}
				}
			},
			"/double": {
				"post": {
					"operationId": "doubleValue",
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": { "type": "integer", "format": "int64" }
							}
						}
					},
					"responses": {
						"200": {
							"description": "Doubled",
							"content": {
								"application/json": {
									"schema": { "type": "integer", "format": "int64" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"Tag": {
					"type": "object",
					"required": ["name"],
					"properties": {
						"name": { "type": "string" }
					}
				}
			}
		}
	}`

	var doc openapi.Document
	if err := json.Unmarshal([]byte(rawSpec), &doc); err != nil {
		t.Fatalf("Unmarshal spec: %v", err)
	}

	code, err := golang.Generate(&doc, golang.Options{Package: "nonobj"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/nonobj\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "sdk_gen.go"), code, 0o644)

	testSrc := `package nonobj_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"example.com/nonobj"
)

func TestNonObjectBodiesRoundTrip(t *testing.T) {
	t.Parallel()
	srv := nonobj.NewServer(nonobj.Handlers{
		CreateTagsBatch: func(_ context.Context, req nonobj.CreateTagsBatchRequest) (nonobj.CreateTagsBatchResponse, error) {
			return nonobj.CreateTagsBatchResponse{Result: int64(len(req.Body))}, nil
		},
		PutMap: func(_ context.Context, req nonobj.PutMapRequest) (nonobj.PutMapResponse, error) {
			return nonobj.PutMapResponse{Result: req.Body}, nil
		},
		DoubleValue: func(_ context.Context, req nonobj.DoubleValueRequest) (nonobj.DoubleValueResponse, error) {
			return nonobj.DoubleValueResponse{Result: req.Body * 2}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	cli := nonobj.NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	batchResp, err := cli.CreateTagsBatch(ctx, nonobj.CreateTagsBatchRequest{
		Body: []nonobj.Tag{{Name: "go"}, {Name: "openapi"}},
	})
	if err != nil || batchResp.Result != 2 {
		t.Fatalf("CreateTagsBatch: resp=%+v err=%v", batchResp, err)
	}

	mapResp, err := cli.PutMap(ctx, nonobj.PutMapRequest{
		Body: map[string]string{"env": "prod"},
	})
	if err != nil || mapResp.Result["env"] != "prod" {
		t.Fatalf("PutMap: resp=%+v err=%v", mapResp, err)
	}

	dblResp, err := cli.DoubleValue(ctx, nonobj.DoubleValueRequest{Body: 21})
	if err != nil || dblResp.Result != 42 {
		t.Fatalf("DoubleValue: resp=%+v err=%v", dblResp, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "roundtrip_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("nonobj test failed: %v\n%s", err, string(out))
	}
}
