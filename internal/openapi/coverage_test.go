package openapi_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

const (
	kRef  = "\x24ref"
	kDefs = "\x24defs"
	kSelf = "\x24self"
)

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return raw
}

func TestSwagger2ComprehensiveUpgrade(t *testing.T) {
	// Exercise host/basePath variants, global consumes/produces, securityDefinitions (basic, oauth2 accessCode/application, apiKey),
	// top-level parameters & responses, path-level params, body/formData/file params, collectionFormat (multi/csv/ssv/pipes),
	// response headers, binary file responses, and #/definitions, #/parameters, #/responses ref rewriting.
	spec := map[string]any{
		"swagger":  "2.0",
		"info":     map[string]any{"title": "FullSwag", "version": "1.0"},
		"host":     "api.swag.example",
		"basePath": "v2",
		"consumes": []string{"application/json"},
		"produces": []string{"application/json"},
		"securityDefinitions": map[string]any{
			"BasicAuth": map[string]any{"type": "basic", "description": "HTTP Basic"},
			"OAuthCode": map[string]any{
				"type":             "oauth2",
				"description":      "Auth code",
				"flow":             "accessCode",
				"authorizationUrl": "https://auth.example/authorize",
				"tokenUrl":         "https://auth.example/token",
				"scopes":           map[string]any{"read": "Read data"},
			},
			"OAuthApp": map[string]any{
				"type":     "oauth2",
				"flow":     "application",
				"tokenUrl": "https://auth.example/token",
			},
			"ApiKey": map[string]any{"type": "apiKey", "name": "X-API-Key", "in": "header"},
		},
		"parameters": map[string]any{
			"PageParam": map[string]any{"name": "page", "in": "query", "type": "integer", "default": 1},
			"BodySkip":  map[string]any{"name": "body", "in": "body", "schema": map[string]any{"type": "object"}},
		},
		"responses": map[string]any{
			"ErrResp": map[string]any{
				"description": "Error",
				"headers": map[string]any{
					"X-Err-Code": map[string]any{"type": "string", "description": "err code"},
					"X-Schema":   map[string]any{"schema": map[string]any{"type": "integer"}},
				},
				"schema": map[string]any{kRef: "#/definitions/Err"},
			},
		},
		"definitions": map[string]any{
			"Err": map[string]any{
				"type":       "object",
				"properties": map[string]any{"msg": map[string]any{"type": "string"}},
			},
			"Payload": map[string]any{
				"type":       "object",
				"properties": map[string]any{"name": map[string]any{"type": "string"}},
			},
		},
		"paths": map[string]any{
			"/items/{id}": map[string]any{
				"parameters": []any{
					map[string]any{"name": "id", "in": "path", "type": "string"},
					map[string]any{"name": "ignored_body", "in": "body", "schema": map[string]any{"type": "object"}},
				},
				"get": map[string]any{
					"operationId": "getItem",
					"parameters": []any{
						map[string]any{kRef: "#/parameters/PageParam"},
						map[string]any{"name": "m", "in": "query", "type": "array", "collectionFormat": "multi", "items": map[string]any{"type": "string"}},
						map[string]any{"name": "c", "in": "query", "type": "array", "collectionFormat": "csv", "items": map[string]any{"type": "string"}},
						map[string]any{"name": "s", "in": "query", "type": "array", "collectionFormat": "ssv", "items": map[string]any{"type": "string"}},
						map[string]any{"name": "p", "in": "query", "type": "array", "collectionFormat": "pipes", "items": map[string]any{"type": "integer"}},
					},
					"responses": map[string]any{
						"200": map[string]any{"description": "bin", "schema": map[string]any{"type": "file"}},
						"400": map[string]any{kRef: "#/responses/ErrResp"},
					},
				},
				"post": map[string]any{
					"operationId": "createItem",
					"parameters": []any{
						map[string]any{"name": "body", "in": "body", "required": true, "description": "item payload", "schema": map[string]any{kRef: "#/definitions/Payload"}},
					},
					"responses": map[string]any{"201": map[string]any{"description": "created"}},
				},
			},
			"/upload": map[string]any{
				"post": map[string]any{
					"operationId": "uploadForm",
					"consumes":    []string{"multipart/form-data"},
					"parameters": []any{
						map[string]any{"name": "doc", "in": "formData", "type": "file", "required": true, "description": "upload"},
						map[string]any{"name": "note", "in": "formData", "type": "string"},
					},
					"responses": map[string]any{"200": map[string]any{"description": "ok"}},
				},
			},
			"/form": map[string]any{
				"post": map[string]any{
					"operationId": "submitUrlForm",
					"consumes":    []string{"application/x-www-form-urlencoded"},
					"parameters": []any{
						map[string]any{"name": "grant", "in": "formData", "type": "string", "required": true},
					},
					"responses": map[string]any{"200": map[string]any{"description": "ok"}},
				},
			},
		},
	}

	doc, err := openapi.ParseAndUpgrade(mustJSON(t, spec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade swagger2: %v", err)
	}
	if doc.OpenAPI != openapi.Version32 {
		t.Fatalf("got version %q, want %q", doc.OpenAPI, openapi.Version32)
	}
	if len(doc.Servers) != 1 || doc.Servers[0].URL != "https://api.swag.example/v2" {
		t.Fatalf("unexpected servers: %+v", doc.Servers)
	}
	if doc.Components.SecuritySchemes["BasicAuth"].Scheme != "basic" {
		t.Fatalf("expected basic auth scheme: %+v", doc.Components.SecuritySchemes["BasicAuth"])
	}
	if doc.Paths["/upload"].Post.RequestBody.Content["multipart/form-data"] == nil {
		t.Fatal("expected multipart/form-data requestBody on /upload")
	}
	if doc.Paths["/form"].Post.RequestBody.Content["application/x-www-form-urlencoded"] == nil {
		t.Fatal("expected application/x-www-form-urlencoded requestBody on /form")
	}

	// Also cover basePath-only Swagger 2.0 (no host) and produces-empty file response
	baseOnly := map[string]any{
		"swagger":  "2.0",
		"info":     map[string]any{"title": "BaseOnly", "version": "1.0"},
		"basePath": "/api",
		"paths": map[string]any{
			"/dl": map[string]any{
				"get": map[string]any{
					"responses": map[string]any{
						"200": map[string]any{"description": "file", "schema": map[string]any{"type": "file"}},
					},
				},
			},
			"/emptybody": map[string]any{
				"post": map[string]any{
					"parameters": []any{map[string]any{"name": "b", "in": "body"}},
					"responses":  map[string]any{"200": map[string]any{"description": "ok"}},
				},
			},
		},
	}
	doc2, err := openapi.ParseAndUpgrade(mustJSON(t, baseOnly), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("basePath-only swagger2: %v", err)
	}
	if len(doc2.Servers) != 1 || doc2.Servers[0].URL != "/api" {
		t.Fatalf("unexpected basePath-only servers: %+v", doc2.Servers)
	}
	if doc2.Paths["/dl"].Get.Responses["200"].Content["application/octet-stream"] == nil {
		t.Fatal("expected application/octet-stream for produces-empty file response")
	}
}

func TestOAS30And31UpgradeAndClamp31(t *testing.T) {
	// Exercise OAS 3.0 -> 3.2: exclusiveMin/Max booleans, example->examples, all nullable branches,
	// x-webhooks promotion, multipart contentMediaType/ref promotion, components.* walking, additionalOperations.
	oas30 := map[string]any{
		"openapi": "3.0.3",
		"info":    map[string]any{"title": "OAS30Full", "version": "1.0"},
		"x-webhooks": map[string]any{
			"evt": map[string]any{
				"post": map[string]any{
					"requestBody": map[string]any{
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"type": "string", "nullable": true},
							},
						},
					},
					"responses": map[string]any{"200": map[string]any{"description": "ok"}},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"Base": map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "string"}}},
				"Bin":  map[string]any{"type": "string", "contentMediaType": "application/octet-stream"},
				"Box": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"exMinTrue":   map[string]any{"type": "number", "minimum": 1, "exclusiveMinimum": true, "example": 2},
						"exMinDangle": map[string]any{"type": "number", "exclusiveMinimum": true},
						"exMinFalse":  map[string]any{"type": "number", "minimum": 0, "exclusiveMinimum": false},
						"exMaxTrue":   map[string]any{"type": "number", "maximum": 10, "exclusiveMaximum": true},
						"exMaxDangle": map[string]any{"type": "number", "exclusiveMaximum": true},
						"exMaxFalse":  map[string]any{"type": "number", "maximum": 10, "exclusiveMaximum": false},
						"nullAllOf":   map[string]any{"nullable": true, "allOf": []any{map[string]any{kRef: "#/components/schemas/Base"}}},
						"nullRef":     map[string]any{"nullable": true, kRef: "#/components/schemas/Base"},
						"nullOneOf":   map[string]any{"nullable": true, "oneOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "integer"}}},
						"nullArrType": map[string]any{"nullable": true, "type": []any{"string"}},
						"nullOnly":    map[string]any{"nullable": true, "type": "null"},
					},
				},
			},
			"requestBodies": map[string]any{
				"MultiRB": map[string]any{
					"content": map[string]any{
						"multipart/form-data": map[string]any{
							"schema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"fileRef": map[string]any{kRef: "#/components/schemas/Bin"},
									"rawBin":  map[string]any{"type": "string", "format": "binary"},
								},
							},
						},
					},
				},
			},
		},
		"paths": map[string]any{
			"/up": map[string]any{
				"post": map[string]any{
					"operationId": "up",
					"requestBody": map[string]any{kRef: "#/components/requestBodies/MultiRB"},
					"responses":   map[string]any{"200": map[string]any{"description": "ok"}},
				},
				"additionalOperations": map[string]any{
					"COPY": map[string]any{
						"operationId": "copyUp",
						"requestBody": map[string]any{
							"content": map[string]any{
								"multipart/form-data": map[string]any{
									"schema": map[string]any{"type": "object", "properties": map[string]any{"f": map[string]any{"type": "string", "format": "binary"}}},
								},
							},
						},
						"responses": map[string]any{"200": map[string]any{"description": "ok"}},
					},
				},
			},
		},
	}

	doc30, err := openapi.ParseAndUpgrade(mustJSON(t, oas30), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade 3.0: %v", err)
	}
	if doc30.Webhooks["evt"] == nil {
		t.Fatal("expected x-webhooks promoted to webhooks")
	}
	if doc30.Components.Schemas["Bin"].XKind != "file" {
		t.Fatalf("expected Bin promoted to x-apic-kind=file, got %+v", doc30.Components.Schemas["Bin"])
	}
	box := doc30.Components.Schemas["Box"]
	if box.Properties["exMinTrue"].ExclusiveMinimum == nil || *box.Properties["exMinTrue"].ExclusiveMinimum != 1 {
		t.Fatalf("expected numeric exclusiveMinimum=1, got %+v", box.Properties["exMinTrue"])
	}
	if box.Properties["exMaxTrue"].ExclusiveMaximum == nil || *box.Properties["exMaxTrue"].ExclusiveMaximum != 10 {
		t.Fatalf("expected numeric exclusiveMaximum=10, got %+v", box.Properties["exMaxTrue"])
	}

	// Exercise OAS 3.1 -> 3.2 (x-webhooks) AND OAS 3.2 -> 3.1 clamping (including components.mediaTypes inlining + itemSchema)
	oas31 := map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "OAS31", "version": "1.0"},
		"x-webhooks": map[string]any{
			"hook": map[string]any{
				"post": map[string]any{"responses": map[string]any{"200": map[string]any{"description": "ok"}}},
			},
		},
		"paths": map[string]any{},
	}
	doc31, err := openapi.ParseAndUpgrade(mustJSON(t, oas31), openapi.UpgradeOptions{})
	if err != nil || doc31.Webhooks["hook"] == nil {
		t.Fatalf("3.1 x-webhooks promotion failed: err=%v webhooks=%+v", err, doc31.Webhooks)
	}

	oas32 := map[string]any{
		"openapi": "3.2.1",
		kSelf:     "https://example.com/openapi.json",
		"info":    map[string]any{"title": "ClampTest", "version": "1.0"},
		"tags":    []any{map[string]any{"name": "t", "summary": "S", "parent": "p", "kind": "nav"}},
		"servers": []any{map[string]any{"name": "prod", "url": "https://api.example.com"}},
		"components": map[string]any{
			"mediaTypes": map[string]any{
				"EventStream": map[string]any{"itemSchema": map[string]any{"type": "string"}},
			},
			"securitySchemes": map[string]any{
				"OAuth": map[string]any{"type": "oauth2", "deprecated": true, "oauth2MetadataUrl": "https://example.com/.well-known"},
			},
			"schemas": map[string]any{
				"U": map[string]any{
					"oneOf":         []any{map[string]any{"type": "string"}},
					"discriminator": map[string]any{"propertyName": "k", "defaultMapping": "fallback"},
				},
			},
		},
		"paths": map[string]any{
			"/events": map[string]any{
				"query": map[string]any{"operationId": "q", "responses": map[string]any{"200": map[string]any{}}},
				"post": map[string]any{
					"operationId": "streamEvents",
					"requestBody": map[string]any{
						"content": map[string]any{
							"application/x-ndjson": map[string]any{kRef: "#/components/mediaTypes/EventStream"},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"summary": "stream",
							"content": map[string]any{
								"text/event-stream": map[string]any{kRef: "#/components/mediaTypes/EventStream"},
							},
						},
					},
				},
			},
		},
	}

	clampedRaw, err := openapi.UpgradeBytes(mustJSON(t, oas32), openapi.UpgradeOptions{Target: "3.1"})
	if err != nil {
		t.Fatalf("UpgradeBytes Target 3.1: %v", err)
	}
	clampedStr := string(clampedRaw)
	for _, forbidden := range []string{"\"mediaTypes\"", "\"itemSchema\"", "\"defaultMapping\"", "\"oauth2MetadataUrl\"", "\"query\"", "\"$self\""} {
		if strings.Contains(clampedStr, forbidden) {
			t.Fatalf("expected 3.1 clamp to strip %s, got:\n%s", forbidden, clampedStr)
		}
	}

	// Exercise ClampTarget directly + invalid target errors
	parsed32, err := openapi.ParseAndUpgrade(mustJSON(t, oas32), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade 3.2: %v", err)
	}
	if err := openapi.ClampTarget(parsed32, "3.1"); err != nil {
		t.Fatalf("ClampTarget 3.1: %v", err)
	}
	if parsed32.OpenAPI != openapi.Version31 {
		t.Fatalf("got %q, want %q", parsed32.OpenAPI, openapi.Version31)
	}
	if err := openapi.ClampTarget(parsed32, "2.0"); err == nil {
		t.Fatal("expected error for unsupported target 2.0")
	}
}

