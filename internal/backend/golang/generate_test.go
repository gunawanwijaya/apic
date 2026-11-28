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

func TestModularComponentsOmitzeroAndHardenedServer(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Billing API", Version: "1.0.0"},
		Servers: []openapi.Server{{URL: "http://{region}.billing.local/v1"}},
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
										"tags":   {Type: "array", Items: &openapi.Schema{Type: "string"}},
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

	contractCode, err := golang.Generate(doc, golang.Options{Package: "contract", Components: map[string]bool{"none": true}})
	if err != nil {
		t.Fatalf("contract-only: %v", err)
	}
	if strings.Contains(string(contractCode), `"net/http"`) || strings.Contains(string(contractCode), "NewServer") {
		t.Fatalf("unexpected transport code in contract-only:\n%s", contractCode)
	}

	clientOnly, err := golang.Generate(doc, golang.Options{Package: "clientonly", Components: map[string]bool{"client": true}})
	if err != nil {
		t.Fatalf("client-only: %v", err)
	}
	serverOnly, err := golang.Generate(doc, golang.Options{Package: "serveronly", Components: map[string]bool{"server": true}})
	if err != nil {
		t.Fatalf("server-only: %v", err)
	}
	webhookOnly, err := golang.Generate(doc, golang.Options{Package: "webhookonly", Components: map[string]bool{"webhook": true}})
	if err != nil {
		t.Fatalf("webhook-only: %v", err)
	}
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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"example.com/billing"
	_ "example.com/billing/clientonly"
	_ "example.com/billing/contract"
	_ "example.com/billing/serveronly"
	_ "example.com/billing/webhookonly"
)

func TestOmitzeroSlicesHostVarsAndErrorHandling(t *testing.T) {
	// 1. omitzero: nil slice omits field, non-nil empty slice []string{} marshals as []
	rawNil, err := json.Marshal(billing.CreateInvoiceRequest{Amount: 100, Tags: nil})
	if err != nil || strings.Contains(string(rawNil), "tags") {
		t.Fatalf("expected nil Tags to be omitted, got %s (err=%v)", rawNil, err)
	}
	rawEmpty, err := json.Marshal(billing.CreateInvoiceRequest{Amount: 100, Tags: []string{}})
	if err != nil || !strings.Contains(string(rawEmpty), "\"tags\":[]") {
		t.Fatalf("expected empty Tags slice to encode as [], got %s (err=%v)", rawEmpty, err)
	}

	// 2. Host variable substitution + wrapped APIError + OnError 500 hook + race-free Server
	var logged500 error
	srv := billing.NewServer().
		OnError(func(_ *http.Request, err error) {
			logged500 = err
		}).
		CreateInvoice(func(_ context.Context, req billing.CreateInvoiceRequest) (billing.CreateInvoiceResponse, error) {
			if req.Amount == 422 {
				return billing.CreateInvoiceResponse{}, fmt.Errorf("validation: %w", &billing.APIError{
					ErrorCode:   http.StatusUnprocessableEntity,
					Description: "invalid amount",
				})
			}
			if req.Amount == 500 {
				return billing.CreateInvoiceResponse{}, errors.New("db connection lost")
			}
			return billing.CreateInvoiceResponse{Invoice: billing.Invoice{ID: "inv_1"}}, nil
		})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	hc := ts.Client()
	hc.Transport = billing.ServerVarTransport{
		Base: hc.Transport,
		Vars: map[string]string{"region": strings.TrimPrefix(ts.URL, "http://")},
	}
	cli := billing.NewClient(hc)
	cli.BaseURL = "http://{region}"

	// Success over host-templated BaseURL
	inv, err := cli.CreateInvoice(context.Background(), billing.CreateInvoiceRequest{Amount: 5000, Tags: []string{}})
	if err != nil || inv.ID != "inv_1" {
		t.Fatalf("CreateInvoice failed: inv=%+v err=%v", inv, err)
	}

	// Wrapped *APIError preserves 422 via errors.As without firing OnError
	_, err = cli.CreateInvoice(context.Background(), billing.CreateInvoiceRequest{Amount: 422})
	var apiErr *billing.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusUnprocessableEntity || logged500 != nil {
		t.Fatalf("expected 422 APIError and nil logged500, got err=%v logged500=%v", err, logged500)
	}

	// Plain error triggers OnError and masks wire description as 500
	_, err = cli.CreateInvoice(context.Background(), billing.CreateInvoiceRequest{Amount: 500})
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusInternalServerError || logged500 == nil {
		t.Fatalf("expected 500 APIError and OnError callback, got err=%v logged500=%v", err, logged500)
	}

	// Concurrent handler re-wiring while requests are in flight (-race check)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 20 {
			srv.Webhook("s3cr3t", func(_ context.Context, _ *billing.InvoiceEvent) error { return nil })
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{\"event_id\":\"ev_1\"}"))
			req.Header.Set("X-Webhook-Secret", "s3cr3t")
			srv.ServeHTTP(rec, req)
		}
	}()
	wg.Wait()
}
`
	_ = os.WriteFile(filepath.Join(tmp, "billing_test.go"), []byte(testCode), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("SDK test failed: %v\n%s", err, string(out))
	}
}

func TestMixedRecursiveUnionAndFastMarshalVariant(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "RichDoc API", Version: "1.0.0"},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Span": {
					OneOf: []*openapi.Schema{
						{Type: "string"},
						{Type: "array", Items: &openapi.Schema{Ref: "#/components/schemas/Span"}},
						{Ref: "#/components/schemas/SpanBold"},
						{Ref: "#/components/schemas/SpanItalic"},
					},
					Discriminator: &openapi.Discriminator{
						PropertyName: "type",
						Mapping: map[string]string{
							"bold":   "#/components/schemas/SpanBold",
							"italic": "#/components/schemas/SpanItalic",
						},
					},
				},
				"SpanBold": {
					Type:          "object",
					Required:      []string{"type", "text"},
					PropertyOrder: []string{"meta", "type", "text"},
					Properties: map[string]*openapi.Schema{
						"meta": {Ref: "#/components/schemas/MetaBox"},
						"type": {Type: "string", Const: "bold"},
						"text": {Ref: "#/components/schemas/Span"},
					},
				},
				"SpanItalic": {
					Type:     "object",
					Required: []string{"text"},
					Properties: map[string]*openapi.Schema{
						"type": {Type: "string", Const: "italic"},
						"text": {Ref: "#/components/schemas/Span"},
					},
				},
				"MetaBox": {
					Type:     "object",
					Required: []string{"type"},
					Properties: map[string]*openapi.Schema{
						"type": {Type: "string"},
					},
				},
			},
		},
	}

	code, err := golang.Generate(doc, golang.Options{
		Package:    "richdoc",
		Components: map[string]bool{"none": true},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/richdoc\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "richdoc_gen.go"), code, 0o644)

	testSrc := `package richdoc_test

