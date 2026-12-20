// @ts-check

export const DEMO_SPEC_NAME = "acme-ledger.openapi.json";

export const DEMO_SPEC_TEXT = `{
  "openapi": "3.2.1",
  "info": {
    "title": "Acme Fulfillment & Ledger API",
    "version": "2.4.0",
    "description": "Built-in demo proving BigInt integer bounds (9999999999999999), inline span diagnostics, and raw-string wire snippets."
  },
  "servers": [
    { "url": "https://api.acme.internal/v2", "description": "Primary sandbox" }
  ],
  "components": {
    "securitySchemes": {
      "bearerAuth": { "type": "http", "scheme": "bearer", "description": "Sandbox JWT" }
    },
    "schemas": {
      "CurrencyAmount": {
        "type": "integer",
        "minimum": 0,
        "maximum": 9999999999999999,
        "description": "Minor-unit ledger integer exceeding IEEE-754 MAX_SAFE_INTEGER."
      },
      "Money": {
        "type": "object",
        "required": ["currency", "amount_minor"],
        "properties": {
          "currency": { "type": "string", "enum": ["IDR", "USD", "SGD"] },
          "amount_minor": { "$ref": "#/components/schemas/CurrencyAmount" }
        }
      },
      "CreateOrderInput": {
        "type": "object",
        "required": ["merchant_ref", "total"],
        "properties": {
          "merchant_ref": { "type": "string", "minLength": 3 },
          "total": { "$ref": "#/components/schemas/Money" },
          "notes": { "type": "string" }
        }
      },
      "Order": {
        "type": "object",
        "required": ["id", "status", "total"],
        "properties": {
          "id": { "type": "string", "format": "uuid" },
          "status": { "type": "string", "enum": ["pending", "settled", "void"] },
          "total": { "$ref": "#/components/schemas/Money" }
        }
      },
      "ProblemDetails": {
        "type": "object",
        "required": ["code", "message"],
        "properties": {
          "code": { "type": "string" },
          "message": { "type": "string" }
        }
      }
    }
  },
  "paths": {
    "/orders": {
      "post": {
        "operationId": "createOrder",
        "summary": "Submit a fulfillment order",
        "security": [{ "bearerAuth": [] }],
        "parameters": [
          {
            "name": "Idempotency-Key",
            "in": "header",
            "required": true,
            "schema": { "type": "string", "format": "uuid" },
            "description": "UUIDv7/v4 idempotency token"
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": { "$ref": "#/components/schemas/CreateOrderInput" }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Order accepted",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/Order" }
              }
            }
          },
          "422": {
            "description": "Contract validation failed",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ProblemDetails" }
              }
            }
          },
          "500": {
            "description": "Upstream ledger fault",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ProblemDetails" }
              }
            }
          }
        }
      }
    },
    "/orders/{orderId}": {
      "get": {
        "operationId": "getOrder",
        "summary": "Fetch order contract snapshot",
        "security": [{ "bearerAuth": [] }],
        "parameters": [
          { "name": "orderId", "in": "path", "required": true, "schema": { "type": "string" } },
          { "name": "expand", "in": "query", "required": false, "schema": { "type": "string" } }
        ],
        "responses": {
          "200": {
            "description": "Order found",
            "content": {
              "application/json": { "schema": { "$ref": "#/components/schemas/Order" } }
            }
          }
        }
      }
    }
  }
}
`;
