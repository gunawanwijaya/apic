package openapi_test

import (
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestUpgradeAndClampBranches(t *testing.T) {
	t.Parallel()

	if err := openapi.ClampTarget(nil, "3.2"); err != nil {
		t.Fatalf("ClampTarget(nil): %v", err)
	}

	raw32 := `{
		"openapi": "3.2.1",
		"info": { "title": "Clamp", "version": "1.0.0" },
		"paths": {
			"/events": {
				"get": {
					"operationId": "streamEvents",
					"parameters": [
						{ "name": "properties", "in": "query", "schema": { "type": "string" } }
					],
					"responses": {
						"200": {
							"description": "stream",
							"content": {
								"text/event-stream": {
									"itemSchema": {
										"type": "object",
										"x-apic-property-order": ["b", "a"],
										"properties": {
											"a": { "type": "string" },
											"b": true
										}
									}
								}
							}
						}
					}
				}
			}
		},
		"x-non-schema": {
			"properties": { "notASchema": "plain-string" },
			"emptyArr": []
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(raw32), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	if err := openapi.ClampTarget(doc, "3.2.0"); err != nil || doc.OpenAPI != openapi.Version32 {
		t.Fatalf("ClampTarget 3.2.0: doc.OpenAPI=%q err=%v", doc.OpenAPI, err)
	}
	if err := openapi.ClampTarget(doc, "3.1"); err != nil || doc.OpenAPI != "3.1.1" {
		t.Fatalf("ClampTarget 3.1: doc.OpenAPI=%q err=%v", doc.OpenAPI, err)
	}
	if err := openapi.ClampTarget(doc, "2.0"); err == nil || !strings.Contains(err.Error(), "unsupported target") {
		t.Fatalf("expected unsupported target error, got %v", err)
	}

	if _, err := openapi.ParseStrict32([]byte("foo: \"unterminated\n"), openapi.UpgradeOptions{}); err == nil {
		t.Fatal("expected ParseStrict32 YAML error")
	}
	if _, err := openapi.ParseStrict32([]byte(`[1, 2, 3]`), openapi.UpgradeOptions{}); err == nil {
		t.Fatal("expected ParseStrict32 header unmarshal error")
	}

	badUpgradeCases := []struct {
		name    string
		raw     string
		opts    openapi.UpgradeOptions
		wantErr string
	}{
		{"bad-target", `{"openapi":"3.2.1","info":{"title":"T","version":"1"}}`, openapi.UpgradeOptions{Target: "9.9"}, "unsupported target"},
		{"bad-yaml", "a: \"unterminated\n", openapi.UpgradeOptions{}, "decode spec"},
		{"array-root", `[1, 2]`, openapi.UpgradeOptions{}, "spec root must be a JSON/YAML object"},
		{"missing-version", `{"info":{"title":"T","version":"1"}}`, openapi.UpgradeOptions{}, "missing 'openapi' or 'swagger'"},
		{"bad-swagger-ver", `{"swagger":"1.2","info":{"title":"T","version":"1"}}`, openapi.UpgradeOptions{}, "unsupported swagger version"},
		{"bad-openapi-ver", `{"openapi":"4.0.0","info":{"title":"T","version":"1"}}`, openapi.UpgradeOptions{}, "unsupported openapi version"},
	}
	for _, tc := range badUpgradeCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := openapi.UpgradeBytes([]byte(tc.raw), tc.opts); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}
}
