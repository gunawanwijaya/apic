package openapi

import (
	"strings"
	"testing"
)

func TestResolveBranchesOverridesAndNilGuards(t *testing.T) {
	t.Parallel()

	if err := Resolve(nil); err != nil {
		t.Fatalf("Resolve(nil) = %v, want nil", err)
	}
	if got, err := resolvePathItem(&Document{}, nil, nil); err != nil || got != nil {
		t.Fatalf("resolvePathItem(nil) = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := resolveRequestBody(&Document{}, nil, nil); err != nil || got != nil {
		t.Fatalf("resolveRequestBody(nil) = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := resolveResponseObj(&Document{}, nil, nil); err != nil || got != nil {
		t.Fatalf("resolveResponseObj(nil) = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := resolveHeader(&Document{}, nil, nil); err != nil || got != nil {
		t.Fatalf("resolveHeader(nil) = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := resolveMediaTypeObj(&Document{}, nil, nil); err != nil || got != nil {
		t.Fatalf("resolveMediaTypeObj(nil) = (%v, %v), want (nil, nil)", got, err)
	}

	doc := &Document{
		OpenAPI: "3.2.0",
		Info:    Info{Title: "ResolveBranches", Version: "1.0.0"},
		Components: &Components{
			Schemas: map[string]*Schema{
				"Item": {Type: "object"},
			},
			PathItems: map[string]*PathItem{
				"v1/items~raw": {
					Summary:     "base summary",
					Description: "base desc",
					Parameters: []Parameter{
						{Description: "base-param"},
					},
					Get: &Operation{
						Responses: map[string]*Response{
							"200": {Description: "ok"},
							"204": nil,
						},
					},
				},
			},
			Parameters: map[string]*Parameter{
				"LimitParam": {
					Description: "base limit",
					Content: map[string]*MediaType{
						"application/json": {Ref: "#/components/mediaTypes/AliasProblem"},
						"empty":            nil,
					},
				},
			},
			RequestBodies: map[string]*RequestBody{
				"CreateBody": {
					Description: "base body",
					Required:    false,
					Content: map[string]*MediaType{
						"application/json": {Schema: &Schema{Ref: "#/components/schemas/Item"}},
					},
				},
			},
			Headers: map[string]*Header{
				"RateLimitHeader": {
					Description: "base rate limit",
					Content: map[string]*MediaType{
						"text/plain": {Schema: &Schema{Type: "string"}},
					},
				},
			},
			MediaTypes: map[string]*MediaType{
				"JsonProblem":  {Schema: &Schema{Type: "object"}},
				"AliasProblem": {Ref: "#/components/mediaTypes/JsonProblem"},
			},
			Responses: map[string]*Response{
				"BadRequest": {
					Summary:     "base resp summary",
					Description: "base bad request",
					Headers: map[string]*Header{
						"X-Rate": {Ref: "#/components/headers/RateLimitHeader", Description: "override rate desc"},
						"X-Nil":  nil,
					},
					Content: map[string]*MediaType{
						"application/problem+json": {Ref: "#/components/mediaTypes/AliasProblem"},
					},
				},
			},
		},
		Paths: map[string]*PathItem{
			"/nil": nil,
			"/items": {
				Ref:         "#/components/pathItems/v1~1items~0raw",
				Summary:     "override summary",
				Description: "override desc",
				Parameters: []Parameter{
					{Ref: "#/components/parameters/LimitParam", Description: "custom limit"},
				},
				Put: &Operation{Responses: map[string]*Response{"200": {Description: "put"}}},
				Post: &Operation{
					RequestBody: &RequestBody{
						Ref:         "#/components/requestBodies/CreateBody",
						Description: "custom body",
						Required:    true,
					},
					Responses: map[string]*Response{
						"400": {
							Ref:         "#/components/responses/BadRequest",
							Summary:     "custom resp summary",
							Description: "custom bad request",
						},
					},
				},
				Delete: &Operation{Responses: map[string]*Response{"200": {Description: "del"}}},
				Patch:  &Operation{Responses: map[string]*Response{"200": {Description: "patch"}}},
				Query:  &Operation{Responses: map[string]*Response{"200": {Description: "query"}}},
				AdditionalOperations: map[string]*Operation{
					"PURGE": {Responses: map[string]*Response{"200": {Description: "purge"}}},
					"NOOP":  nil,
				},
			},
		},
		Webhooks: map[string]*PathItem{
			"nilHook": nil,
			"itemEvent": {
				Post: &Operation{
					Parameters: []Parameter{{Ref: "#/components/parameters/LimitParam"}},
					Responses:  map[string]*Response{"200": {Description: "accepted"}},
				},
			},
		},
	}

	if err := Resolve(doc); err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	got := doc.Paths["/items"]
	if got.Ref != "" || got.Summary != "override summary" || got.Description != "override desc" {
		t.Fatalf("unexpected resolved pathItem: %+v", got)
	}
	if got.Get == nil || got.Put == nil || got.Post == nil || got.Delete == nil || got.Patch == nil || got.Query == nil {
		t.Fatalf("expected all standard HTTP operations to be preserved")
	}
	if got.AdditionalOperations["PURGE"] == nil {
		t.Fatalf("expected PURGE additional operation to be resolved")
	}
	rb := got.Post.RequestBody
	if rb.Ref != "" || !rb.Required || rb.Description != "custom body" {
		t.Fatalf("unexpected resolved requestBody: %+v", rb)
	}
	r400 := got.Post.Responses["400"]
	if r400.Ref != "" || r400.Summary != "custom resp summary" || r400.Description != "custom bad request" {
		t.Fatalf("unexpected resolved response: %+v", r400)
	}
	if r400.Headers["X-Rate"] == nil || r400.Headers["X-Rate"].Description != "override rate desc" {
		t.Fatalf("unexpected resolved header: %+v", r400.Headers["X-Rate"])
	}
	if r400.Content["application/problem+json"] == nil || r400.Content["application/problem+json"].Ref != "" {
		t.Fatalf("unexpected resolved mediaType: %+v", r400.Content["application/problem+json"])
	}
}

func TestResolveErrorsAndCycles(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		doc     *Document
		wantErr string
	}{
		{
			name: "unsupported pathItem ref",
			doc: &Document{
				Paths: map[string]*PathItem{"/bad": {Ref: "./ext.yaml#/paths/x"}},
			},
			wantErr: "unsupported pathItem",
		},
		{
			name: "unresolved pathItem ref",
			doc: &Document{
				Paths: map[string]*PathItem{"/missing": {Ref: "#/components/pathItems/Nope"}},
			},
			wantErr: "unresolved pathItem",
		},
		{
			name: "circular pathItem ref",
			doc: &Document{
				Components: &Components{
					PathItems: map[string]*PathItem{
						"A": {Ref: "#/components/pathItems/B"},
						"B": {Ref: "#/components/pathItems/A"},
					},
				},
				Paths: map[string]*PathItem{"/loop": {Ref: "#/components/pathItems/A"}},
			},
			wantErr: "circular pathItem",
		},
		{
			name: "webhook error propagation",
			doc: &Document{
				Webhooks: map[string]*PathItem{"badHook": {Ref: "#/components/pathItems/Missing"}},
			},
			wantErr: "webhook badHook",
		},
		{
			name: "unsupported parameter ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/p": {Parameters: []Parameter{{Ref: "#/definitions/P"}}},
				},
			},
			wantErr: "unsupported parameter",
		},
		{
			name: "unresolved parameter ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/p": {Parameters: []Parameter{{Ref: "#/components/parameters/Missing"}}},
				},
			},
			wantErr: "unresolved parameter",
		},
		{
			name: "circular parameter ref",
			doc: &Document{
				Components: &Components{
					Parameters: map[string]*Parameter{
						"P1": {Ref: "#/components/parameters/P2"},
						"P2": {Ref: "#/components/parameters/P1"},
					},
				},
				Paths: map[string]*PathItem{
					"/p": {Get: &Operation{Parameters: []Parameter{{Ref: "#/components/parameters/P1"}}}},
				},
			},
			wantErr: "circular parameter",
		},
		{
			name: "unsupported requestBody ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/rb": {Post: &Operation{RequestBody: &RequestBody{Ref: "./other.json"}}},
				},
			},
			wantErr: "unsupported requestBody",
		},
		{
			name: "unresolved requestBody ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/rb": {Post: &Operation{RequestBody: &RequestBody{Ref: "#/components/requestBodies/Missing"}}},
				},
			},
			wantErr: "unresolved requestBody",
		},
		{
			name: "circular requestBody ref",
			doc: &Document{
				Components: &Components{
					RequestBodies: map[string]*RequestBody{
						"B1": {Ref: "#/components/requestBodies/B2"},
						"B2": {Ref: "#/components/requestBodies/B1"},
					},
				},
				Paths: map[string]*PathItem{
					"/rb": {Post: &Operation{RequestBody: &RequestBody{Ref: "#/components/requestBodies/B1"}}},
				},
			},
			wantErr: "circular requestBody",
		},
		{
			name: "unsupported response ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/r": {Get: &Operation{Responses: map[string]*Response{"200": {Ref: "./resp.json"}}}},
				},
			},
			wantErr: "unsupported response",
		},
		{
			name: "unresolved response ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/r": {Get: &Operation{Responses: map[string]*Response{"200": {Ref: "#/components/responses/Missing"}}}},
				},
			},
			wantErr: "unresolved response",
		},
		{
			name: "circular response ref",
			doc: &Document{
				Components: &Components{
					Responses: map[string]*Response{
						"R1": {Ref: "#/components/responses/R2"},
						"R2": {Ref: "#/components/responses/R1"},
					},
				},
				Paths: map[string]*PathItem{
					"/r": {Get: &Operation{Responses: map[string]*Response{"500": {Ref: "#/components/responses/R1"}}}},
				},
			},
			wantErr: "circular response",
		},
		{
			name: "unsupported header ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/h": {Get: &Operation{Responses: map[string]*Response{
						"200": {Headers: map[string]*Header{"X-H": {Ref: "./hdr.json"}}},
					}}},
				},
			},
			wantErr: "unsupported header",
		},
		{
			name: "unresolved header ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/h": {Get: &Operation{Responses: map[string]*Response{
						"200": {Headers: map[string]*Header{"X-H": {Ref: "#/components/headers/Missing"}}},
					}}},
				},
			},
			wantErr: "unresolved header",
		},
		{
			name: "circular header ref",
			doc: &Document{
				Components: &Components{
					Headers: map[string]*Header{
						"H1": {Ref: "#/components/headers/H2"},
						"H2": {Ref: "#/components/headers/H1"},
					},
				},
				Paths: map[string]*PathItem{
					"/h": {Get: &Operation{Responses: map[string]*Response{
						"200": {Headers: map[string]*Header{"X-H": {Ref: "#/components/headers/H1"}}},
					}}},
				},
			},
			wantErr: "circular header",
		},
		{
			name: "unsupported mediaType ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/m": {Get: &Operation{Responses: map[string]*Response{
						"200": {Content: map[string]*MediaType{"application/json": {Ref: "./mt.json"}}},
					}}},
				},
			},
			wantErr: "unsupported mediaType",
		},
		{
			name: "unresolved mediaType ref",
			doc: &Document{
				Paths: map[string]*PathItem{
					"/m": {Get: &Operation{Responses: map[string]*Response{
						"200": {Content: map[string]*MediaType{"application/json": {Ref: "#/components/mediaTypes/Missing"}}},
					}}},
				},
			},
			wantErr: "unresolved mediaType",
		},
		{
			name: "circular mediaType ref",
			doc: &Document{
				Components: &Components{
					MediaTypes: map[string]*MediaType{
						"M1": {Ref: "#/components/mediaTypes/M2"},
						"M2": {Ref: "#/components/mediaTypes/M1"},
					},
				},
				Paths: map[string]*PathItem{
					"/m": {AdditionalOperations: map[string]*Operation{
						"PURGE": {Responses: map[string]*Response{
							"200": {Content: map[string]*MediaType{"application/json": {Ref: "#/components/mediaTypes/M1"}}},
						}},
					}},
				},
			},
			wantErr: "circular mediaType",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := Resolve(tc.doc)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Resolve() error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
