package openapi_test

import (
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestUpgradeSwagger2ToOpenAPI32(t *testing.T) {
	swagger2 := `{
		"swagger": "2.0",
		"info": { "title": "Legacy Petstore", "version": "1.0.0" },
		"host": "api.example.com",
		"basePath": "/v1",
		"schemes": ["https"],
		"consumes": ["application/json"],
		"produces": ["application/json"],
		"securityDefinitions": {
			"basicAuth": { "type": "basic", "description": "HTTP Basic" },
			"apiKey": { "type": "apiKey", "in": "header", "name": "X-API-Key" }
		},
		"definitions": {
			"Pet": {
				"type": "object",
				"required": ["id", "name"],
				"properties": {
					"id": { "type": "integer", "format": "int64", "minimum": 0, "exclusiveMinimum": true },
					"name": { "type": "string", "x-nullable": true, "example": "Rex" }
				}
			}
		},
		"paths": {
			"/pets/{id}": {
				"get": {
					"operationId": "getPet",
					"parameters": [
						{ "name": "id", "in": "path", "required": true, "type": "integer", "format": "int64" },
						{ "name": "tags", "in": "query", "type": "array", "items": { "type": "string" }, "collectionFormat": "csv" }
					],
					"responses": {
						"200": {
							"description": "Found",
							"schema": { "$ref": "#/definitions/Pet" }
						}
					}
				}
			},
			"/pets/{id}/avatar": {
				"post": {
					"operationId": "uploadAvatar",
					"consumes": ["multipart/form-data"],
					"parameters": [
						{ "name": "id", "in": "path", "required": true, "type": "integer", "format": "int64" },
						{ "name": "avatar", "in": "formData", "required": true, "type": "file" },
						{ "name": "caption", "in": "formData", "type": "string" }
					],
					"responses": {
						"204": { "description": "Uploaded" }
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(swagger2), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade Swagger 2.0: %v", err)
	}
	if doc.OpenAPI != openapi.Version32 {
		t.Fatalf("expected OpenAPI %s, got %q", openapi.Version32, doc.OpenAPI)
	}
	if len(doc.Servers) != 1 || doc.Servers[0].URL != "https://api.example.com/v1" {
		t.Fatalf("unexpected servers: %+v", doc.Servers)
	}
	basic := doc.Components.SecuritySchemes["basicAuth"]
	if basic == nil || basic.Type != "http" || basic.Scheme != "basic" {
		t.Fatalf("expected upgraded http/basic scheme, got %+v", basic)
	}
	pet := doc.Components.Schemas["Pet"]
	if pet == nil || !pet.Properties["name"].Nullable || pet.Properties["name"].Type != "string" {
		t.Fatalf("expected nullable string on Pet.name, got %+v", pet)
	}
	if pet.Properties["id"].ExclusiveMinimum == nil || *pet.Properties["id"].ExclusiveMinimum != 0 || pet.Properties["id"].Minimum != nil {
		t.Fatalf("expected numeric exclusiveMinimum=0 on Pet.id, got %+v", pet.Properties["id"])
	}

	getOp := doc.Paths["/pets/{id}"].Get
	if getOp == nil || getOp.Responses["200"].Content["application/json"].Schema.Ref != "#/components/schemas/Pet" {
		t.Fatalf("expected rewritten #/components/schemas/Pet response ref, got %+v", getOp)
	}
	if getOp.Parameters[1].Explode == nil || *getOp.Parameters[1].Explode != false {
		t.Fatalf("expected csv collectionFormat -> explode=false, got %+v", getOp.Parameters[1])
	}

	upOp := doc.Paths["/pets/{id}/avatar"].Post
	mp := upOp.RequestBody.Content["multipart/form-data"]
	if mp == nil || mp.Schema.Properties["avatar"].XKind != "file" || doc.Components.Schemas["InputFile"] == nil {
		t.Fatalf("expected formData file upgraded to multipart InputFile, got %+v", upOp.RequestBody)
	}
}

func TestUpgradeOpenAPI30NullableRefAndTarget31Clamp(t *testing.T) {
	oas30 := `{
		"openapi": "3.0.3",
		"info": { "title": "Nullable 3.0", "version": "1.0.0" },
		"x-webhooks": {
			"ping": {
				"post": {
					"operationId": "onPing",
					"responses": { "200": { "description": "OK" } }
				}
			}
		},
		"paths": {
			"/search": {
				"query": {
					"operationId": "queryUsers",
					"responses": {
						"200": {
							"summary": "Streamed matches",
							"content": {
								"application/jsonl": {
									"itemSchema": { "$ref": "#/components/schemas/User" }
								}
							}
						}
					}
				},
				"get": {
					"operationId": "getCurrentUser",
					"responses": {
						"200": {
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/Wrapper" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"User": {
					"type": "object",
					"properties": { "handle": { "type": "string", "nullable": true } }
				},
				"Wrapper": {
					"type": "object",
					"properties": {
						"directRef": { "$ref": "#/components/schemas/User", "nullable": true },
						"allOfRef": { "allOf": [{ "$ref": "#/components/schemas/User" }], "nullable": true }
					}
				}
			}
		}
	}`

	doc32, err := openapi.ParseAndUpgrade([]byte(oas30), openapi.UpgradeOptions{Target: "3.2"})
	if err != nil {
		t.Fatalf("ParseAndUpgrade 3.0 -> 3.2: %v", err)
	}
	if doc32.OpenAPI != "3.2.1" || doc32.Webhooks["ping"] == nil || doc32.Paths["/search"].Query == nil {
		t.Fatalf("expected 3.2.1 with promoted webhook and QUERY op, got %+v", doc32)
	}
	wrap := doc32.Components.Schemas["Wrapper"]
	if len(wrap.Properties["directRef"].AnyOf) != 2 || !wrap.Properties["directRef"].AnyOf[1].IsNullOnly() {
		t.Fatalf("expected nullable $ref -> 2-branch anyOf [ref, null], got %+v", wrap.Properties["directRef"])
	}
	if len(wrap.Properties["allOfRef"].AnyOf) != 2 || !wrap.Properties["allOfRef"].AnyOf[1].IsNullOnly() {
		t.Fatalf("expected nullable single-allOf $ref -> 2-branch anyOf [ref, null], got %+v", wrap.Properties["allOfRef"])
	}

	raw31, err := openapi.UpgradeBytes([]byte(oas30), openapi.UpgradeOptions{Target: "3.1"})
	if err != nil {
		t.Fatalf("UpgradeBytes target 3.1: %v", err)
	}
	s31 := string(raw31)
	if !strings.Contains(s31, `"openapi": "3.1.1"`) || strings.Contains(s31, `"query"`) || strings.Contains(s31, `"itemSchema"`) {
		t.Fatalf("expected 3.1 clamp to strip query and itemSchema, got:\n%s", s31)
	}
}
