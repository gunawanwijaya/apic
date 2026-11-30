package golang_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

var updateGolden = flag.Bool("update", false, "update golden SDK snapshot files")

const goldenSpec = `{
	"openapi": "3.2.1",
	"info": { "title": "Golden API", "version": "1.0.0" },
	"servers": [{ "url": "https://api.example.com/v1" }],
	"security": [{ "bearerAuth": [] }],
	"paths": {
		"/users/{username}": {
			"put": {
				"operationId": "updateUserById",
				"summary": "Update user profile",
				"parameters": [
					{ "name": "username", "in": "path", "required": true, "schema": { "type": "string" } },
					{ "name": "dry_run", "in": "query", "schema": { "type": "boolean" } }
				],
				"requestBody": {
					"required": true,
					"content": {
						"application/json": {
							"schema": { "$ref": "#/components/schemas/User" }
						}
					}
				},
				"responses": {
					"200": {
						"description": "Updated",
						"headers": {
							"X-Rate-Limit": { "schema": { "type": "integer", "format": "int64" } },
							"X-Request-Id": { "schema": { "type": "string" } }
						},
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/User" }
							}
						}
					},
					"404": {
						"description": "Not found",
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/ApiErrorBody" }
							}
						}
					}
				}
			}
		},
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
					"204": { "description": "No Content" }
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
				"enum": ["admin", "member"]
			},
			"Tag": {
				"type": "object",
				"required": ["id", "name"],
				"properties": {
					"id": { "type": "integer", "format": "int64" },
					"name": { "type": "string" }
				}
			},
			"User": {
				"type": "object",
				"required": ["id", "username", "role"],
				"properties": {
					"id": { "type": "integer", "format": "int64" },
					"username": { "type": "string" },
					"avatar_url": { "type": "string" },
					"born_on": { "type": "string", "format": "date" },
					"role": { "$ref": "#/components/schemas/Role" }
				}
			},
			"ApiErrorBody": {
				"type": "object",
				"required": ["code", "message"],
				"properties": {
					"code": { "type": "string" },
					"message": { "type": "string" }
				}
			}
		}
	}
}`

func TestGoldenSDKSnapshots(t *testing.T) {
	t.Parallel()
	doc, err := openapi.ParseAndUpgrade([]byte(goldenSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}

	cases := []struct {
		name string
		file string
		opts golang.Options
	}{
		{
			name: "full_sdk",
			file: filepath.Join("testdata", "golden", "full_sdk.go.golden"),
			opts: golang.Options{Package: "golden"},
		},
		{
			name: "contract_only",
			file: filepath.Join("testdata", "golden", "contract_only.go.golden"),
			opts: golang.Options{
				Package:    "contract",
				Components: map[string]bool{"none": true},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := golang.Generate(doc, tc.opts)
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}

			if *updateGolden {
				if err := os.MkdirAll(filepath.Dir(tc.file), 0o755); err != nil {
					t.Fatalf("MkdirAll: %v", err)
				}
				if err := os.WriteFile(tc.file, got, 0o644); err != nil {
					t.Fatalf("WriteFile: %v", err)
				}
				return
			}

			want, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatalf("ReadFile(%s): %v (run with -update to create)", tc.file, err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("golden mismatch for %s (%s)\nRun: go test ./internal/backend/golang -run TestGoldenSDKSnapshots -update",
					tc.file, firstLineDiff(string(want), string(got)))
			}
		})
	}
}

func TestGenerateOptionsAndFormatError(t *testing.T) {
	t.Parallel()
	doc, err := openapi.ParseAndUpgrade([]byte(goldenSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}

	defOut, err := golang.Generate(doc, golang.Options{})
	if err != nil {
		t.Fatalf("Generate default package: %v", err)
	}
	if !bytes.Contains(defOut, []byte("\npackage sdk\n")) {
		t.Fatalf("expected default package sdk in output")
	}

	badPkg := "sdk\n" + strings.Repeat("// pad\n", 60) + "var 123bad"
	_, err = golang.Generate(doc, golang.Options{Package: badPkg})
	if err == nil || !strings.Contains(err.Error(), "gofmt generated source") || !strings.Contains(err.Error(), "lines omitted") {
		t.Fatalf("expected gofmt snippet error, got %v", err)
	}
}

func firstLineDiff(want, got string) string {
	wl := strings.Split(want, "\n")
	gl := strings.Split(got, "\n")
	n := min(len(wl), len(gl))
	for i := range n {
		if wl[i] != gl[i] {
			return "line " + itoa(i+1) + ":\nwant: " + wl[i] + "\ngot:  " + gl[i]
		}
	}
	return "line count differs: want " + itoa(len(wl)) + ", got " + itoa(len(gl))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