import (
	"encoding/json"
	"testing"

	"example.com/richdoc"
)

func TestMixedSpanRoundTrip(t *testing.T) {
	// Nested MetaBox has {"type":""} BEFORE outer SpanBold's {"type":""},
	// and SpanItalic omits *string Type via omitzero — exercising all marshalVariant paths.
	tree := richdoc.Span{
		Value: richdoc.SpanSlice{
			{Value: richdoc.SpanString("Hello, ")},
			{Value: richdoc.SpanBold{
				Meta: &richdoc.MetaBox{Type: ""},
				Text: richdoc.Span{
					Value: richdoc.SpanItalic{
						Text: richdoc.Span{Value: richdoc.SpanString("world")},
					},
				},
			}},
		},
	}

	raw, err := json.Marshal(tree)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want := ` + "`" + `["Hello, ",{"meta":{"type":""},"type":"bold","text":{"type":"italic","text":"world"}}]` + "`" + `
	if string(raw) != want {
		t.Fatalf("got  %s\nwant %s", raw, want)
	}

	var decoded richdoc.Span
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	items, ok := decoded.Value.(richdoc.SpanSlice)
	if !ok || len(items) != 2 {
		t.Fatalf("expected SpanSlice len 2, got %#v", decoded.Value)
	}
	if s, ok := items[0].Value.(richdoc.SpanString); !ok || s != "Hello, " {
		t.Fatalf("expected SpanString, got %#v", items[0].Value)
	}
	bold, ok := items[1].Value.(richdoc.SpanBold)
	if !ok || bold.Type != "bold" || bold.Meta.Type != "" {
		t.Fatalf("unexpected SpanBold: %+v", bold)
	}
	italic, ok := bold.Text.Value.(richdoc.SpanItalic)
	if !ok || italic.Text.Value != richdoc.SpanString("world") {
		t.Fatalf("unexpected SpanItalic: %+v", italic)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "richdoc_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("richdoc test failed: %v\n%s", err, string(out))
	}
}

