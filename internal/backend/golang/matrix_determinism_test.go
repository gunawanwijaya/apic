package golang_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

const matrixSpecYAML = `openapi: 3.1.0
info:
  title: Determinism Matrix API
  version: 1.0.0
servers:
  - url: https://api.example.com/{env}
    variables:
      env:
        default: prod
security:
  - bearerAuth: []
  - apiKeyQuery: []
paths:
  /items/{id}:
    get:
      operationId: getItem
      parameters:
        - name: id
          in: path
          required: true
          schema: { type: integer, format: int64 }
        - name: since
          in: query
          schema: { type: string, format: date-time }
        - name: born
          in: query
          schema: { type: string, format: date }
        - name: cursor
          in: query
          schema: { type: string, format: byte }
        - name: tags
          in: query
          explode: false
          schema: { type: array, items: { type: string } }
        - name: session
          in: cookie
          schema: { type: string }
      responses:
        "200":
          description: Found
          headers:
            ETag:
              schema: { type: string }
            X-Remain:
              schema: { type: integer, format: int64 }
          content:
            application/json:
              schema: { $ref: "#/components/schemas/Item" }
        "404":
          description: Missing
          content:
            application/problem+json:
              schema: { $ref: "#/components/schemas/Problem" }
  /items:
    post:
      operationId: createItem
      security:
        - basicAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: "#/components/schemas/ItemInput" }
      responses:
        "201":
          description: Created
          content:
            application/json:
              schema: { $ref: "#/components/schemas/Item" }
  /forms:
    post:
      operationId: submitForm
      security: []
      requestBody:
        required: true
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              required: [title]
              properties:
                title: { type: string }
                priority: { type: integer, format: int64 }
      responses:
        "204":
          description: Accepted
  /uploads:
    post:
      operationId: uploadFile
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required: [doc]
              properties:
                doc: { $ref: "#/components/schemas/UploadBlob" }
                label: { type: string }
      responses:
        "200":
          description: Uploaded
          content:
            text/plain:
              schema: { type: string }
  /events:
    get:
      operationId: streamEvents
      responses:
        "200":
          description: Stream
          content:
            text/event-stream:
              itemSchema: { $ref: "#/components/schemas/EventPayload" }
  /blobs/{id}:
    get:
      operationId: downloadBlob
      parameters:
        - name: id
          in: path
          required: true
          schema: { type: string }
      responses:
        "200":
          description: Binary
          content:
            application/octet-stream:
              schema: { type: string, format: binary }
webhooks:
  itemCreated:
    post:
      operationId: onItemCreated
      parameters:
        - name: X-Hook-Secret
          in: header
          schema: { type: string }
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: "#/components/schemas/WebhookEvent" }
      responses:
        "200":
          description: Ack
components:
  securitySchemes:
    bearerAuth: { type: http, scheme: bearer }
    basicAuth: { type: http, scheme: basic }
    apiKeyQuery: { type: apiKey, in: query, name: api_key }
    oauth2Auth: { type: oauth2 }
  schemas:
    Status:
      type: string
      enum: [active, archived]
    ItemInput:
      type: object
      required: [name, status]
      properties:
        name: { type: string }
        status: { $ref: "#/components/schemas/Status" }
    Item:
      type: object
      required: [id, name, status]
      properties:
        id: { type: integer, format: int64 }
        name: { type: string }
        status: { $ref: "#/components/schemas/Status" }
        payload:
          oneOf:
            - $ref: "#/components/schemas/TextMeta"
            - $ref: "#/components/schemas/CountMeta"
    TextMeta:
      type: object
      required: [kind, text]
      properties:
        kind: { type: string, const: text }
        text: { type: string }
    CountMeta:
      type: object
      required: [kind, count]
      properties:
        kind: { type: string, const: count }
        count: { type: integer, format: int64 }
    Problem:
      type: object
      required: [title, status]
      properties:
        title: { type: string }
        status: { type: integer, format: int64 }
    UploadBlob:
      type: string
      format: binary
      x-apic-kind: file
    EventPayload:
      type: object
      required: [seq]
      properties:
        seq: { type: integer, format: int64 }
    WebhookEvent:
      type: object
      required: [event_id]
      properties:
        event_id: { type: string }
    OrphanUnusedSchema:
      type: object
      properties:
        never_used: { type: string }
`

