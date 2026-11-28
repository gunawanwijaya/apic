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
	Components map[string]bool // optional layers: "client", "server", "webhook", or "none" (nil/empty = all)
	Methods    []string        // optional operationId allowlist (tree-shakes unreachable schemas)
}

type templateData struct {
	Title            string
	Version          string
	SourceSHA        string
	Package          string
	Imports          []string
	ServerSpec       serverSpecView
	SecuritySchemes  []securitySchemeView
	HasServerAuth    bool
	Envelope         *envelopeView
	HasServerInt     bool
	HasServerFloat   bool
	HasServerBool    bool
	HasFileType      bool
	HasUpload        bool
	HasRefUnion      bool
	HasDiscUnion     bool
	HasOverlap       bool
	HasWebhookSecret bool
	HasStream        bool
	HasSSE           bool
	HasNDJSON        bool
	HasJSONSeq       bool
	HasBinaryResp    bool
	EnableClient     bool
	EnableServer     bool
	EnableWebhook    bool
	Schemas          []schemaView
	InlineUnions     []inlineUnionView
	Methods          []methodView
	Webhooks         []webhookView
}

// Generate compiles any normalized OpenAPI Document into a single gofmt-formatted Go source file.
func Generate(doc *openapi.Document, opts Options) ([]byte, error) {
	if opts.Package == "" {
		opts.Package = "sdk"
	}
	if len(opts.Components) == 0 {
		opts.Components = map[string]bool{
			"client":  true,
			"webhook": true,
			"server":  true,
		}
	}

	filteredDoc, err := openapi.Filter(doc, opts.Methods, opts.Components["webhook"])
	if err != nil {
		return nil, err
	}

	e := newEmitter(filteredDoc, opts)
	schemas := e.buildSchemas()
	securitySchemes := e.buildSecuritySchemes()
	methods := e.buildMethods(securitySchemes)
	webhooks := e.buildWebhooks(methods)
	hasUpload := e.annotateMultipart(schemas, methods)
	hasStream := e.hasSSE || e.hasNDJSON || e.hasJSONSeq

	inlineUnions := make([]inlineUnionView, 0, len(e.inlineOrder))
	for _, iu := range e.inlineOrder {
		inlineUnions = append(inlineUnions, *iu)
	}

	hasFileType := false
	if filteredDoc.Components != nil {
		for _, s := range filteredDoc.Components.Schemas {
			if s != nil && s.XKind == "file" {
				hasFileType = true
				break
			}
		}
	}

	hasRefUnion, hasPrimUnion, hasDisc, hasOverlap := inspectUnions(schemas, inlineUnions)

	enableClient := opts.Components["client"]
	enableServer := opts.Components["server"] && len(methods) > 0
	enableWebhook := opts.Components["webhook"] && len(webhooks) > 0

	hasServerAuth := false
	if enableServer && len(securitySchemes) > 0 {
		for _, m := range methods {
			if m.RequireAuth {
				hasServerAuth = true
				break
			}
		}
	}

	hasWebhookSecret := false
	if enableWebhook {
		for _, wh := range webhooks {
			if wh.SecretHeader != "" {
				hasWebhookSecret = true
				break
			}
		}
	}

	env := buildEnvelopeView(filteredDoc)
	srvSpec := parseServerSpec(filteredDoc.Servers)
	hasServerInt := e.hasIntParam || e.hasMultipartInt
	hasServerFloat := e.hasFloatParam || e.hasMultipartFloat
	hasServerBool := e.hasBoolParam || e.hasMultipartBool
	needsClientStrconv := e.hasIntParam || e.hasFloatParam || e.hasBoolParam
	needsServerStrconv := hasServerInt || hasServerFloat || hasServerBool

	data := templateData{
		Title:     filteredDoc.Info.Title,
		Version:   filteredDoc.Info.Version,
		SourceSHA: filteredDoc.XSourceSHA,
		Package:   opts.Package,
		Imports: computeImports(
			enableClient, enableServer, enableWebhook, len(methods) > 0,
			hasFileType, hasUpload, hasRefUnion, hasPrimUnion, hasDisc, hasOverlap, env != nil,
			hasStream, e.hasBinaryResp, hasServerAuth && e.hasBearerAuth,
			srvSpec, hasWebhookSecret, e.usesRawJSON, e.needsNetURL, needsClientStrconv, needsServerStrconv,
		),
		ServerSpec:       srvSpec,
		SecuritySchemes:  securitySchemes,
		HasServerAuth:    hasServerAuth,
		Envelope:         env,
		HasServerInt:     hasServerInt,
		HasServerFloat:   hasServerFloat,
		HasServerBool:    hasServerBool,
		HasFileType:      hasFileType,
		HasUpload:        hasUpload,
		HasRefUnion:      hasRefUnion,
		HasDiscUnion:     hasDisc,
		HasOverlap:       hasOverlap,
		HasWebhookSecret: hasWebhookSecret,
		HasStream:        hasStream,
		HasSSE:           e.hasSSE,
		HasNDJSON:        e.hasNDJSON,
		HasJSONSeq:       e.hasJSONSeq,
		HasBinaryResp:    e.hasBinaryResp,
		EnableClient:     enableClient,
		EnableServer:     enableServer,
		EnableWebhook:    enableWebhook,
		Schemas:          schemas,
		InlineUnions:     inlineUnions,
		Methods:          methods,
		Webhooks:         webhooks,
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

func inspectUnions(schemas []schemaView, inlines []inlineUnionView) (hasRef, hasPrim, hasDisc, hasOverlap bool) {
	for _, s := range schemas {
		if s.Union == nil {
			continue
		}
		hasRef = true
		if s.Union.DiscriminatorProp != "" {
			hasDisc = true
		} else if s.Union.ConstRule == nil && len(s.Union.OverlapCases) > 0 {
			hasOverlap = true
		}
	}
	for _, iu := range inlines {
		if iu.AllRefs {
			hasRef = true
			if iu.DiscriminatorProp != "" {
				hasDisc = true
			} else if len(iu.OverlapCases) > 0 {
				hasOverlap = true
			}
		} else {
			hasPrim = true
		}
	}
	return hasRef, hasPrim, hasDisc, hasOverlap
}

func computeImports(
	enableClient, enableServer, enableWebhook, hasMethods bool,
	hasFileType, hasUpload, hasRefUnion, hasPrimUnion, hasDisc, hasOverlap, hasEnvelope bool,
	hasStream, hasBinaryResp, needsServerBearerStrings bool,
	srvSpec serverSpecView,
	hasWebhookSecret, usesRawJSON, needsNetURL, needsClientStrconv, needsServerStrconv bool,
) []string {
	imps := map[string]bool{
		"fmt": true,
	}
	if hasMethods || enableClient || enableServer || enableWebhook {
		imps["context"] = true
	}
	if hasEnvelope || usesRawJSON {
		imps["encoding/json"] = true
	}
	if hasFileType {
		imps["bytes"] = true
		imps["encoding/json"] = true
		imps["io"] = true
	}
	if hasPrimUnion {
		imps["bytes"] = true
		imps["encoding/json"] = true
	}
	if hasRefUnion || hasDisc || hasOverlap {
		imps["bytes"] = true
		imps["encoding/json"] = true
		imps["reflect"] = true
	}
	if hasStream {
		imps["iter"] = true
	}
	if hasBinaryResp {
		imps["io"] = true
	}
	if enableClient {
		for _, pkg := range []string{"bytes", "encoding/json", "io", "net/http", "strings"} {
			imps[pkg] = true
		}
		if needsNetURL {
			imps["net/url"] = true
		}
		if needsClientStrconv {
			imps["strconv"] = true
		}
		if hasUpload {
			imps["mime/multipart"] = true
		}
		if hasStream {
			imps["bufio"] = true
		}
	}
	if enableServer {
		for _, pkg := range []string{"bytes", "encoding/json", "errors", "io", "net/http", "sync/atomic"} {
			imps[pkg] = true
		}
		if srvSpec.HasPathToken || needsServerBearerStrings {
			imps["strings"] = true
		}
		if needsServerStrconv {
			imps["strconv"] = true
		}
		if hasUpload {
			imps["mime/multipart"] = true
			imps["strings"] = true
		}
	}
	if enableWebhook {
		for _, pkg := range []string{"bytes", "encoding/json", "errors", "io", "net/http", "sync/atomic"} {
			imps[pkg] = true
		}
		if hasWebhookSecret {
			imps["crypto/subtle"] = true
		}
	}
	return sortedKeys(imps)
}
