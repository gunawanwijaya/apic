package golang_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

const refKey = "\x24ref"

func schemaRef(target string) map[string]any {
	return map[string]any{refKey: target}
}

func mustMarshalSpec(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return raw
}

func syntheticGenSpec(numOps int) []byte {
	numEntities := max(numOps/5, 4)

	schemas := map[string]any{
		"Status": map[string]any{
			"type":    "string",
			"enum":    []string{"open", "closed"},
			"default": "open",
		},
		"ErrNotFound": map[string]any{
			"type":     "object",
			"required": []string{"code"},
			"properties": map[string]any{
				"code": map[string]any{"type": "string"},
			},
		},
		"TextKind": map[string]any{
			"type":     "object",
			"required": []string{"type", "text"},
			"properties": map[string]any{
				"type": map[string]any{"type": "string", "const": "text"},
				"text": map[string]any{"type": "string"},
			},
		},
		"BinKind": map[string]any{
			"type":     "object",
			"required": []string{"type", "data"},
			"properties": map[string]any{
				"type": map[string]any{"type": "string", "const": "bin"},
				"data": map[string]any{"type": "string", "format": "byte"},
			},
		},
		"ContentUnion": map[string]any{
			"oneOf": []any{
				schemaRef("#/components/schemas/TextKind"),
				schemaRef("#/components/schemas/BinKind"),
			},
			"discriminator": map[string]any{
				"propertyName": "type",
				"mapping": map[string]string{
					"text": "#/components/schemas/TextKind",
					"bin":  "#/components/schemas/BinKind",
				},
			},
		},
	}

	for i := range numEntities {
		schemas[fmt.Sprintf("Model%d", i)] = map[string]any{
			"type":     "object",
			"required": []string{"id", "updated_at", "content"},
			"properties": map[string]any{
				"id":         map[string]any{"type": "string", "format": "uuid"},
				"status":     schemaRef("#/components/schemas/Status"),
				"updated_at": map[string]any{"type": "string", "format": "date-time"},
				"birth_date": map[string]any{"type": "string", "format": "date"},
				"digest":     map[string]any{"type": "string", "format": "byte"},
				"retries":    map[string]any{"type": "integer", "default": 3},
				"content":    schemaRef("#/components/schemas/ContentUnion"),
			},
		}
	}

	paths := make(map[string]any, numOps)
	for i := range numOps {
		modelRef := schemaRef(fmt.Sprintf("#/components/schemas/Model%d", i%numEntities))
		switch i % 3 {
		case 0:
			paths[fmt.Sprintf("/v1/models/%d/{id}", i)] = map[string]any{
				"get": map[string]any{
					"operationId": fmt.Sprintf("getModel%d", i),
					"security":    []any{map[string]any{"Bearer": []string{}}},
					"parameters": []any{
						map[string]any{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "string", "format": "uuid"}},
						map[string]any{"name": "tags", "in": "query", "style": "form", "explode": false, "schema": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
						map[string]any{"name": "session", "in": "cookie", "schema": map[string]any{"type": "string"}},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "ok",
							"headers": map[string]any{
								"X-Rate-Remaining": map[string]any{"schema": map[string]any{"type": "integer"}},
							},
							"content": map[string]any{
								"application/json": map[string]any{"schema": modelRef},
							},
						},
						"404": map[string]any{
							"content": map[string]any{
								"application/json": map[string]any{"schema": schemaRef("#/components/schemas/ErrNotFound")},
							},
						},
						"4XX": map[string]any{
							"content": map[string]any{
								"application/problem+json": map[string]any{},
							},
						},
					},
				},
			}
		case 1:
			paths[fmt.Sprintf("/v1/models/%d", i)] = map[string]any{
				"post": map[string]any{
					"operationId": fmt.Sprintf("createModel%d", i),
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{"schema": modelRef},
						},
					},
					"responses": map[string]any{
						"201": map[string]any{
							"description": "created",
							"content": map[string]any{
								"application/json": map[string]any{"schema": modelRef},
							},
						},
					},
				},
			}
		default:
			paths[fmt.Sprintf("/v1/forms/%d", i)] = map[string]any{
				"post": map[string]any{
					"operationId": fmt.Sprintf("submitForm%d", i),
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/x-www-form-urlencoded": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []string{"name"},
									"properties": map[string]any{
										"name": map[string]any{"type": "string"},
										"on":   map[string]any{"type": "string", "format": "date"},
										"sig":  map[string]any{"type": "string", "format": "byte"},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"content": map[string]any{
								"text/plain": map[string]any{"schema": map[string]any{"type": "string"}},
							},
						},
					},
				},
			}
		}
	}

	return mustMarshalSpec(map[string]any{
		"openapi": "3.2.1",
		"info":    map[string]any{"title": "BenchSDK", "version": "1.0.0"},
		"servers": []any{map[string]any{"url": "https://api.bench.example/v1"}},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"Bearer": map[string]any{"type": "http", "scheme": "bearer"},
			},
			"schemas": schemas,
		},
		"paths": paths,
	})
}

