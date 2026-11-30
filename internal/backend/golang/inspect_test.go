package golang_test

import (
	"bytes"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestInspectClientAndServerParamMatrix(t *testing.T) {
	t.Parallel()
	spec := `{
		"openapi": "3.2.1",
		"info": { "title": "Matrix API", "version": "1.0.0" },
		"paths": {
			"/items/{kind}/{id}": {
				"post": {
					"operationId": "searchItems",
					"parameters": [
						{ "name": "kind", "in": "path", "required": true, "schema": { "$ref": "#/components/schemas/Kind" } },
						{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "format": "int64" } },
						{ "name": "req_str", "in": "query", "required": true, "schema": { "type": "string" } },
						{ "name": "opt_str", "in": "query", "schema": { "type": "string" } },
						{ "name": "req_enum", "in": "query", "required": true, "schema": { "$ref": "#/components/schemas/Kind" } },
						{ "name": "opt_enum", "in": "query", "schema": { "$ref": "#/components/schemas/Kind" } },
						{ "name": "req_tags", "in": "query", "required": true, "schema": { "type": "array", "items": { "type": "string" } } },
						{ "name": "opt_tags", "in": "query", "schema": { "type": "array", "items": { "type": "string" } } },
						{ "name": "csv_tags", "in": "query", "explode": false, "schema": { "type": "array", "items": { "type": "string" } } },
						{ "name": "req_score", "in": "query", "required": true, "schema": { "type": "number", "format": "double" } },
						{ "name": "opt_score", "in": "query", "schema": { "type": "number", "format": "double" } },
						{ "name": "opt_since", "in": "query", "schema": { "type": "string", "format": "date-time" } },
						{ "name": "opt_day", "in": "query", "schema": { "type": "string", "format": "date" } },
						{ "name": "X-Req-Hdr", "in": "header", "required": true, "schema": { "type": "string" } },
						{ "name": "X-Opt-Hdr", "in": "header", "schema": { "type": "string" } }
					],
					"requestBody": {
						"required": true,
						"content": {
							"application/x-www-form-urlencoded": {
								"schema": {
									"type": "object",
									"properties": {
										"note": { "type": "string" },
										"count": { "type": "integer", "format": "int64" },
										"meta": {
											"type": "object",
											"properties": { "k": { "type": "string" } }
										}
									}
								}
							}
						}
					},
					"responses": {
						"200": {
							"description": "OK",
							"headers": {
								"X-Trace-Id": { "schema": { "type": "string" } },
								"X-Cost": { "schema": { "type": "number", "format": "double" } },
								"X-Req-Resp": { "required": true, "schema": { "type": "string" } }
							},
							"content": {
								"application/json": { "schema": { "type": "string" } }
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"Kind": {
					"type": "string",
					"enum": ["alpha", "beta"]
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(spec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "matrix"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, helper := range []string{"_qJoinStrs", "_fmtFloat64", "_fmtTime", "_fmtDate", "_hOptStr", "_respHdrOpt", "_respHdrOptStr"} {
		if !bytes.Contains(code, []byte(helper)) {
			t.Fatalf("expected generated code to contain %s", helper)
		}
	}
}
