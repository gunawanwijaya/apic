package openapi

import (
	"strings"
	"testing"
)

func TestRealWorldOpenAPICorpusSmoke(t *testing.T) {
	t.Parallel()

	corpus := []struct {
		name       string
		raw        string
		wantSchema string
		wantPath   string
	}{
		{
			name: "Swagger 2.0 Legacy Petstore JSON",
			raw: `{
  "swagger": "2.0",
  "info": { "title": "Legacy Petstore", "version": "1.0.9" },
  "host": "petstore.example.test",
  "basePath": "/v1",
  "schemes": ["https"],
  "consumes": ["application/json"],
  "produces": ["application/json"],
  "paths": {
    "/pets": {
      "get": {
        "operationId": "findPets",
        "parameters": [
          { "name": "tags", "in": "query", "type": "array", "items": { "type": "string" } }
        ],
        "responses": {
          "200": {
            "description": "pet list",
            "schema": { "type": "array", "items": { "$ref": "#/definitions/Pet" } }
          }
        }
      }
    }
  },
  "definitions": {
    "Pet": {
      "type": "object",
      "required": ["id", "name"],
      "properties": {
        "id": { "type": "integer", "format": "int64" },
        "name": { "type": "string" }
      }
    }
  }
}`,
			wantSchema: "Pet",
			wantPath:   "/pets",
		},
		{
			name: "OpenAPI 3.0 YAML GitHub-Style Repos & Unions",
			raw: `openapi: 3.0.3
info:
  title: GitHub Style Repos API
  version: 2026-01-01
paths:
  /repos/{owner}/{repo}/issues:
    parameters:
      - $ref: "#/components/parameters/OwnerParam"
      - name: repo
        in: path
        required: true
        schema:
          type: string
    post:
      operationId: createIssue
      requestBody:
        $ref: "#/components/requestBodies/IssueBody"
      responses:
        "201":
          $ref: "#/components/responses/IssueCreated"
components:
  parameters:
    OwnerParam:
      name: owner
      in: path
      required: true
      schema:
        type: string
  requestBodies:
    IssueBody:
      required: true
      content:
        application/json:
          schema:
            $ref: "#/components/schemas/IssueInput"
  responses:
    IssueCreated:
      description: created
      headers:
        X-RateLimit-Remaining:
          schema:
            type: integer
      content:
        application/json:
          schema:
            $ref: "#/components/schemas/Issue"
  schemas:
    IssueInput:
      type: object
      required: [title]
      properties:
        title:
          type: string
        assignee:
          type: string
          nullable: true
    Issue:
      type: object
      required: [id, title]
      properties:
        id:
          type: integer
          format: int64
        title:
          type: string
`,
			wantSchema: "Issue",
			wantPath:   "/repos/{owner}/{repo}/issues",
		},
		{
			name: "OpenAPI 3.1 YAML Stripe-Style Polymorphic Billing",
			raw: `openapi: 3.1.0
info:
  title: Billing Subscriptions API
  version: 2026-03-01
$defs:
  Money:
    type: object
    required: [amount, currency]
    properties:
      amount:
        type: integer
      currency:
        type: string
paths:
  /v1/charges:
    post:
      operationId: createCharge
      requestBody:
        required: true
        content:
          application/x-www-form-urlencoded:
            schema:
              $ref: "#/components/schemas/ChargeForm"
      responses:
        "200":
          description: charge created
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/PaymentSource"
components:
  schemas:
    ChargeForm:
      type: object
      required: [total]
      properties:
        total:
          $ref: "#/$defs/Money"
        metadata:
          type: object
          additionalProperties:
            type: string
    CardSource:
      type: object
      required: [kind, last4]
      properties:
        kind:
          type: string
          const: card
        last4:
          type: string
    BankSource:
      type: object
      required: [kind, routing]
      properties:
        kind:
          type: string
          const: bank
        routing:
          type: string
    PaymentSource:
      oneOf:
        - $ref: "#/components/schemas/CardSource"
        - $ref: "#/components/schemas/BankSource"
      discriminator:
        propertyName: kind
`,
			wantSchema: "Money",
			wantPath:   "/v1/charges",
		},
	}

	for _, tc := range corpus {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			upgradedBytes, err := UpgradeBytes([]byte(tc.raw), UpgradeOptions{})
			if err != nil {
				t.Fatalf("UpgradeBytes failed: %v", err)
			}
			if len(upgradedBytes) == 0 {
				t.Fatalf("expected non-empty upgraded JSON bytes")
			}

			doc, err := ParseAndUpgrade([]byte(tc.raw), UpgradeOptions{})
			if err != nil {
				t.Fatalf("ParseAndUpgrade failed: %v", err)
			}
			if !strings.HasPrefix(doc.OpenAPI, "3.") {
				t.Fatalf("expected OpenAPI 3.x version, got %q", doc.OpenAPI)
			}
			if err := Resolve(doc); err != nil {
				t.Fatalf("Resolve failed: %v", err)
			}
			if doc.Paths[tc.wantPath] == nil {
				t.Fatalf("missing expected path %q", tc.wantPath)
			}
			if doc.Components == nil || doc.Components.Schemas[tc.wantSchema] == nil {
				t.Fatalf("missing expected schema %q", tc.wantSchema)
			}
		})
	}
}
