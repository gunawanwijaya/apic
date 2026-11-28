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

func TestModularComponentsAndFluentServer(t *testing.T) {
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

	// 1. Contract-only (-components none): zero net/http, zero Client/Server
	contractCode, err := golang.Generate(doc, golang.Options{Package: "contract", Components: map[string]bool{"none": true}})
	if err != nil {
		t.Fatalf("contract-only: %v", err)
	}
	if strings.Contains(string(contractCode), `"net/http"`) || strings.Contains(string(contractCode), "NewServer") {
		t.Fatalf("unexpected transport code in contract-only:\n%s", contractCode)
	}

	// 2. Client-only (-components client): Client emitted, Server empty
	clientOnly, err := golang.Generate(doc, golang.Options{Package: "clientonly", Components: map[string]bool{"client": true}})
	if err != nil {
		t.Fatalf("client-only: %v", err)
	}
	if strings.Contains(string(clientOnly), "NewServer") {
		t.Fatalf("expected no Server when only client is enabled")
	}

	// 3. Server-only (-components server): CreateInvoice emitted, Webhook omitted
	serverOnly, err := golang.Generate(doc, golang.Options{Package: "serveronly", Components: map[string]bool{"server": true}})
	if err != nil {
		t.Fatalf("server-only: %v", err)
	}
	if strings.Contains(string(serverOnly), ") Webhook(") {
		t.Fatalf("expected no Webhook on Server when only server is enabled")
	}

	// 4. Webhook-only (-components webhook): Webhook emitted, CreateInvoice omitted from Server
	webhookOnly, err := golang.Generate(doc, golang.Options{Package: "webhookonly", Components: map[string]bool{"webhook": true}})
	if err != nil {
		t.Fatalf("webhook-only: %v", err)
	}
	if strings.Contains(string(webhookOnly), ") CreateInvoice(") {
		t.Fatalf("expected no CreateInvoice on Server when only webhook is enabled")
	}

	// 5. Full default build & wire execution
	fullCode, err := golang.Generate(doc, golang.Options{Package: "billing"})
	if err != nil {
		t.Fatalf("full: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/billing\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "billing_gen.go"), fullCode, 0o644)
	for pkg, src := range map[string][]byte{
		"contract":    contractCode,
		"clientonly":  clientOnly,
		"serveronly":  serverOnly,
		"webhookonly": webhookOnly,
	} {
		_ = os.MkdirAll(filepath.Join(tmp, pkg), 0o755)
		_ = os.WriteFile(filepath.Join(tmp, pkg, pkg+"_gen.go"), src, 0o644)
	}

	testCode := `package billing_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/billing"
	_ "example.com/billing/clientonly"
	_ "example.com/billing/contract"
	_ "example.com/billing/serveronly"
	_ "example.com/billing/webhookonly"
)

func TestUnimplementedAndChainedServer(t *testing.T) {
	// 1. Unregistered handlers return 501 Not Implemented instead of 404
	emptySrv := httptest.NewServer(billing.NewServer())
	defer emptySrv.Close()

	cli := billing.NewClient(emptySrv.Client())
	cli.BaseURL = emptySrv.URL

	_, err := cli.CreateInvoice(context.Background(), billing.CreateInvoiceRequest{Amount: 5000})
	var apiErr *billing.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotImplemented {
		t.Fatalf("expected 501 Not Implemented for unwired CreateInvoice, got %v", err)
	}

	whRec := httptest.NewRecorder()
	whReq := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{\"event_id\":\"ev_1\"}"))
	billing.NewServer().ServeHTTP(whRec, whReq)
	if whRec.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501 Not Implemented for unwired Webhook, got %d", whRec.Code)
	}

	// 2. Chained Server + Webhook
	var gotEvent string
	srv := billing.NewServer().
		CreateInvoice(func(_ context.Context, req billing.CreateInvoiceRequest) (billing.CreateInvoiceResponse, error) {
			return billing.CreateInvoiceResponse{Invoice: billing.Invoice{ID: "inv_1"}}, nil
		}).
		Webhook("s3cr3t", func(_ context.Context, evt *billing.InvoiceEvent) error {
			gotEvent = evt.EventID
			return nil
		})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	cli.BaseURL = ts.URL

	inv, err := cli.CreateInvoice(context.Background(), billing.CreateInvoiceRequest{Amount: 5000})
	if err != nil || inv.ID != "inv_1" {
		t.Fatalf("CreateInvoice failed: inv=%+v err=%v", inv, err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{\"event_id\":\"ev_99\"}"))
	req.Header.Set("X-Webhook-Secret", "s3cr3t")
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotEvent != "ev_99" {
		t.Fatalf("Webhook failed: code=%d gotEvent=%q", rec.Code, gotEvent)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "billing_test.go"), []byte(testCode), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("SDK test failed: %v\n%s", err, string(out))
	}
}
