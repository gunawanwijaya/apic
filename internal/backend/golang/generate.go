package golang

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"text/template"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

//go:embed templates/*.go.tmpl
var templateFS embed.FS

var sdkTemplates = template.Must(template.New("root").ParseFS(templateFS, "templates/*.go.tmpl"))

type Options struct {
	Package    string
	Components map[string]bool // "types", "client", "webhook", "server", "mock"
	Methods    []string        // optional operationId allowlist (tree-shakes unreachable schemas)
}

type templateData struct {
	Title         string
	Version       string
	SourceSHA     string
	Package       string
	Imports       []string
	ServerSpec    serverSpecView
	Envelope      *envelopeView
	EnableTypes   bool
	EnableClient  bool
	EnableServer  bool
	EnableWebhook bool
	EnableMock    bool
	Schemas       []schemaView
	ParamStructs  []structView
	Methods       []methodView
	InlineUnions  []inlineUnionView
	Webhooks      []webhookView
}

// Generate compiles any normalized OpenAPI 3.1.0 Document into a single gofmt-formatted Go source file.
func Generate(doc *openapi.Document, opts Options) ([]byte, error) {
	if opts.Package == "" {
		opts.Package = "sdk"
	}
	if len(opts.Components) == 0 {
		opts.Components = map[string]bool{"types": true, "client": true, "webhook": true}
	}

	filteredDoc, err := openapi.Filter(doc, opts.Methods, opts.Components["webhook"])
	if err != nil {
		return nil, err
	}

	e := newEmitter(filteredDoc, opts)
	webhooks := e.buildWebhooks()

	enableTypes := opts.Components["types"]
	enableClient := opts.Components["client"]
	enableServer := opts.Components["server"]
	enableWebhook := opts.Components["webhook"] && len(webhooks) > 0
	enableMock := opts.Components["mock"]

	schemas := e.buildSchemas()
	paramStructs, methods := e.buildMethods()
	inlineUnions := make([]inlineUnionView, 0, len(e.inlineOrder))
	for _, iu := range e.inlineOrder {
		inlineUnions = append(inlineUnions, *iu)
	}

	data := templateData{
		Title:         filteredDoc.Info.Title,
		Version:       filteredDoc.Info.Version,
		SourceSHA:     filteredDoc.XSourceSHA,
		Package:       opts.Package,
		Imports:       computeImports(enableTypes, enableClient, enableServer, enableWebhook, enableMock, webhooks),
		ServerSpec:    parseServerSpec(filteredDoc.Servers),
		Envelope:      buildEnvelopeView(filteredDoc),
		EnableTypes:   enableTypes,
		EnableClient:  enableClient,
		EnableServer:  enableServer,
		EnableWebhook: enableWebhook,
		EnableMock:    enableMock,
		Schemas:       schemas,
		ParamStructs:  paramStructs,
		Methods:       methods,
		InlineUnions:  inlineUnions,
		Webhooks:      webhooks,
	}

	var raw bytes.Buffer
	if err := sdkTemplates.ExecuteTemplate(&raw, "root", data); err != nil {
		return nil, fmt.Errorf("execute sdk templates: %w", err)
	}

	formatted, err := format.Source(raw.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt generated source: %w\n--- raw source ---\n%s", err, raw.String())
	}
	return formatted, nil
}

func computeImports(enableTypes, enableClient, enableServer, enableWebhook, enableMock bool, webhooks []webhookView) []string {
	imps := make(map[string]bool)
	if enableTypes {
		for _, pkg := range []string{"bytes", "encoding/json", "fmt", "io", "reflect", "strconv"} {
			imps[pkg] = true
		}
	}
	if enableClient || enableServer {
		for _, pkg := range []string{"bytes", "context", "encoding/json", "fmt", "io", "mime/multipart", "net/http", "reflect", "strconv", "strings"} {
			imps[pkg] = true
		}
	}
	if enableWebhook {
		for _, pkg := range []string{"context", "io", "net/http"} {
			imps[pkg] = true
		}
		for _, wh := range webhooks {
			if wh.SecretHeader != "" {
				imps["crypto/subtle"] = true
			}
		}
	}
	if enableMock {
		imps["context"] = true
		imps["sync"] = true
	}
	return sortedKeys(imps)
}
