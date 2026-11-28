package openapi_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestResolveComponentRefsAndDefsAndKeyOrder(t *testing.T) {
	raw := `{
		"openapi": "3.2.1",
		"info": { "title": "Component Indirection", "version": "1.0.0" },
		"$defs": {
			"PaginationMeta": {
				"type": "object",
				"required": ["total", "next_cursor"],
				"properties": {
					"zeta_first": { "type": "string" },
					"alpha_second": { "type": "integer" },
					"middle_third": { "type": "boolean" }
				}
			}
		},
		"paths": {
			"/repos/{owner}/{repo}/issues": {
				"$ref": "#/components/pathItems/RepoIssues"
			}
		},
		"components": {
			"pathItems": {
				"RepoIssues": {
					"parameters": [
						{ "$ref": "#/components/parameters/OwnerParam" },
						{ "$ref": "#/components/parameters/RepoParam" }
					],
					"post": {
						"operationId": "createIssue",
						"parameters": [
							{ "$ref": "#/components/parameters/DryRunQuery" }
						],
						"requestBody": {
							"$ref": "#/components/requestBodies/CreateIssueBody"
						},
						"responses": {
							"201": { "$ref": "#/components/responses/IssueCreated" }
						}
					}
				}
			},
			"parameters": {
				"OwnerParam": { "name": "owner", "in": "path", "required": true, "schema": { "type": "string" } },
				"RepoParam":  { "name": "repo", "in": "path", "required": true, "schema": { "type": "string" } },
				"DryRunQuery": { "name": "dry_run", "in": "query", "schema": { "type": "boolean" } }
			},
			"requestBodies": {
				"CreateIssueBody": {
					"required": true,
					"content": {
						"application/json": {
							"schema": { "$ref": "#/components/schemas/IssueInput" }
						}
					}
				}
			},
			"headers": {
				"ETagHeader": {
					"description": "Entity tag",
					"schema": { "type": "string" }
				}
			},
			"responses": {
				"IssueCreated": {
					"description": "Created",
					"headers": {
						"ETag": { "$ref": "#/components/headers/ETagHeader" }
					},
					"content": {
						"application/json": {
							"schema": { "$ref": "#/components/schemas/Issue" }
						}
					}
				}
			},
			"schemas": {
				"IssueInput": {
					"type": "object",
					"required": ["title"],
					"properties": {
						"title": { "type": "string" },
						"label": { "$ref": "#/$defs/LabelColor" }
					},
					"$defs": {
						"LabelColor": {
							"type": "string",
							"enum": ["red", "green", "blue"]
						}
					}
				},
				"Issue": {
					"type": "object",
					"properties": {
						"id":   { "type": "integer" },
						"meta": { "$ref": "#/$defs/PaginationMeta" }
					}
				}
			}
		}
	}`

	var doc openapi.Document
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if err := openapi.Resolve(&doc); err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// 1. Automatic JSON property order capture without x-apic-property-order
	meta := doc.Components.Schemas["PaginationMeta"]
	if meta == nil {
		t.Fatal("expected hoisted root $defs/PaginationMeta in components.schemas")
	}
	wantOrder := []string{"zeta_first", "alpha_second", "middle_third"}
	if !reflect.DeepEqual(meta.PropertyOrder, wantOrder) {
		t.Fatalf("PropertyOrder = %v, want %v", meta.PropertyOrder, wantOrder)
	}

	// 2. Nested schema $defs hoisted & rewritten
	if doc.Components.Schemas["LabelColor"] == nil {
		t.Fatal("expected nested $defs/LabelColor hoisted into components.schemas")
	}
	if gotRef := doc.Components.Schemas["IssueInput"].Properties["label"].Ref; gotRef != "#/components/schemas/LabelColor" {
		t.Fatalf("unexpected rewritten nested $defs ref: %q", gotRef)
	}

	// 3. Dereferenced pathItem, parameters, requestBody, response & header
	item := doc.Paths["/repos/{owner}/{repo}/issues"]
	if item == nil || item.Post == nil || len(item.Parameters) != 2 {
		t.Fatalf("unexpected resolved pathItem: %+v", item)
	}
	if item.Parameters[0].Name != "owner" || item.Post.Parameters[0].Name != "dry_run" {
		t.Fatalf("unexpected resolved parameters: path=%+v op=%+v", item.Parameters, item.Post.Parameters)
	}
	if item.Post.RequestBody == nil || item.Post.RequestBody.Content["application/json"].Schema.Ref != "#/components/schemas/IssueInput" {
		t.Fatalf("unexpected resolved requestBody: %+v", item.Post.RequestBody)
	}
	resp201 := item.Post.Responses["201"]
	if resp201 == nil || resp201.Headers["ETag"] == nil || resp201.Headers["ETag"].Schema.Type != "string" {
		t.Fatalf("unexpected resolved response/header: %+v", resp201)
	}
}

func TestResolveDetectsCircularComponentRefs(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.2.1",
		Paths: map[string]*openapi.PathItem{
			"/loop": {Ref: "#/components/pathItems/A"},
		},
		Components: &openapi.Components{
			PathItems: map[string]*openapi.PathItem{
				"A": {Ref: "#/components/pathItems/B"},
				"B": {Ref: "#/components/pathItems/A"},
			},
		},
	}
	err := openapi.Resolve(doc)
	if err == nil || !strings.Contains(err.Error(), "circular") {
		t.Fatalf("expected circular $ref error, got %v", err)
	}
}
