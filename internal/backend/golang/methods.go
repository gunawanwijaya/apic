package golang

import (
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func parseServerSpec(servers []openapi.Server) serverSpecView {
	if len(servers) == 0 || servers[0].URL == "" {
		return serverSpecView{DefaultBaseURL: "http://localhost:8080"}
	}
	rawURL := strings.TrimRight(servers[0].URL, "/")
	sv := serverSpecView{DefaultBaseURL: rawURL}

	seenVars := make(map[string]bool)
	scan := rawURL
	for {
		openIdx := strings.IndexByte(scan, '{')
		if openIdx < 0 {
			break
		}
		closeIdx := strings.IndexByte(scan[openIdx+1:], '}')
		if closeIdx < 0 {
			break
		}
		vName := scan[openIdx+1 : openIdx+1+closeIdx]
		if vName != "" && !seenVars[vName] {
			seenVars[vName] = true
			sv.Variables = append(sv.Variables, vName)
		}
		scan = scan[openIdx+1+closeIdx+1:]
	}

	if schemeEnd := strings.Index(rawURL, "://"); schemeEnd >= 0 {
		if _, pathPart, hasPath := strings.Cut(rawURL[schemeEnd+3:], "/"); hasPath {
			firstSeg, _, _ := strings.Cut(pathPart, "/")
			openIdx := strings.IndexByte(firstSeg, '{')
			closeIdx := strings.IndexByte(firstSeg, '}')
			if openIdx >= 0 && closeIdx > openIdx {
				sv.HasPathToken = true
				sv.SegmentPrefix = firstSeg[:openIdx]
			}
		}
	}
	return sv
}

func buildEnvelopeView(doc *openapi.Document) *envelopeView {
	if doc.XEnvelope == nil {
		return nil
	}
	prefix := strings.ToLower(strings.TrimSpace(doc.Info.Title))
	if prefix == "" {
		prefix = "api"
	}
	ev := &envelopeView{
		ErrorPrefix:      prefix + " error",
		OKField:          doc.XEnvelope.OKField,
		ResultField:      doc.XEnvelope.ResultField,
		ErrorCodeField:   doc.XEnvelope.ErrorCodeField,
		DescriptionField: doc.XEnvelope.DescriptionField,
		ParametersField:  doc.XEnvelope.ParametersField,
	}
	if ps := doc.XEnvelope.ParametersSchema; ps != "" && doc.Components != nil && doc.Components.Schemas[ps] != nil {
		ev.ParametersType = ps
	}
	return ev
}

type resolvedResponse struct {
	status     int
	schema     *openapi.Schema
	headers    map[string]*openapi.Header
	streamMode string // "", "sse", "ndjson", or "jsonseq"
	streamCT   string
	binary     bool
	binaryCT   string
	text       bool
	textCT     string
}

func (e *emitter) resolveResponse(op *openapi.Operation) resolvedResponse {
	inspect := func(code int, r *openapi.Response) resolvedResponse {
		if r.XUnwrapped != nil {
			return resolvedResponse{status: code, schema: r.XUnwrapped, headers: r.Headers}
		}
		if mt := e.lookupMediaType(r.Content, "application/json"); mt != nil {
			return resolvedResponse{status: code, schema: mt.Schema, headers: r.Headers}
		}
		if mt := e.lookupMediaType(r.Content, "text/plain"); mt != nil {
			return resolvedResponse{status: code, headers: r.Headers, text: true, textCT: "text/plain; charset=utf-8"}
		}
		if mt := e.lookupMediaType(r.Content, "text/event-stream"); mt != nil {
			s := mt.ItemSchema
			if s == nil {
				s = mt.Schema
			}
			return resolvedResponse{status: code, schema: s, headers: r.Headers, streamMode: "sse", streamCT: "text/event-stream"}
		}
		for _, ct := range []string{"application/x-ndjson", "application/ndjson", "application/jsonl"} {
			if mt := e.lookupMediaType(r.Content, ct); mt != nil {
				s := mt.ItemSchema
				if s == nil {
					s = mt.Schema
				}
				return resolvedResponse{status: code, schema: s, headers: r.Headers, streamMode: "ndjson", streamCT: ct}
			}
		}
		if mt := e.lookupMediaType(r.Content, "application/json-seq"); mt != nil {
			s := mt.ItemSchema
			if s == nil {
				s = mt.Schema
			}
			return resolvedResponse{status: code, schema: s, headers: r.Headers, streamMode: "jsonseq", streamCT: "application/json-seq"}
		}
		for _, ct := range sortedKeys(r.Content) {
			mt := e.derefMediaType(r.Content[ct])
			if isBinaryMediaType(ct, mt) {
				return resolvedResponse{status: code, headers: r.Headers, binary: true, binaryCT: ct}
			}
		}
		return resolvedResponse{status: code, headers: r.Headers}
	}

	for _, codeStr := range []string{"200", "201", "202", "204"} {
		if r := op.Responses[codeStr]; r != nil {
			code, _ := strconv.Atoi(codeStr)
			return inspect(code, r)
		}
	}
	for _, codeStr := range sortedKeys(op.Responses) {
		if len(codeStr) == 3 && codeStr[0] == '2' {
			if code, err := strconv.Atoi(codeStr); err == nil {
				return inspect(code, op.Responses[codeStr])
			}
		}
	}
	return resolvedResponse{status: 200}
}

func (e *emitter) buildWebhooks(methods []methodView) []webhookView {
	if len(e.doc.Webhooks) == 0 {
		return nil
	}

	usedServerMethods := map[string]int{"ServeHTTP": 1, "OnError": 1, "Auth": 1}
	for _, m := range methods {
		usedServerMethods[m.GoName] = 1
	}

	var validKeys []string
	for _, key := range sortedKeys(e.doc.Webhooks) {
		item := e.doc.Webhooks[key]
		if item == nil || item.Post == nil || item.Post.RequestBody == nil {
			continue
		}
		mt := e.lookupMediaType(item.Post.RequestBody.Content, "application/json")
		if mt == nil || mt.Schema == nil || mt.Schema.Ref == "" {
			continue
		}
		payloadRaw := refName(mt.Schema.Ref)
		if e.doc.Components == nil || e.doc.Components.Schemas[payloadRaw] == nil {
			continue
		}
		validKeys = append(validKeys, key)
	}

	out := make([]webhookView, 0, len(validKeys))
	for _, key := range validKeys {
		item := e.doc.Webhooks[key]
		mt := e.lookupMediaType(item.Post.RequestBody.Content, "application/json")
		payloadType := e.goTypeName(refName(mt.Schema.Ref))

		secretHeader := ""
		for _, p := range item.Post.Parameters {
			if p.In == "header" {
				secretHeader = p.Name
				break
			}
		}

		baseName := "Webhook"
		whPath := "/webhook"
		if len(validKeys) > 1 {
			baseName = "Webhook" + toExportedIdent(key)
			whPath = "/webhook/" + strings.TrimLeft(key, "/")
		}
		goName := uniqueFieldName(baseName, usedServerMethods)

		opID := item.Post.OperationID
		if opID == "" {
			opID = "webhook"
			if len(validKeys) > 1 {
				opID = key
			}
		}

		out = append(out, webhookView{
			GoName:       goName,
			OperationID:  opID,
			Path:         whPath,
			PayloadType:  payloadType,
			SecretHeader: secretHeader,
		})
	}
	return out
}

func (e *emitter) queryStringSchema(p openapi.Parameter) *openapi.Schema {
	if p.Schema != nil {
		return p.Schema
	}
	if len(p.Content) == 0 {
		return nil
	}
	if mt := e.lookupMediaType(p.Content, "application/x-www-form-urlencoded"); mt != nil && mt.Schema != nil {
		return mt.Schema
	}
	for _, ct := range sortedKeys(p.Content) {
		if mt := e.derefMediaType(p.Content[ct]); mt != nil && mt.Schema != nil {
			return mt.Schema
		}
	}
	return nil
}

func (e *emitter) seedResponseFieldNames(embedded bool, empty bool, binary bool, goType string) map[string]int {
	seen := make(map[string]int)
	switch {
	case binary:
		seen["Body"] = 1
		seen["ContentType"] = 1
	case embedded:
		seen[goType] = 1
		if s := e.schemaByGoName(goType); s != nil {
			for _, f := range e.buildBodyFields(goType, s, make(map[string]int)) {
				seen[f.Name] = 1
			}
		}
	case !empty:
		seen["Result"] = 1
	}
	return seen
}

func (e *emitter) trackParam(pv paramView) {
	switch {
	case pv.IsBytes:
		e.hasBytesParam = true
		e.usesBytes = true
	case pv.IsDate:
		e.hasDateParam = true
		e.usesDate = true
		e.usesTime = true
	case pv.ScalarType == "int64":
		e.hasIntParam = true
	case pv.ScalarType == "float64":
		e.hasFloatParam = true
	case pv.ScalarType == "bool":
		e.hasBoolParam = true
	case pv.ScalarType == "time.Time":
		e.hasTimeParam = true
		e.usesTime = true
	}
}

func (e *emitter) buildMethods(securitySchemes []securitySchemeView) []methodView {
	supportedSchemes := make(map[string]bool, len(securitySchemes))
	for _, sc := range securitySchemes {
		supportedSchemes[sc.Key] = true
	}

	var methods []methodView
	usedMethodNames := make(map[string]int)

	for _, path := range sortedKeys(e.doc.Paths) {
		item := e.doc.Paths[path]
		if item == nil {
			continue
		}
		for _, mo := range item.Operations() {
			op := mo.Op
			opID := openapi.EffectiveOperationID(mo.Method, path, op.OperationID)
			goName := uniqueFieldName(toExportedMethod(opID), usedMethodNames)
			reqName := e.uniqueTypeName(goName + "Request")
			respName := e.uniqueTypeName(goName + "Response")

			seenFields := make(map[string]int)
			var reqFields []fieldView
			var pathParams, queryParams, headerParams, cookieParams []paramView
			var queryString *queryStringView

			for _, p := range mergeParameters(item.Parameters, op.Parameters) {
				if p.In == "querystring" {
					qs, qf, expParams, expFields := e.buildQueryStringBinding(p, e.queryStringSchema(p), seenFields)
					if qs != nil && qf != nil {
						queryString = qs
						reqFields = append(reqFields, *qf)
					}
					for _, ep := range expParams {
						queryParams = append(queryParams, ep)
						e.trackParam(ep)
					}
					reqFields = append(reqFields, expFields...)
					continue
				}
				pv, fv, ok := e.buildParamView(p, seenFields)
				if !ok {
					continue
				}
				reqFields = append(reqFields, fv)
				switch p.In {
				case "path":
					pathParams = append(pathParams, pv)
					if pv.ScalarType == "string" || pv.ScalarType == "time.Time" || pv.IsBytes || pv.IsDate {
						e.needsNetURL = true
					}
				case "query":
					queryParams = append(queryParams, pv)
					e.needsNetURL = true
				case "header":
					headerParams = append(headerParams, pv)
				case "cookie":
					cookieParams = append(cookieParams, pv)
				}
				e.trackParam(pv)
			}

			hasBody := false
			bodyField := ""
			formBody := false
			textBody := false
			textBodyField := ""
			bodySchema, bodyKind := e.requestBodyInfo(op)
			switch bodyKind {
			case "json", "form":
				if bodySchema != nil {
					hasBody = true
					formBody = bodyKind == "form"
					bFields := e.buildBodyFields(reqName, bodySchema, seenFields)
					if len(bFields) > 0 || formBody {
						reqFields = append(reqFields, bFields...)
					} else if isNonObjectBodySchema(bodySchema) {
						rawBodySchema := bodySchema
						if mt := e.lookupMediaType(op.RequestBody.Content, "application/json"); mt != nil && mt.Schema != nil {
							rawBodySchema = mt.Schema
						}
						bodyField = uniqueFieldName("Body", seenFields)
						bodyReq := op.RequestBody != nil && op.RequestBody.Required
						reqFields = append(reqFields, fieldView{
							Name:    bodyField,
							Type:    e.fieldGoType(reqName, "body", rawBodySchema, bodyReq, false),
							JSONTag: "-",
						})
					}
				}
			case "text":
				hasBody = true
				textBody = true
				e.hasTextBody = true
				textBodyField = uniqueFieldName("Body", seenFields)
				reqFields = append(reqFields, fieldView{
					Name:    textBodyField,
					Type:    "string",
					JSONTag: "-",
				})
			}

			res := e.resolveResponse(op)
			var respGoType string
			var embedded bool
			respEmpty := false
			switch {
			case res.binary:
				e.hasBinaryResp = true
			case res.text:
				e.hasTextResp = true
				respGoType = "string"
			case res.streamMode != "":
				switch res.streamMode {
				case "sse":
					e.hasSSE = true
				case "jsonseq":
					e.hasJSONSeq = true
				default:
					e.hasNDJSON = true
				}
				respGoType, embedded = e.responseGoType(res.schema)
			default:
				respEmpty = e.doc.XEnvelope == nil && (res.status == 204 || res.schema == nil)
				if !respEmpty {
					respGoType, embedded = e.responseGoType(res.schema)
				}
			}

			var respHeaders []paramView
			if res.streamMode == "" && len(res.headers) > 0 {
				seenResp := e.seedResponseFieldNames(embedded, respEmpty, res.binary, respGoType)
				for _, hName := range sortedKeys(res.headers) {
					if strings.EqualFold(hName, "Content-Type") {
						continue
					}
					if hv, ok := e.buildResponseHeaderView(hName, res.headers[hName], seenResp); ok {
						respHeaders = append(respHeaders, hv)
					}
				}
			}

			exactErrs, rangeErrs, defErr := e.buildMethodErrors(goName, op)
			reqAuth, allowedSchemes := e.resolveMethodSecurity(op, supportedSchemes)

			mv := methodView{
				HTTPMethod:             mo.Method,
				Path:                   path,
				OperationID:            opID,
				GoName:                 goName,
				Doc:                    cleanDoc(op.Summary),
				SuccessStatus:          res.status,
				HasBody:                hasBody,
				BodyField:              bodyField,
				FormBody:               formBody,
				TextBody:               textBody,
				TextBodyField:          textBodyField,
				PathParams:             pathParams,
				QueryParams:            queryParams,
				HeaderParams:           headerParams,
				CookieParams:           cookieParams,
				QueryString:            queryString,
				RequestType:            reqName,
				RequestFields:          reqFields,
				ResponseType:           respName,
				ResponseGoType:         respGoType,
				ResponseEmbedded:       embedded,
				ResponseEmpty:          respEmpty,
				ResponseBinary:         res.binary,
				BinaryContentType:      res.binaryCT,
				ResponseText:           res.text,
				TextContentType:        res.textCT,
				ResponseHeaders:        respHeaders,
				ExactErrors:            exactErrs,
				RangeErrors:            rangeErrs,
				DefaultError:           defErr,
				StreamMode:             res.streamMode,
				StreamContentType:      res.streamCT,
				RequireAuth:            reqAuth,
				SecuritySchemesLiteral: goStringSliceLiteral(allowedSchemes),
			}
			if formBody {
				e.buildFormBodyCode(&mv)
			}
			methods = append(methods, mv)
		}
	}
	return methods
}

func isNonObjectBodySchema(s *openapi.Schema) bool {
	if s == nil {
		return false
	}
	if len(unionBranches(s)) > 0 {
		return true
	}
	switch s.Type {
	case "array", "string", "integer", "number", "boolean":
		return true
	case "object":
		return len(s.Properties) == 0 && len(s.AllOf) == 0 && s.AdditionalProperties != nil && !s.AdditionalProperties.IsFalse()
	}
	return false
}
