package openapi_test

import (
	"encoding/json"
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
								"application/json; charset=utf-8": {Schema: &openapi.Schema{Ref: "#/components/schemas/Item"}},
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
				"Base": {
					Type:       "object",
					Required:   []string{"id"},
					Properties: map[string]*openapi.Schema{"id": {Type: "string"}},
				},
				"Item": {
					AllOf: []*openapi.Schema{
						{Ref: "#/components/schemas/Base"},
						{
							Type: "object",
							Properties: map[string]*openapi.Schema{
								"note": {Type: "string"},
							},
						},
					},
				},
			},
		},
	}

	newDoc := &openapi.Document{
		OpenAPI:  "3.1.0",
		Info:     openapi.Info{Title: "Demo", Version: "2.0.0"},
		Security: []map[string][]string{{"bearerAuth": {}}},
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
				"Base": {
					Type:       "object",
					Required:   []string{"id"},
					Properties: map[string]*openapi.Schema{"id": {Type: "string"}},
				},
				"Item": {
					AllOf: []*openapi.Schema{
						{Ref: "#/components/schemas/Base"},
						{
							Type: "object",
							Properties: map[string]*openapi.Schema{
								"label": {Type: "string"},
							},
						},
					},
				},
			},
			SecuritySchemes: map[string]*openapi.SecurityScheme{
				"bearerAuth": {Type: "http", Scheme: "bearer"},
			},
		},
	}

	rep := openapi.Diff(oldDoc, newDoc)
	if !rep.HasBreaking() {
		t.Fatalf("expected breaking changes, got none")
	}
	// Breaking:
	// 1. POST /legacy removed
	// 2. GET /items/{id} id param string -> integer(int64)
	// 3. GET /items/{id} authentication required (bearerAuth)
	// 4. Status enum "closed" removed
	// 5. Item.note property removed (inside allOf)
	if got := rep.BreakingCount(); got != 5 {
		t.Fatalf("expected 5 breaking changes, got %d:\n%s", got, rep.String())
	}

	rendered := rep.String()
	for _, want := range []string{
		"OpenAPI diff (1.0.0 -> 2.0.0)",
		"POST /legacy",
		"authentication required (bearerAuth)",
		`enum value "closed" removed`,
		"Item.note: property removed",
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

func TestBooleanSchemaRoundTrip(t *testing.T) {
	raw := `{"type":"object","additionalProperties":false,"properties":{"meta":{"additionalProperties":true}}}`
	var s openapi.Schema
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatalf("Unmarshal boolean schemas: %v", err)
	}
	if !s.AdditionalProperties.IsFalse() || !s.Properties["meta"].AdditionalProperties.IsTrue() {
		t.Fatalf("unexpected boolean schema flags: %+v", s)
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal boolean schemas: %v", err)
	}
	var roundTrip openapi.Schema
	if err := json.Unmarshal(encoded, &roundTrip); err != nil {
		t.Fatalf("RoundTrip unmarshal: %v", err)
	}
	if !roundTrip.AdditionalProperties.IsFalse() || !roundTrip.Properties["meta"].AdditionalProperties.IsTrue() {
		t.Fatalf("round-trip lost boolean schema flags: %s", encoded)
	}
}
