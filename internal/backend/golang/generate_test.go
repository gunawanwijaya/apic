package golang_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestZeroVendorLeakInBackend(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(path, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(string(raw)), "telegram") {
			t.Errorf("vendor leak: %s contains 'telegram'", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPlainRESTOpenAPI31WithReaderFromAndCustomDoer(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Billing API", Version: "1.0.0"},
		Servers: []openapi.Server{{URL: "https://api.billing.local/v1"}},
		Paths: map[string]*openapi.PathItem{
			"/invoices": {
				Post: &openapi.Operation{
					OperationID: "createInvoice",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"amount"},
									Properties: map[string]*openapi.Schema{
										"amount": {Type: "integer", Format: "int64"},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": {
							Description: "OK",
							Content: map[string]*openapi.MediaType{
								"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/Invoice"}},
							},
						},
					},
				},
			},
		},
		Webhooks: map[string]*openapi.PathItem{
			"invoicePaid": {
				Post: &openapi.Operation{
					OperationID: "onInvoicePaid",
					Parameters:  []openapi.Parameter{{Name: "X-Webhook-Secret", In: "header", Schema: &openapi.Schema{Type: "string"}}},
					RequestBody: &openapi.RequestBody{
						Content: map[string]*openapi.MediaType{
							"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/InvoiceEvent"}},
						},
					},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Invoice": {
					Type:       "object",
					Required:   []string{"id"},
					Properties: map[string]*openapi.Schema{"id": {Type: "string"}},
				},
				"InvoiceEvent": {
					Type:       "object",
					Required:   []string{"event_id"},
					Properties: map[string]*openapi.Schema{"event_id": {Type: "string"}},
				},
			},
		},
	}

	code, err := golang.Generate(doc, golang.Options{
		Package:    "billing",
		Components: map[string]bool{"types": true, "client": true, "webhook": true, "server": true, "mock": true},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/billing\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "billing_gen.go"), code, 0o644)
	testCode := `package billing_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/billing"
)

func TestRESTClientAndWebhookReaderFrom(t *testing.T) {
	srv := &billing.MockClient{
		CreateInvoiceFunc: func(_ context.Context, p billing.CreateInvoiceParams) (*billing.Invoice, error) {
			return &billing.Invoice{ID: "inv_1"}, nil
		},
	}
	ts := httptest.NewServer(billing.NewServerHandler(srv))
	defer ts.Close()

	var headerSeen string
	cli := billing.NewClient(
		billing.WithBaseURL(ts.URL),
		billing.WithHTTPClient(ts.Client()),
		billing.WithRequestEditor(func(_ context.Context, req *http.Request) error {
			req.Header.Set("X-Custom", "ok")
			headerSeen = req.Header.Get("X-Custom")
			return nil
		}),
	)
	inv, err := cli.CreateInvoice(context.Background(), billing.CreateInvoiceParams{Amount: 5000})
	if err != nil || inv.ID != "inv_1" || headerSeen != "ok" {
		t.Fatalf("CreateInvoice failed: inv=%+v err=%v", inv, err)
	}

	// Direct io.ReaderFrom usage inside caller's own server handler
	var evt billing.InvoiceEvent
	if _, err := evt.ReadFrom(strings.NewReader("{\"event_id\":\"ev_99\"}")); err != nil || evt.EventID != "ev_99" {
		t.Fatalf("ReadFrom failed: evt=%+v err=%v", evt, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "billing_test.go"), []byte(testCode), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("REST SDK test failed: %v\n%s", err, string(out))
	}
}