func FuzzGenerate(f *testing.F) {
	f.Add(syntheticGenSpec(6))
	f.Add(mustMarshalSpec(map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "Mini", "version": "1.0"},
		"paths": map[string]any{
			"/ping": map[string]any{
				"get": map[string]any{
					"operationId": "ping",
					"responses":   map[string]any{"204": map[string]any{}},
				},
			},
		},
	}))
	f.Add(mustMarshalSpec(map[string]any{
		"swagger": "2.0",
		"info":    map[string]any{"title": "Swag", "version": "1.0"},
		"definitions": map[string]any{
			"Pet": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
				},
			},
		},
		"paths": map[string]any{
			"/pets": map[string]any{
				"get": map[string]any{
					"operationId": "listPets",
					"responses": map[string]any{
						"200": map[string]any{
							"description": "ok",
							"schema": map[string]any{
								"type":  "array",
								"items": schemaRef("#/definitions/Pet"),
							},
						},
					},
				},
			},
		},
	}))

	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := openapi.ParseAndUpgrade(data, openapi.UpgradeOptions{})
		if err != nil {
			return
		}
		for _, comps := range []map[string]bool{nil, {"none": true}} {
			code, err := golang.Generate(doc, golang.Options{Package: "fuzzsdk", Components: comps})
			if err != nil {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "sdk_gen.go", code, parser.AllErrors)
			if err != nil {
				t.Fatalf("generated invalid Go AST: %v\n%s", err, code)
			}
			if file.Name.Name != "fuzzsdk" {
				t.Fatalf("got package %q, want fuzzsdk", file.Name.Name)
			}
		}
	})
}

func TestGenerateDeterminism(t *testing.T) {
	t.Parallel()
	doc, err := openapi.ParseAndUpgrade(syntheticGenSpec(24), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	modes := []struct {
		name  string
		comps map[string]bool
	}{
		{"full", nil},
		{"client", map[string]bool{"client": true}},
		{"server", map[string]bool{"server": true}},
		{"contract", map[string]bool{"none": true}},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			baseline, err := golang.Generate(doc, golang.Options{Package: "det", Components: m.comps})
			if err != nil {
				t.Fatalf("Generate baseline: %v", err)
			}
			for i := range 10 {
				got, err := golang.Generate(doc, golang.Options{Package: "det", Components: m.comps})
				if err != nil {
					t.Fatalf("Generate run %d: %v", i, err)
				}
				if !bytes.Equal(baseline, got) {
					t.Fatalf("nondeterministic output on run %d (%d vs %d bytes)", i, len(baseline), len(got))
				}
			}
		})
	}
}

func BenchmarkGenerate(b *testing.B) {
	cases := []struct {
		name   string
		numOps int
		comps  map[string]bool
	}{
		{"Small10Ops/Full", 10, nil},
		{"Medium50Ops/Full", 50, nil},
		{"Large200Ops/Full", 200, nil},
		{"Large200Ops/ClientOnly", 200, map[string]bool{"client": true}},
		{"Large200Ops/ContractOnly", 200, map[string]bool{"none": true}},
	}
	for _, tc := range cases {
		doc, err := openapi.ParseAndUpgrade(syntheticGenSpec(tc.numOps), openapi.UpgradeOptions{})
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var totalBytes int64
			for b.Loop() {
				code, err := golang.Generate(doc, golang.Options{Package: "benchsdk", Components: tc.comps})
				if err != nil {
					b.Fatal(err)
				}
				totalBytes = int64(len(code))
			}
			b.SetBytes(totalBytes)
		})
	}
}
