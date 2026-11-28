package openapi_test

import (
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestDiffDetectsBreakingAndNonBreakingChanges(t *testing.T) {
	oldDoc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Demo", Version: "1.0.0"},
		Paths: map[string]*openapi.PathItem{
			"/items/{id}": {
				Get: &openapi.Operation{
					OperationID: "getItem",
					Parameters: []openapi.Parameter{
						{Name: "id", In: "path", Required: true, Schema: &openapi.Schema{Type: "string"}},
						{Name: "verbose", In: "query", Required: false, Schema: &openapi.Schema{Type: "boolean"}},
					},
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "OK",
							Content: map[string]*openapi.MediaType{
								"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/Item"}},
							},
						},
					},
				},
			},
			"/legacy": {
				Post: &openapi.Operation{
					OperationID: "legacyCall",
					Responses:   map[string]*openapi.Response{"204": {Description: "No Content"}},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Status": {Type: "string", Enum: []any{"open", "closed"}},
				"Event": {
					OneOf: []*openapi.Schema{
						{Ref: "#/components/schemas/Item"},
					},
				},
				"Item": {
					Type:     "object",
					Required: []string{"id"},
					Properties: map[string]*openapi.Schema{
						"id":   {Type: "string"},
						"note": {Type: "string"},
					},
				},
			},
		},
	}

	newDoc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Demo", Version: "2.0.0"},
		Paths: map[string]*openapi.PathItem{
			"/items/{id}": {
				Get: &openapi.Operation{
					OperationID: "getItem",
					Parameters: []openapi.Parameter{
						{Name: "id", In: "path", Required: true, Schema: &openapi.Schema{Type: "integer", Format: "int64"}},
						{Name: "verbose", In: "query", Required: false, Schema: &openapi.Schema{Type: "boolean"}},
						{Name: "fields", In: "query", Required: false, Schema: &openapi.Schema{Type: "string"}},
					},
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "OK",
							Content: map[string]*openapi.MediaType{
								"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/Item"}},
							},
						},
					},
				},
			},
			"/search": {
				Get: &openapi.Operation{
					OperationID: "searchItems",
					Responses:   map[string]*openapi.Response{"200": {Description: "OK"}},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Status": {Type: "string", Enum: []any{"open", "archived"}},
				"Event": {
					OneOf: []*openapi.Schema{
						{Ref: "#/components/schemas/Item"},
						{Type: "string"},
					},
				},
				"Item": {
					Type:     "object",
					Required: []string{"id"},
					Properties: map[string]*openapi.Schema{
						"id":    {Type: "string"},
						"note":  {Type: "string"},
						"label": {Type: "string"},
					},
				},
			},
		},
	}

	rep := openapi.Diff(oldDoc, newDoc)
	if !rep.HasBreaking() {
		t.Fatalf("expected breaking changes, got none")
	}
	// Breaking: removed POST /legacy, changed id type (string -> integer(int64)), removed enum "closed"
	if got := rep.BreakingCount(); got != 3 {
		t.Fatalf("expected 3 breaking changes, got %d:\n%s", got, rep.String())
	}

	rendered := rep.String()
	for _, want := range []string{
		"OpenAPI diff (1.0.0 -> 2.0.0)",
		"POST /legacy",
		`enum value "closed" removed`,
		`enum value "archived" added`,
		"variant string added",
		"GET /search",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected %q in diff output:\n%s", want, rendered)
		}
	}

	same := openapi.Diff(oldDoc, oldDoc)
	if len(same.Changes) != 0 || !strings.Contains(same.String(), "No API changes detected.") {
		t.Fatalf("expected zero diff on identical docs, got:\n%s", same.String())
	}
}
