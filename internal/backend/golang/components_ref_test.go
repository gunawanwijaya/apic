package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestComponentRefsDefsTreeShakingAndFieldOrderE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"info": { "title": "GitHub & Pydantic Style", "version": "1.0.0" },
		"$defs": {
			"UnusedDef": {
				"type": "object",
				"properties": { "ghost": { "type": "string" } }
			}
		},
		"paths": {
			"/orgs/{org}/repos": {
				"$ref": "#/components/pathItems/OrgRepos"
			},
			"/unused": {
				"get": {
					"operationId": "getUnused",
					"responses": {
						"200": {
							"content": {
								"application/json": {
									"schema": { "$ref": "#/$defs/UnusedDef" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"pathItems": {
				"OrgRepos": {
					"parameters": [
						{ "$ref": "#/components/parameters/OrgParam" }
					],
					"post": {
						"operationId": "createRepo",
						"parameters": [
							{ "$ref": "#/components/parameters/PerPageParam" }
						],
						"requestBody": {
							"$ref": "#/components/requestBodies/CreateRepoBody"
						},
						"responses": {
							"201": { "$ref": "#/components/responses/RepoCreated" }
						}
					}
				}
			},
			"parameters": {
				"OrgParam": {
					"name": "org",
					"in": "path",
					"required": true,
					"schema": { "type": "string" }
				},
				"PerPageParam": {
					"name": "per_page",
					"in": "query",
					"schema": { "type": "integer" }
				}
			},
			"requestBodies": {
				"CreateRepoBody": {
					"required": true,
					"content": {
						"application/json": {
							"schema": { "$ref": "#/components/schemas/RepoInput" }
						}
					}
				}
			},
			"responses": {
				"RepoCreated": {
					"description": "Created",
					"content": {
						"application/json": {
							"schema": { "$ref": "#/components/schemas/Repo" }
						}
					}
				}
			},
			"schemas": {
				"RepoInput": {
					"type": "object",
					"required": ["zeta_name", "visibility"],
					"properties": {
						"zeta_name": { "type": "string" },
						"alpha_desc": { "type": "string" },
						"visibility": { "$ref": "#/$defs/Visibility" }
					},
					"$defs": {
						"Visibility": {
							"type": "string",
							"enum": ["public", "private"]
						}
					}
				},
				"Repo": {
					"type": "object",
					"required": ["id", "full_name", "visibility"],
					"properties": {
						"id": { "type": "integer" },
						"full_name": { "type": "string" },
						"visibility": { "$ref": "#/components/schemas/RepoInput/$defs/Visibility" }
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{
		Package: "ghsdk",
		Methods: []string{"createRepo"},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	src := string(code)
	if strings.Contains(src, "UnusedDef") {
		t.Fatalf("expected tree-shaker to prune unreachable $defs/UnusedDef:\n%s", src)
	}
	_, structBlock, ok := strings.Cut(src, "type RepoInput struct {")
	if !ok {
		t.Fatalf("missing RepoInput struct:\n%s", src)
	}
	zetaIdx := strings.Index(structBlock, "ZetaName ")
	alphaIdx := strings.Index(structBlock, "AlphaDesc ")
	visIdx := strings.Index(structBlock, "Visibility ")
	if zetaIdx < 0 || alphaIdx < 0 || visIdx < 0 || zetaIdx >= alphaIdx || alphaIdx >= visIdx {
		t.Fatalf("expected exact source JSON field order (ZetaName -> AlphaDesc -> Visibility), got:\n%s", structBlock)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/ghsdk\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)

	harness := `package ghsdk

import (
	"context"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestComponentRefRoundTrip(t *testing.T) {
	t.Parallel()
	// Verify struct field order via reflection matches JSON declaration order
	rt := reflect.TypeFor[RepoInput]()
	if rt.NumField() != 3 || rt.Field(0).Name != "ZetaName" || rt.Field(1).Name != "AlphaDesc" || rt.Field(2).Name != "Visibility" {
		t.Fatalf("unexpected RepoInput field order: %v, %v, %v", rt.Field(0).Name, rt.Field(1).Name, rt.Field(2).Name)
	}

	srv := NewServer(Handlers{
		CreateRepo: func(ctx context.Context, req CreateRepoRequest) (CreateRepoResponse, error) {
			var page int64
			if req.PerPage != nil {
				page = *req.PerPage
			}
			return CreateRepoResponse{
				Repo: Repo{
					ID:         100 + page,
					FullName:   req.Org + "/" + req.ZetaName,
					Visibility: req.Visibility,
				},
			}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL

	perPage := int64(25)
	resp, err := cli.CreateRepo(context.Background(), CreateRepoRequest{
		Org:     "acme",
		PerPage: &perPage,
		RepoInput: RepoInput{
			ZetaName:   "compiler",
			Visibility: VisibilityPrivate,
		},
	})
	if err != nil {
		t.Fatalf("CreateRepo: %v", err)
	}
	if resp.ID != 125 || resp.FullName != "acme/compiler" || resp.Visibility != VisibilityPrivate {
		t.Fatalf("unexpected response: %+v", resp)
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
