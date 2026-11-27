package openapi_test

import (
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
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Used":   {Type: "object", Properties: map[string]*openapi.Schema{"nested": {OneOf: []*openapi.Schema{{Ref: "#/components/schemas/Item"}}}}},
				"Item":   {Type: "object"},
				"Unused": {Type: "object"},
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
	if _, ok := filtered.Components.Schemas["Unused"]; ok {
		t.Fatal("expected Unused schema to be pruned")
	}
	if filtered.Components.Schemas["Used"] == nil || filtered.Components.Schemas["Item"] == nil {
		t.Fatal("expected Used and Item schemas to be retained")
	}

	if _, err := openapi.Filter(doc, []string{"nope"}, false); err == nil {
		t.Fatal("expected error for unknown method")
	}
}