func TestStreamingZeroReflectMultipart(t *testing.T) {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "Upload API", Version: "1.0.0"},
		Paths: map[string]*openapi.PathItem{
			"/upload": {
				Post: &openapi.Operation{
					OperationID: "uploadBundle",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"multipart/form-data": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"primary", "items"},
									Properties: map[string]*openapi.Schema{
										"primary": {
											OneOf: []*openapi.Schema{
												{Ref: "#/components/schemas/UploadFile"},
												{Type: "string"},
											},
										},
										"note":  {Type: "string"},
										"count": {Type: "integer", Format: "int64"},
										"items": {
											Type:  "array",
											Items: &openapi.Schema{Ref: "#/components/schemas/AttachmentItem"},
										},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"201": {
							Description: "Uploaded",
							Content: map[string]*openapi.MediaType{
								"application/json": {
									Schema: &openapi.Schema{Ref: "#/components/schemas/UploadReceipt"},
								},
							},
						},
					},
				},
			},
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"UploadFile": {
					Type:   "string",
					Format: "binary",
					XKind:  "file",
				},
				"AttachmentItem": {
					Type:     "object",
					Required: []string{"label", "blob"},
					Properties: map[string]*openapi.Schema{
						"label": {Type: "string"},
						"blob":  {Ref: "#/components/schemas/UploadFile"},
					},
				},
				"UploadReceipt": {
					Type:     "object",
					Required: []string{"total_bytes"},
					Properties: map[string]*openapi.Schema{
						"total_bytes": {Type: "integer", Format: "int64"},
					},
				},
			},
		},
	}

	fullCode, err := golang.Generate(doc, golang.Options{Package: "uploads"})
	if err != nil {
		t.Fatalf("Generate full: %v", err)
	}
	if strings.Contains(string(fullCode), `"reflect"`) {
		t.Fatalf("expected zero reflect import for multipart SDK:\n%s", fullCode)
	}

	// Verify client-only, server-only, and contract-only all compile cleanly with no unused imports
	clientOnly, err := golang.Generate(doc, golang.Options{Package: "clientonly", Components: map[string]bool{"client": true}})
	if err != nil {
		t.Fatalf("Generate client-only: %v", err)
	}
	serverOnly, err := golang.Generate(doc, golang.Options{Package: "serveronly", Components: map[string]bool{"server": true}})
	if err != nil {
		t.Fatalf("Generate server-only: %v", err)
	}
	contractOnly, err := golang.Generate(doc, golang.Options{Package: "contract", Components: map[string]bool{"none": true}})
	if err != nil {
		t.Fatalf("Generate contract-only: %v", err)
	}
	if strings.Contains(string(contractOnly), `"mime/multipart"`) {
		t.Fatalf("expected zero mime/multipart in contract-only")
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/uploads\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "uploads_gen.go"), fullCode, 0o644)
	for pkg, src := range map[string][]byte{
		"clientonly": clientOnly,
		"serveronly": serverOnly,
		"contract":   contractOnly,
	} {
		_ = os.MkdirAll(filepath.Join(tmp, pkg), 0o755)
		_ = os.WriteFile(filepath.Join(tmp, pkg, pkg+"_gen.go"), src, 0o644)
	}

	testSrc := `package uploads_test

import (
	"bytes"
	"context"
	"io"
	"net/http/httptest"
	"testing"

	"example.com/uploads"
	_ "example.com/uploads/clientonly"
	_ "example.com/uploads/contract"
	_ "example.com/uploads/serveronly"
)

func TestStreamedDirectAndNestedMultipart(t *testing.T) {
	srv := uploads.NewServer().UploadBundle(func(_ context.Context, req uploads.UploadBundleRequest) (uploads.UploadBundleResponse, error) {
		var total int64
		if req.Primary.InputFile != nil && req.Primary.InputFile.Reader != nil {
			n, err := io.Copy(io.Discard, req.Primary.InputFile)
			if err != nil {
				return uploads.UploadBundleResponse{}, err
			}
			total += n
		}
		for _, item := range req.Items {
			if item.Blob.Reader != nil {
				n, err := io.Copy(io.Discard, item.Blob)
				if err != nil {
					return uploads.UploadBundleResponse{}, err
				}
				total += n
			}
		}
		if req.Count != nil {
			total += *req.Count
		}
		return uploads.UploadBundleResponse{UploadReceipt: uploads.UploadReceipt{TotalBytes: total}}, nil
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	cli := uploads.NewClient(ts.Client())
	cli.BaseURL = ts.URL

	// Stream 2 MiB primary + 1 MiB nested attach:// without mutating caller slice
	origItems := []uploads.AttachmentItem{
		{
			Label: "chunk",
			Blob:  uploads.InputFile{Filename: "nested.bin", Reader: bytes.NewReader(make([]byte, 1<<20))},
		},
	}
	res, err := cli.UploadBundle(context.Background(), uploads.UploadBundleRequest{
		Primary: uploads.InputFileOrString{
			InputFile: &uploads.InputFile{Filename: "primary.bin", Reader: bytes.NewReader(make([]byte, 2<<20))},
		},
		Note:  new("123"),
		Count: new(int64(7)),
		Items: origItems,
	})
	if err != nil {
		t.Fatalf("UploadBundle failed: %v", err)
	}
	if want := int64((3 << 20) + 7); res.TotalBytes != want {
		t.Fatalf("got TotalBytes=%d, want %d", res.TotalBytes, want)
	}
	if origItems[0].Blob.Filename != "nested.bin" {
		t.Fatalf("caller slice mutated: got Filename=%q", origItems[0].Blob.Filename)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "uploads_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("uploads test failed: %v\n%s", err, string(out))
	}
}
