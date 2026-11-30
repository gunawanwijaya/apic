package golang

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"strconv"
	"strings"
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
	Title                  string
	Version                string
	Summary                string
	SourceSHA              string
	Package                string
	Imports                []string
	ServerSpec             serverSpecView
	SecuritySchemes        []securitySchemeView
	HasServerAuth          bool
	Envelope               *envelopeView
	UsesDate               bool
	DateTypeName           string
	HasServerInt           bool
	HasServerFloat         bool
	HasServerBool          bool
	HasServerTime          bool
	HasServerDate          bool
	HasServerBytes         bool
	HasClientInt           bool
	HasClientFloat         bool
	HasClientBool          bool
	HasClientTime          bool
	HasClientDate          bool
	HasClientBytes         bool
	HasRespHeaders         bool
	HasTypedErrors         bool
	UsesBuiltinProblem     bool
	ProblemTypeName        string
	HasFormBody            bool
	HasTextBody            bool
	HasTextResp            bool
	HasFileType            bool
	HasUpload              bool
	HasHoistUpload         bool
	HasMultipartJSON       bool
	HasServerMultipartJSON bool
	HasRefUnion            bool
	HasDiscUnion           bool
	HasOverlap             bool
	HasWebhookSecret       bool
	HasStream              bool
	HasSSE                 bool
	HasNDJSON              bool
	HasJSONSeq             bool
	HasBinaryResp          bool
	EnableClient           bool
	EnableServer           bool
	EnableWebhook          bool
	ClientParams           clientParamFlags
	ServerRoutes           serverRouteFlags
	ErrorDecoders          []errorDecoderView
	Schemas                []schemaView
	InlineUnions           []inlineUnionView
	Methods                []methodView
	Webhooks               []webhookView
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
	for i := range e.extraStructs {
		st := e.extraStructs[i]
		schemas = append(schemas, schemaView{Struct: &st})
	}
	webhooks := e.buildWebhooks(methods)
	hasUpload := e.annotateMultipart(schemas, methods)
	errorDecoders := dedupErrorDecoders(methods)
	cliParams := inspectClientParams(methods)
	srvRoutes := inspectServerRoutes(methods)
	hasStream := e.hasSSE || e.hasNDJSON || e.hasJSONSeq

	inlineUnions := make([]inlineUnionView, 0, len(e.inlineOrder))
	for _, iu := range e.inlineOrder {
		inlineUnions = append(inlineUnions, *iu)
	}
	hasHoistUpload, hasMultipartJSON, hasServerMultipartJSON := inspectMultipartUsage(schemas, inlineUnions, methods)

	hasFileType := e.usesFileType || hasUpload
	if !hasFileType && filteredDoc.Components != nil {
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
	hasServerInt := e.hasIntParam || e.hasMultipartInt || e.hasFormInt
	hasServerFloat := e.hasFloatParam || e.hasMultipartFloat || e.hasFormFloat
	hasServerBool := e.hasBoolParam || e.hasMultipartBool || e.hasFormBool
	hasServerTime := e.hasTimeParam || e.hasMultipartTime || e.hasFormTime
	hasServerDate := e.hasDateParam || e.hasMultipartDate || e.hasFormDate
	hasServerBytes := e.hasBytesParam || e.hasMultipartBytes || e.hasFormBytes

	hasClientInt := e.hasRespInt
	hasClientFloat := e.hasRespFloat
	hasClientBool := e.hasRespBool
	hasClientTime := e.hasRespTime
	hasClientDate := e.hasRespDate
	hasClientBytes := e.hasRespBytes

	needsClientStrconv := e.hasIntParam || e.hasFloatParam || e.hasBoolParam || e.hasFormInt || e.hasFormFloat || e.hasFormBool || e.hasRespInt || e.hasRespFloat || e.hasRespBool
	needsServerStrconv := hasServerInt || hasServerFloat || hasServerBool || e.hasRespInt || e.hasRespFloat || e.hasRespBool
	needsClientBase64 := e.hasBytesParam || e.hasFormBytes || e.hasRespBytes
	needsServerBase64 := hasServerBytes || e.hasRespBytes
	needsServerStrings := srvSpec.HasPathToken || (hasServerAuth && e.hasBearerAuth) || e.hasServerStrings || hasUpload

	data := templateData{
		Title:     filteredDoc.Info.Title,
		Version:   filteredDoc.Info.Version,
		Summary:   cleanDoc(filteredDoc.Info.Summary),
		SourceSHA: filteredDoc.XSourceSHA,
		Package:   opts.Package,
		Imports: computeImports(
			enableClient, enableServer, enableWebhook, len(methods) > 0,
			hasFileType, hasUpload, hasRefUnion, hasPrimUnion, hasDisc, hasOverlap, env != nil,
			hasStream, e.hasBinaryResp, e.hasFormBody, e.hasFormJSON, srvRoutes.HasServerQuery, e.usesTime, e.usesDate,
			e.hasTypedErrors, e.usesBuiltinProblem,
			needsServerStrings, hasWebhookSecret, e.usesRawJSON, e.needsNetURL,
			needsClientStrconv, needsServerStrconv, needsClientBase64, needsServerBase64,
		),
		ServerSpec:             srvSpec,
		SecuritySchemes:        securitySchemes,
		HasServerAuth:          hasServerAuth,
		Envelope:               env,
		UsesDate:               e.usesDate,
		DateTypeName:           e.dateTypeName,
		HasServerInt:           hasServerInt,
		HasServerFloat:         hasServerFloat,
		HasServerBool:          hasServerBool,
		HasServerTime:          hasServerTime,
		HasServerDate:          hasServerDate,
		HasServerBytes:         hasServerBytes,
		HasClientInt:           hasClientInt,
		HasClientFloat:         hasClientFloat,
		HasClientBool:          hasClientBool,
		HasClientTime:          hasClientTime,
		HasClientDate:          hasClientDate,
		HasClientBytes:         hasClientBytes,
		HasRespHeaders:         e.hasRespHeaders,
		HasTypedErrors:         e.hasTypedErrors,
		UsesBuiltinProblem:     e.usesBuiltinProblem,
		ProblemTypeName:        e.problemTypeName,
		HasFormBody:            e.hasFormBody,
		HasTextBody:            e.hasTextBody,
		HasTextResp:            e.hasTextResp,
		HasFileType:            hasFileType,
		HasUpload:              hasUpload,
		HasHoistUpload:         hasHoistUpload,
		HasMultipartJSON:       hasMultipartJSON,
		HasServerMultipartJSON: hasServerMultipartJSON,
		HasRefUnion:            hasRefUnion,
		HasDiscUnion:           hasDisc,
		HasOverlap:             hasOverlap,
		HasWebhookSecret:       hasWebhookSecret,
		HasStream:              hasStream,
		HasSSE:                 e.hasSSE,
		HasNDJSON:              e.hasNDJSON,
		HasJSONSeq:             e.hasJSONSeq,
		HasBinaryResp:          e.hasBinaryResp,
		EnableClient:           enableClient,
		EnableServer:           enableServer,
		EnableWebhook:          enableWebhook,
		ClientParams:           cliParams,
		ServerRoutes:           srvRoutes,
		ErrorDecoders:          errorDecoders,
		Schemas:                schemas,
		InlineUnions:           inlineUnions,
		Methods:                methods,
		Webhooks:               webhooks,
	}

	var raw bytes.Buffer
	if err := sdkTemplates.ExecuteTemplate(&raw, "root", data); err != nil {
		return nil, fmt.Errorf("execute sdk templates: %w", err)
	}

	formatted, err := format.Source(raw.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt generated source: %w\n--- raw source ---\n%s", err, formatSourceSnippet(raw.String(), err, 100))
	}
	return formatted, nil
}

