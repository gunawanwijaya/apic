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
	streamMode string // "", "sse", "ndjson", or "jsonseq"
	streamCT   string
	binary     bool
	binaryCT   string
}

func (e *emitter) resolveResponse(op *openapi.Operation) resolvedResponse {
	inspect := func(code int, r *openapi.Response) resolvedResponse {
		if r.XUnwrapped != nil {
			return resolvedResponse{status: code, schema: r.XUnwrapped}
		}
		if mt := e.lookupMediaType(r.Content, "application/json"); mt != nil {
			return resolvedResponse{status: code, schema: mt.Schema}
		}
		if mt := e.lookupMediaType(r.Content, "text/event-stream"); mt != nil {
			s := mt.ItemSchema
			if s == nil {
				s = mt.Schema
			}
			return resolvedResponse{status: code, schema: s, streamMode: "sse", streamCT: "text/event-stream"}
		}
		for _, ct := range []string{"application/x-ndjson", "application/ndjson", "application/jsonl"} {
			if mt := e.lookupMediaType(r.Content, ct); mt != nil {
				s := mt.ItemSchema
				if s == nil {
					s = mt.Schema
				}
				return resolvedResponse{status: code, schema: s, streamMode: "ndjson", streamCT: ct}
			}
		}
		if mt := e.lookupMediaType(r.Content, "application/json-seq"); mt != nil {
			s := mt.ItemSchema
			if s == nil {
				s = mt.Schema
			}
			return resolvedResponse{status: code, schema: s, streamMode: "jsonseq", streamCT: "application/json-seq"}
		}
		for _, ct := range sortedKeys(r.Content) {
			mt := e.derefMediaType(r.Content[ct])
			if isBinaryMediaType(ct, mt) {
				return resolvedResponse{status: code, binary: true, binaryCT: ct}
			}
		}
		return resolvedResponse{status: code}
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
		payloadType := refName(mt.Schema.Ref)
		if e.doc.Components == nil || e.doc.Components.Schemas[payloadType] == nil {
			continue
		}
		validKeys = append(validKeys, key)
	}

	out := make([]webhookView, 0, len(validKeys))
	for _, key := range validKeys {
		item := e.doc.Webhooks[key]
		mt := e.lookupMediaType(item.Post.RequestBody.Content, "application/json")
		payloadType := refName(mt.Schema.Ref)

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
			var pathParams, queryParams, headerParams []paramView

			for _, p := range mergeParameters(item.Parameters, op.Parameters) {
				pv, fv, ok := e.buildParamView(p, seenFields)
				if !ok {
					continue
				}
				reqFields = append(reqFields, fv)
				switch p.In {
				case "path":
					pathParams = append(pathParams, pv)
					if pv.ScalarType == "string" {
						e.needsNetURL = true
					}
				case "query":
					queryParams = append(queryParams, pv)
					e.needsNetURL = true
				case "header":
					headerParams = append(headerParams, pv)
				}
				switch pv.ScalarType {
				case "int64":
					e.hasIntParam = true
				case "float64":
					e.hasFloatParam = true
				case "bool":
					e.hasBoolParam = true
				}
			}

			hasBody := false
			if bodySchema := e.requestBodySchema(op); bodySchema != nil {
				hasBody = true
				reqFields = append(reqFields, e.buildBodyFields(reqName, bodySchema, seenFields)...)
			}

			res := e.resolveResponse(op)
			var respGoType string
			var embedded bool
			respEmpty := false
			switch {
			case res.binary:
				e.hasBinaryResp = true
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

			reqAuth, allowedSchemes := e.resolveMethodSecurity(op, supportedSchemes)

			methods = append(methods, methodView{
				HTTPMethod:             mo.Method,
				Path:                   path,
				OperationID:            opID,
				GoName:                 goName,
				Doc:                    cleanDoc(op.Summary),
				SuccessStatus:          res.status,
				HasBody:                hasBody,
				PathParams:             pathParams,
				QueryParams:            queryParams,
				HeaderParams:           headerParams,
				RequestType:            reqName,
				RequestFields:          reqFields,
				ResponseType:           respName,
				ResponseGoType:         respGoType,
				ResponseEmbedded:       embedded,
				ResponseEmpty:          respEmpty,
				ResponseBinary:         res.binary,
				BinaryContentType:      res.binaryCT,
				StreamMode:             res.streamMode,
				StreamContentType:      res.streamCT,
				RequireAuth:            reqAuth,
				SecuritySchemesLiteral: goStringSliceLiteral(allowedSchemes),
			})
		}
	}
	return methods
}