func TestComponentsMethodsMatrixAndDeterminism(t *testing.T) {
	t.Parallel()

	baseUpgraded, err := openapi.UpgradeBytes([]byte(matrixSpecYAML), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("UpgradeBytes: %v", err)
	}
	for i := range 16 {
		again, uErr := openapi.UpgradeBytes([]byte(matrixSpecYAML), openapi.UpgradeOptions{})
		if uErr != nil {
			t.Fatalf("UpgradeBytes iter %d: %v", i, uErr)
		}
		if !bytes.Equal(baseUpgraded, again) {
			t.Fatalf("nondeterministic UpgradeBytes output on iteration %d", i)
		}
	}

	doc, err := openapi.ParseAndUpgrade([]byte(matrixSpecYAML), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}

	cases := []struct {
		pkg  string
		opts golang.Options
	}{
		{"c_default", golang.Options{Package: "c_default"}},
		{"c_none", golang.Options{Package: "c_none", Components: map[string]bool{"none": true}}},
		{"c_client", golang.Options{Package: "c_client", Components: map[string]bool{"client": true}}},
		{"c_server", golang.Options{Package: "c_server", Components: map[string]bool{"server": true}}},
		{"c_webhook", golang.Options{Package: "c_webhook", Components: map[string]bool{"webhook": true}}},
		{"c_cli_srv", golang.Options{Package: "c_cli_srv", Components: map[string]bool{"client": true, "server": true}}},
		{"c_cli_wh", golang.Options{Package: "c_cli_wh", Components: map[string]bool{"client": true, "webhook": true}}},
		{"c_srv_wh", golang.Options{Package: "c_srv_wh", Components: map[string]bool{"server": true, "webhook": true}}},
		{"c_all", golang.Options{Package: "c_all", Components: map[string]bool{"client": true, "server": true, "webhook": true}}},
		{"m_get", golang.Options{Package: "m_get", Methods: []string{"getItem"}}},
		{"m_create", golang.Options{Package: "m_create", Methods: []string{"createItem"}}},
		{"m_form", golang.Options{Package: "m_form", Methods: []string{"submitForm"}}},
		{"m_upload", golang.Options{Package: "m_upload", Methods: []string{"uploadFile"}}},
		{"m_stream", golang.Options{Package: "m_stream", Methods: []string{"streamEvents"}}},
		{"m_blob_none", golang.Options{Package: "m_blob_none", Components: map[string]bool{"none": true}, Methods: []string{"downloadBlob"}}},
	}

	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/matrix\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	for _, tc := range cases {
		first, gErr := golang.Generate(doc, tc.opts)
		if gErr != nil {
			t.Fatalf("Generate(%s): %v", tc.pkg, gErr)
		}
		// Determinism check across repeated compilations
		for i := range 8 {
			next, nErr := golang.Generate(doc, tc.opts)
			if nErr != nil {
				t.Fatalf("Generate(%s) iter %d: %v", tc.pkg, i, nErr)
			}
			if !bytes.Equal(first, next) {
				t.Fatalf("nondeterministic Generate(%s) on iteration %d", tc.pkg, i)
			}
		}
		if len(tc.opts.Methods) > 0 && strings.Contains(string(first), "OrphanUnusedSchema") {
			t.Fatalf("%s: expected OrphanUnusedSchema to be tree-shaken", tc.pkg)
		}
		pkgDir := filepath.Join(tmp, tc.pkg)
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", tc.pkg, err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, tc.pkg+"_gen.go"), first, 0o644); err != nil {
			t.Fatalf("write %s: %v", tc.pkg, err)
		}
	}

	for _, args := range [][]string{{"vet", "./..."}, {"build", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = tmp
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v failed: %v\n%s", args, err, string(out))
		}
	}
}