func inspectMultipartUsage(schemas []schemaView, inlines []inlineUnionView, methods []methodView) (hasHoist, hasClientJSON, hasServerJSON bool) {
	for _, s := range schemas {
		if (s.Struct != nil && s.Struct.HasFile) || (s.Union != nil && s.Union.HasFile) {
			hasHoist = true
			break
		}
	}
	if !hasHoist {
		for _, iu := range inlines {
			if iu.HasFile {
				hasHoist = true
				break
			}
		}
	}
	for _, m := range methods {
		if !hasHoist && (strings.Contains(m.WriteMultipartBody, "_hoistUpload") || strings.Contains(m.WriteMultipartBody, "_uploadPart")) {
			hasHoist = true
		}
		if !hasClientJSON && strings.Contains(m.WriteMultipartBody, "_writeMultipartJSON") {
			hasClientJSON = true
		}
		if !hasServerJSON && strings.Contains(m.DecodeMultipartBody, "_unmarshalMultipartJSON") {
			hasServerJSON = true
		}
	}
	return hasHoist, hasClientJSON, hasServerJSON
}

func formatSourceSnippet(src string, err error, maxLines int) string {
	lines := strings.Split(src, "\n")
	start, end := 0, min(len(lines), maxLines)
	if err != nil {
		if lineStr, _, ok := strings.Cut(err.Error(), ":"); ok {
			if errLine, convErr := strconv.Atoi(strings.TrimSpace(lineStr)); convErr == nil && errLine >= 1 && errLine <= len(lines) {
				half := maxLines / 2
				start = max(0, errLine-1-half)
				end = min(len(lines), start+maxLines)
				if end-start < maxLines {
					start = max(0, end-maxLines)
				}
			}
		}
	}
	var b strings.Builder
	if start > 0 {
		fmt.Fprintf(&b, "... (%d lines omitted)\n", start)
	}
	for i := start; i < end; i++ {
		fmt.Fprintf(&b, "%6d | %s\n", i+1, lines[i])
	}
	if end < len(lines) {
		fmt.Fprintf(&b, "... (%d lines omitted)\n", len(lines)-end)
	}
	return b.String()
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
	hasStream, hasBinaryResp, hasFormBody, hasFormJSON, hasServerQuery, usesTime, usesDate bool,
	hasTypedErrors, usesBuiltinProblem bool,
	needsServerStrings, hasWebhookSecret, usesRawJSON, needsNetURL bool,
	needsClientStrconv, needsServerStrconv, needsClientBase64, needsServerBase64 bool,
) []string {
	imps := map[string]bool{
		"fmt": true,
	}
	if hasMethods || enableClient || enableServer || enableWebhook {
		imps["context"] = true
	}
	if usesTime {
		imps["time"] = true
	}
	if usesDate {
		imps["bytes"] = true
		imps["encoding/json"] = true
		imps["time"] = true
	}
	if hasEnvelope || usesRawJSON || (hasFormJSON && (enableClient || enableServer)) {
		imps["encoding/json"] = true
	}
	if hasTypedErrors {
		imps["encoding/json"] = true
		imps["net/http"] = true
		imps["strings"] = true
	}
	if usesBuiltinProblem {
		imps["bytes"] = true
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
		if needsNetURL || hasFormBody {
			imps["net/url"] = true
		}
		if needsClientStrconv {
			imps["strconv"] = true
		}
		if needsClientBase64 {
			imps["encoding/base64"] = true
		}
		if hasUpload {
			imps["mime/multipart"] = true
		}
		if hasStream {
			imps["bufio"] = true
		}
	}
	if enableServer {
		for _, pkg := range []string{"bytes", "encoding/json", "errors", "io", "net/http"} {
			imps[pkg] = true
		}
		if needsServerStrings {
			imps["strings"] = true
		}
		if hasFormBody || hasServerQuery {
			imps["net/url"] = true
		}
		if needsServerStrconv {
			imps["strconv"] = true
		}
		if needsServerBase64 {
			imps["encoding/base64"] = true
		}
		if hasUpload {
			imps["mime/multipart"] = true
		}
	}
	if enableWebhook {
		for _, pkg := range []string{"bytes", "encoding/json", "errors", "io", "net/http"} {
			imps[pkg] = true
		}
		if hasWebhookSecret {
			imps["crypto/subtle"] = true
		}
	}
	return sortedKeys(imps)
}
