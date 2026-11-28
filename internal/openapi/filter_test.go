package openapi_test

import (
	"encoding/json"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestFilter(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Test", Version: "1.0"},
		Paths: map[string]*openapi.PathItem{
			"/keepOp": {
				Post: &openapi.Operation{
					OperationID: "keepOp",
					RequestBody: &openapi.RequestBody{
						Content: map[string]*openapi.MediaType{
							"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/Used"}},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": {Description: "OK", XUnwrapped: &openapi.Schema{Type: "array", Items: &openapi.Schema{Ref: "#/components/schemas/Item"}}},
					},
				},
			},
			"/dropOp": {
				Post: &openapi.Operation{
					OperationID: "dropOp",
					Responses:   map[string]*openapi.Response{"200": {Description: "OK", XUnwrapped: &openapi.Schema{Ref: "#/components/schemas/Unused"}}},
				},
			},
		},
		Webhooks: map[string]*openapi.PathItem{
			"evt": {
				Post: &openapi.Operation{
					OperationID: "onEvent",
					RequestBody: &openapi.RequestBody{
						Content: map[string]*openapi.MediaType{
							"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/HookPayload"}},
						},
					},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Used":        {Type: "object", Properties: map[string]*openapi.Schema{"nested": {OneOf: []*openapi.Schema{{Ref: "#/components/schemas/Item"}}}}},
				"Item":        {Type: "object"},
				"HookPayload": {Type: "object"},
				"Unused":      {Type: "object"},
			},
			SecuritySchemes: map[string]*openapi.SecurityScheme{
				"bearerAuth": {Type: "http", Scheme: "bearer"},
			},
		},
	}

	filtered, err := openapi.Filter(doc, []string{"KEEPOP"}, false)
	if err != nil {
		t.Fatalf("Filter: %v", err)
	}
	if len(filtered.Paths) != 1 || filtered.Paths["/keepOp"] == nil {
		t.Fatalf("unexpected paths: %+v", filtered.Paths)
	}
	if len(filtered.Webhooks) != 0 {
		t.Fatal("expected webhooks to be dropped when includeWebhooks=false")
	}
	if _, ok := filtered.Components.Schemas["Unused"]; ok {
		t.Fatal("expected Unused schema to be pruned")
	}
	if _, ok := filtered.Components.Schemas["HookPayload"]; ok {
		t.Fatal("expected HookPayload schema to be pruned when webhooks excluded")
	}
	if filtered.Components.Schemas["Used"] == nil || filtered.Components.Schemas["Item"] == nil {
		t.Fatal("expected Used and Item schemas to be retained")
	}
	if filtered.Components.SecuritySchemes["bearerAuth"] == nil {
		t.Fatal("expected SecuritySchemes to be preserved")
	}

	withHooks, err := openapi.Filter(doc, []string{"KEEPOP"}, true)
	if err != nil {
		t.Fatalf("Filter with webhooks: %v", err)
	}
	if withHooks.Webhooks["evt"] == nil || withHooks.Components.Schemas["HookPayload"] == nil {
		t.Fatal("expected webhook and HookPayload schema to be retained")
	}

	if _, err := openapi.Filter(doc, []string{"nope"}, false); err == nil {
		t.Fatal("expected error for unknown method")
	}
}

func TestSchemaTypeRoundTrip(t *testing.T) {
	cases := []openapi.Schema{
		{Type: "string"},
		{Type: "integer", Nullable: true},
		{Nullable: true},
	}
	for _, want := range cases {
		raw, err := json.Marshal(want)
		if err != nil {
			t.Fatalf("Marshal %+v: %v", want, err)
		}
		var got openapi.Schema
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("Unmarshal %s: %v", raw, err)
		}
		if got.Type != want.Type || got.Nullable != want.Nullable {
			t.Fatalf("round-trip mismatch for %s: got (%q, %v), want (%q, %v)", raw, got.Type, got.Nullable, want.Type, want.Nullable)
		}
	}
}
