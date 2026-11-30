package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestStreamingZeroReflectMultipart(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	srv := uploads.NewServer(uploads.Handlers{
		UploadBundle: func(_ context.Context, req uploads.UploadBundleRequest) (uploads.UploadBundleResponse, error) {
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
		},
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