func TestDiffComprehensiveCoverage(t *testing.T) {
	// Exercise EffectiveOperationID with empty operationId
	if got := openapi.EffectiveOperationID("GET", "/users/{id}/posts/{post_id}", ""); got != "get_users_by_id_posts_by_post_id" {
		t.Fatalf("EffectiveOperationID = %q", got)
	}

	oldSpec := map[string]any{
		"openapi": "3.2.1",
		"info":    map[string]any{"title": "DiffCov", "version": "1.0"},
		"security": []any{
			map[string]any{"Bearer": []string{}},
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"Bearer": map[string]any{"type": "http", "scheme": "bearer"},
				"OldKey": map[string]any{"type": "apiKey", "in": "header", "name": "X-Old"},
				"MutKey": map[string]any{"type": "apiKey", "in": "header", "name": "X-A"},
			},
			"mediaTypes": map[string]any{
				"QSForm": map[string]any{"schema": map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}}},
			},
			"schemas": map[string]any{
				"RemovedSchema": map[string]any{"type": "string"},
				"PrimSchema":    map[string]any{"type": "string", "format": "date"},
				"EnumSchema":    map[string]any{"type": "integer", "enum": []any{1, 2, 3.5}},
				"UnionSchema":   map[string]any{"anyOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "integer"}, map[string]any{"type": "null"}}},
				"AllOfCycleA":   map[string]any{"allOf": []any{map[string]any{kRef: "#/components/schemas/AllOfCycleB"}, map[string]any{"type": "object", "required": []string{"a", "drop"}, "properties": map[string]any{"a": map[string]any{"type": "string"}, "drop": map[string]any{"type": "integer"}, "opt": map[string]any{"type": "string"}, "boolTrue": true, "boolFalse": false, "mp": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "number"}}}}}},
				"AllOfCycleB":   map[string]any{"allOf": []any{map[string]any{kRef: "#/components/schemas/AllOfCycleA"}}},
			},
		},
		"webhooks": map[string]any{
			"oldHook": map[string]any{"post": map[string]any{"responses": map[string]any{"200": map[string]any{}}}},
		},
		"paths": map[string]any{
			"/ops": map[string]any{
				"parameters": []any{
					map[string]any{"name": "tags", "in": "query", "style": "form", "explode": true, "schema": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
					map[string]any{"name": "qs", "in": "querystring", "content": map[string]any{"application/x-www-form-urlencoded": map[string]any{kRef: "#/components/mediaTypes/QSForm"}}},
					map[string]any{"name": "req2opt", "in": "header", "required": true, "schema": map[string]any{"type": "string"}},
					map[string]any{"name": "gone", "in": "query", "schema": map[string]any{"type": "string"}},
				},
				"post": map[string]any{
					"security": []any{},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{"schema": map[string]any{"type": "object", "required": []string{"x"}, "properties": map[string]any{"x": map[string]any{"type": "string"}}}},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"headers": map[string]any{
								"X-Drop": map[string]any{"schema": map[string]any{"type": "string"}},
								"X-Mut":  map[string]any{"schema": map[string]any{"type": "integer"}},
							},
							"content": map[string]any{
								"application/json": map[string]any{"schema": map[string]any{"type": "string"}},
							},
						},
						"400": map[string]any{
							"content": map[string]any{
								"application/vnd.err+json": map[string]any{"schema": map[string]any{"type": "string"}},
							},
						},
						"500": map[string]any{
							"content": map[string]any{
								"application/json": map[string]any{"schema": map[string]any{"type": "string"}},
							},
						},
					},
				},
			},
			"/sec": map[string]any{
				"get": map[string]any{
					"operationId": "secCheck",
					"security":    []any{map[string]any{"Bearer": []string{}}},
					"requestBody": map[string]any{"content": map[string]any{"text/plain": map[string]any{}}},
					"responses":   map[string]any{"200": map[string]any{"content": map[string]any{"text/plain": map[string]any{}}}},
				},
			},
			"/pub": map[string]any{
				"get": map[string]any{
					"operationId": "pubCheck",
					"security":    []any{map[string]any{"Bearer": []string{}}, map[string]any{"OldKey": []string{}}},
					"responses":   map[string]any{"200": map[string]any{"content": map[string]any{"application/octet-stream": map[string]any{}}}},
				},
			},
		},
	}

	newSpec := map[string]any{
		"openapi": "3.2.1",
		"info":    map[string]any{"title": "DiffCov", "version": "2.0"},
		"security": []any{
			map[string]any{"Bearer": []string{}},
		},
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"Bearer": map[string]any{"type": "http", "scheme": "bearer"},
				"NewKey": map[string]any{"type": "apiKey", "in": "query", "name": "k"},
				"MutKey": map[string]any{"type": "apiKey", "in": "header", "name": "X-B"},
			},
			"schemas": map[string]any{
				"AddedSchema": map[string]any{"type": "boolean"},
				"PrimSchema":  map[string]any{"type": "string", "format": "date-time"},
				"EnumSchema":  map[string]any{"type": "integer", "enum": []any{1, 4}},
				"UnionSchema": map[string]any{"oneOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "boolean"}}},
				"AllOfCycleA": map[string]any{"allOf": []any{map[string]any{kRef: "#/components/schemas/AllOfCycleB"}, map[string]any{"type": "object", "required": []string{"opt", "addedReq"}, "properties": map[string]any{"a": map[string]any{"anyOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "null"}}}, "opt": map[string]any{"type": "integer"}, "addedReq": map[string]any{"type": "string"}, "addedOpt": map[string]any{"type": "string"}, "boolTrue": true, "boolFalse": false, "mp": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "number"}}}}}},
				"AllOfCycleB": map[string]any{"allOf": []any{map[string]any{kRef: "#/components/schemas/AllOfCycleA"}}},
			},
		},
		"webhooks": map[string]any{
			"newHook": map[string]any{"post": map[string]any{"responses": map[string]any{"200": map[string]any{}}}},
		},
		"paths": map[string]any{
			"/ops": map[string]any{
				"parameters": []any{
					map[string]any{"name": "tags", "in": "query", "style": "pipeDelimited", "explode": false, "schema": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
					map[string]any{"name": "qs", "in": "querystring", "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"type": "string"}}}},
					map[string]any{"name": "req2opt", "in": "header", "required": false, "schema": map[string]any{"type": "integer"}},
					map[string]any{"name": "added_req", "in": "query", "required": true, "schema": map[string]any{"type": "string"}},
					map[string]any{"name": "added_opt", "in": "query", "schema": map[string]any{"type": "string"}},
				},
				"post": map[string]any{
					"security": []any{map[string]any{"Bearer": []string{}}},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/x-www-form-urlencoded": map[string]any{"schema": map[string]any{"type": "string"}},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"headers": map[string]any{
								"X-Add": map[string]any{"schema": map[string]any{"type": "string"}},
								"X-Mut": map[string]any{"schema": map[string]any{"type": "string"}},
							},
							"content": map[string]any{
								"text/plain": map[string]any{},
							},
						},
						"400": map[string]any{
							"content": map[string]any{
								"application/vnd.err+json": map[string]any{"schema": map[string]any{"type": "integer"}},
							},
						},
					},
				},
			},
			"/sec": map[string]any{
				"get": map[string]any{
					"operationId": "secCheck",
					"security":    []any{},
					"responses":   map[string]any{"200": map[string]any{"content": map[string]any{"application/json-seq": map[string]any{"itemSchema": map[string]any{"type": "string"}}}}},
				},
			},
			"/pub": map[string]any{
				"get": map[string]any{
					"operationId": "pubCheck",
					"security":    []any{map[string]any{"Bearer": []string{}}, map[string]any{"NewKey": []string{}}},
					"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"type": "string"}}}},
					"responses":   map[string]any{"200": map[string]any{"content": map[string]any{"application/octet-stream": map[string]any{"schema": map[string]any{"type": "string"}}}}},
				},
			},
		},
	}

	oldDoc, err := openapi.ParseAndUpgrade(mustJSON(t, oldSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("parse old: %v", err)
	}
	newDoc, err := openapi.ParseAndUpgrade(mustJSON(t, newSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("parse new: %v", err)
	}

	rep := openapi.Diff(oldDoc, newDoc)
	scopes := make(map[string]int)
	for _, c := range rep.Changes {
		scopes[c.Scope]++
	}
	for _, want := range []string{"security", "securityScheme", "parameter", "requestBody", "response", "responseHeader", "errorResponse", "webhook", "schema", "property", "union", "enum"} {
		if scopes[want] == 0 {
			t.Errorf("expected diff changes for scope %q, got scopes=%v\n%s", want, scopes, rep.String())
		}
	}
}
