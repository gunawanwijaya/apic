package golang

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

type serverSpecView struct {
	DefaultBaseURL string
	HasPathToken   bool
	SegmentPrefix  string
	Variables      []string
}

type envelopeView struct {
	ErrorPrefix      string
	OKField          string
	ResultField      string
	ErrorCodeField   string
	DescriptionField string
	ParametersField  string
	ParametersType   string
}

type webhookView struct {
	GoName       string
	OperationID  string
	Path         string
	PayloadType  string
	SecretHeader string
}

type schemaView struct {
	Struct *structView
	Union  *unionView
}

type structView struct {
	Name   string
	Doc    string
	Fields []fieldView
}

type fieldView struct {
	Name    string
	Type    string
	JSONTag string
}

type definedVariantView struct {
	TypeName       string
	UnderlyingType string
	PrefixCond     string
}

type unionView struct {
	Name               string
	Doc                string
	VariantIface       string
	MarkerMethod       string
	DefinedTypes       []definedVariantView
	Variants           []variantTagView
	DiscriminatorProp  string
	DiscriminatorCases []discriminatorCase
	ConstRule          *constUnionView
	OverlapCases       []overlapCase
}

type constUnionView struct {
	JSONField      string
	ConstValue     int64
	MatchedVariant string
	OtherVariant   string
}

type variantTagView struct {
	TypeName string
	Tag      string
}

type discriminatorCase struct {
	Tag      string
	TypeName string
}

type overlapCase struct {
	Index            int
	TypeName         string
	KnownKeysLiteral string
	ReqKeysLiteral   string
}

type inlineUnionView struct {
	Name               string
	AllRefs            bool
	VariantIface       string
	MarkerMethod       string
	DefinedTypes       []definedVariantView
	Variants           []variantTagView
	DiscriminatorProp  string
	DiscriminatorCases []discriminatorCase
	OverlapCases       []overlapCase
	Branches           []inlineBranchView
}

type inlineBranchView struct {
	FieldName  string
	GoType     string
	PrefixCond string
}

type paramView struct {
	WireName   string
	GoName     string
	ScalarType string
	GoType     string
	Required   bool
	IsSlice    bool
}

func (p paramView) FormatValue(expr string) string {
	switch p.ScalarType {
	case "int64":
		return fmt.Sprintf("strconv.FormatInt(%s, 10)", expr)
	case "float64":
		return fmt.Sprintf("strconv.FormatFloat(%s, 'f', -1, 64)", expr)
	case "bool":
		return fmt.Sprintf("strconv.FormatBool(%s)", expr)
	default:
		return expr
	}
}

func (p paramView) FormatPathValue(expr string) string {
	if p.ScalarType == "string" {
		return fmt.Sprintf("url.PathEscape(%s)", expr)
	}
	return p.FormatValue(expr)
}

func (p paramView) ParseHelper() string {
	switch p.ScalarType {
	case "int64":
		return "_apic.parseInt64"
	case "float64":
		return "_apic.parseFloat64"
	case "bool":
		return "_apic.parseBool"
	default:
		return ""
	}
}

type methodView struct {
	HTTPMethod       string
	Path             string
	OperationID      string
	GoName           string
	Doc              string
	SuccessStatus    int
	HasBody          bool
	PathParams       []paramView
	QueryParams      []paramView
	HeaderParams     []paramView
	RequestType      string
	RequestFields    []fieldView
	ResponseType     string
	ResponseGoType   string
	ResponseEmbedded bool
	ResponseEmpty    bool
}

type emitter struct {
	doc           *openapi.Document
	opts          Options
	inlineByKey   map[string]*inlineUnionView
	inlineOrder   []*inlineUnionView
	usedNames     map[string]bool
	reqValueRefs  map[string]map[string]bool
	usesRawJSON   bool
	needsNetURL   bool
	hasIntParam   bool
	hasFloatParam bool
	hasBoolParam  bool
}

func newEmitter(doc *openapi.Document, opts Options) *emitter {
	e := &emitter{
		doc:          doc,
		opts:         opts,
		inlineByKey:  make(map[string]*inlineUnionView),
		usedNames:    make(map[string]bool),
		reqValueRefs: make(map[string]map[string]bool),
	}
	if doc.Components != nil {
		for name := range doc.Components.Schemas {
			e.usedNames[name] = true
		}
	}
	e.buildRequiredStructGraph()
	return e
}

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

func (e *emitter) buildWebhooks(methods []methodView) []webhookView {
	if len(e.doc.Webhooks) == 0 {
		return nil
	}

	usedServerMethods := map[string]int{"ServeHTTP": 1, "OnError": 1}
	for _, m := range methods {
		usedServerMethods[m.GoName] = 1
	}

	var validKeys []string
	for _, key := range sortedKeys(e.doc.Webhooks) {
		item := e.doc.Webhooks[key]
		if item == nil || item.Post == nil || item.Post.RequestBody == nil {
			continue
		}
		mt := item.Post.RequestBody.Content["application/json"]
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
		payloadType := refName(item.Post.RequestBody.Content["application/json"].Schema.Ref)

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

func (e *emitter) buildSchemas() []schemaView {
	if e.doc.Components == nil {
		return nil
	}
	var names []string
	for name, s := range e.doc.Components.Schemas {
		if s.XKind == "file" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]schemaView, 0, len(names))
	for _, name := range names {
		s := e.doc.Components.Schemas[name]
		if len(s.OneOf) > 0 {
			u := e.buildUnionView(name, s)
			out = append(out, schemaView{Union: &u})
			continue
		}
		st := e.buildStructView(name, s, true)
		out = append(out, schemaView{Struct: &st})
	}
	return out
}

func (e *emitter) buildStructView(name string, s *openapi.Schema, trackCycles bool) structView {
	reqSet := toSet(s.Required)
	seenGoNames := make(map[string]int)
	var fields []fieldView

	for _, propName := range orderedKeys(s) {
		prop := s.Properties[propName]
		req := reqSet[propName]
		tag := propName
		if !req {
			tag += ",omitzero"
		}
		fields = append(fields, fieldView{
			Name:    uniqueFieldName(toExportedIdent(propName), seenGoNames),
			Type:    e.fieldGoType(name, propName, prop, req, trackCycles),
			JSONTag: tag,
		})
	}
	return structView{
		Name:   name,
		Doc:    cleanDoc(s.Description),
		Fields: fields,
	}
}

func (e *emitter) buildUnionView(name string, s *openapi.Schema) unionView {
	u := unionView{
		Name:         name,
		Doc:          cleanDoc(s.Description),
		VariantIface: name + "Variant",
		MarkerMethod: "is" + name + "Variant",
	}

	tagByType := make(map[string]string)
	if s.Discriminator != nil && len(s.Discriminator.Mapping) > 0 {
		u.DiscriminatorProp = s.Discriminator.PropertyName
		for _, tag := range sortedKeys(s.Discriminator.Mapping) {
			tName := refName(s.Discriminator.Mapping[tag])
			tagByType[tName] = tag
			u.DiscriminatorCases = append(u.DiscriminatorCases, discriminatorCase{
				Tag:      tag,
				TypeName: tName,
			})
		}
	}

	var objVariantNames []string
	for _, sub := range s.OneOf {
		if sub.Ref != "" && !e.isFileSchemaRef(sub) {
			vName := refName(sub.Ref)
			objVariantNames = append(objVariantNames, vName)
			u.Variants = append(u.Variants, variantTagView{
				TypeName: vName,
				Tag:      tagByType[vName],
			})
			continue
		}
		dv := e.allocDefinedVariant(name, sub)
		u.DefinedTypes = append(u.DefinedTypes, dv)
		u.Variants = append(u.Variants, variantTagView{
			TypeName: dv.TypeName,
			Tag:      "",
		})
	}

	if u.DiscriminatorProp != "" {
		return u
	}
	if cr := e.detectIntConstUnion(objVariantNames); cr != nil {
		u.ConstRule = cr
		return u
	}
	if len(objVariantNames) > 0 {
		u.OverlapCases = e.buildOverlapCases(objVariantNames)
	}
	return u
}

func (e *emitter) allocDefinedVariant(unionName string, sub *openapi.Schema) definedVariantView {
	goT := e.valueGoType(unionName, sub)
	kind := sub.Type
	suffix := toExportedIdent(goT)
	if e.isFileSchemaRef(sub) {
		kind = "file"
		suffix = "InputFile"
	} else if sub.Type == "array" {
		elemT := e.valueGoType(unionName, sub.Items)
		if elemT == unionName {
			suffix = "Slice"
		} else {
			suffix = toExportedIdent(strings.TrimPrefix(elemT, "[]")) + "Slice"
		}
	}
	tName := e.uniqueTypeName(unionName + suffix)
	return definedVariantView{
		TypeName:       tName,
		UnderlyingType: goT,
		PrefixCond:     jsonPrefixCondition(kind),
	}
}

func (e *emitter) uniqueTypeName(base string) string {
	cand := base
	for n := 2; e.usedNames[cand]; n++ {
		cand = fmt.Sprintf("%s%d", base, n)
	}
	e.usedNames[cand] = true
	return cand
}

func (e *emitter) detectIntConstUnion(variants []string) *constUnionView {
	if len(variants) != 2 || e.doc.Components == nil {
		return nil
	}
	s0, s1 := e.doc.Components.Schemas[variants[0]], e.doc.Components.Schemas[variants[1]]
	if s0 == nil || s1 == nil {
		return nil
	}
	for prop, p0 := range s0.Properties {
		if val, ok := intConstValue(p0.Const); ok && s1.Properties[prop] != nil && s1.Properties[prop].Const == nil {
			return &constUnionView{JSONField: prop, ConstValue: val, MatchedVariant: variants[0], OtherVariant: variants[1]}
		}
	}
	for prop, p1 := range s1.Properties {
		if val, ok := intConstValue(p1.Const); ok && s0.Properties[prop] != nil && s0.Properties[prop].Const == nil {
			return &constUnionView{JSONField: prop, ConstValue: val, MatchedVariant: variants[1], OtherVariant: variants[0]}
		}
	}
	return nil
}

func intConstValue(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		if float64(int64(n)) == n {
			return int64(n), true
		}
	}
	return 0, false
}

func (e *emitter) buildOverlapCases(variants []string) []overlapCase {
	cases := make([]overlapCase, 0, len(variants))
	for idx, vName := range variants {
		var known, req []string
		if e.doc.Components != nil {
			if vs := e.doc.Components.Schemas[vName]; vs != nil {
				known = orderedKeys(vs)
				req = vs.Required
			}
		}
		cases = append(cases, overlapCase{
			Index:            idx,
			TypeName:         vName,
			KnownKeysLiteral: goStringSliceLiteral(known),
			ReqKeysLiteral:   goStringSliceLiteral(req),
		})
	}
	return cases
}

func (e *emitter) buildMethods() []methodView {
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

			statusCode, retSchema := e.resolveResponse(op)
			respEmpty := e.doc.XEnvelope == nil && (statusCode == 204 || retSchema == nil)
			var respGoType string
			var embedded bool
			if !respEmpty {
				respGoType, embedded = e.responseGoType(retSchema)
			}

			methods = append(methods, methodView{
				HTTPMethod:       mo.Method,
				Path:             path,
				OperationID:      opID,
				GoName:           goName,
				Doc:              cleanDoc(op.Summary),
				SuccessStatus:    statusCode,
				HasBody:          hasBody,
				PathParams:       pathParams,
				QueryParams:      queryParams,
				HeaderParams:     headerParams,
				RequestType:      reqName,
				RequestFields:    reqFields,
				ResponseType:     respName,
				ResponseGoType:   respGoType,
				ResponseEmbedded: embedded,
				ResponseEmpty:    respEmpty,
			})
		}
	}
	return methods
}

func mergeParameters(pathParams, opParams []openapi.Parameter) []openapi.Parameter {
	if len(pathParams) == 0 && len(opParams) == 0 {
		return nil
	}
	out := make([]openapi.Parameter, 0, len(pathParams)+len(opParams))
	idxByKey := make(map[string]int, len(pathParams)+len(opParams))
	for _, p := range pathParams {
		key := p.In + ":" + strings.ToLower(p.Name)
		idxByKey[key] = len(out)
		out = append(out, p)
	}
	for _, p := range opParams {
		key := p.In + ":" + strings.ToLower(p.Name)
		if idx, exists := idxByKey[key]; exists {
			out[idx] = p
		} else {
			idxByKey[key] = len(out)
			out = append(out, p)
		}
	}
	return out
}

func (e *emitter) buildParamView(p openapi.Parameter, seenFields map[string]int) (paramView, fieldView, bool) {
	if p.In != "path" && p.In != "query" && p.In != "header" {
		return paramView{}, fieldView{}, false
	}
	s := p.Schema
	if s != nil && s.Ref != "" && e.doc.Components != nil {
		if target := e.doc.Components.Schemas[refName(s.Ref)]; target != nil {
			s = target
		}
	}
	isSlice := s != nil && s.Type == "array"
	elem := s
	if isSlice {
		elem = s.Items
		if elem != nil && elem.Ref != "" && e.doc.Components != nil {
			if target := e.doc.Components.Schemas[refName(elem.Ref)]; target != nil {
				elem = target
			}
		}
	}
	scalar := "string"
	if elem != nil {
		switch elem.Type {
		case "integer":
			scalar = "int64"
		case "number":
			scalar = "float64"
		case "boolean":
			scalar = "bool"
		}
	}

	req := p.Required || p.In == "path"
	goType := scalar
	switch {
	case isSlice:
		goType = "[]" + scalar
	case !req:
		goType = "*" + scalar
	}

	goName := uniqueFieldName(toExportedIdent(p.Name), seenFields)
	pv := paramView{
		WireName:   p.Name,
		GoName:     goName,
		ScalarType: scalar,
		GoType:     goType,
		Required:   req,
		IsSlice:    isSlice,
	}
	fv := fieldView{
		Name:    goName,
		Type:    goType,
		JSONTag: "-",
	}
	return pv, fv, true
}

func (e *emitter) requestBodySchema(op *openapi.Operation) *openapi.Schema {
	if op.RequestBody == nil {
		return nil
	}
	for _, ct := range []string{"application/json", "multipart/form-data"} {
		if mt := op.RequestBody.Content[ct]; mt != nil && mt.Schema != nil {
			if mt.Schema.Ref != "" && e.doc.Components != nil {
				if target := e.doc.Components.Schemas[refName(mt.Schema.Ref)]; target != nil {
					return target
				}
			}
			return mt.Schema
		}
	}
	return nil
}

func (e *emitter) buildBodyFields(reqName string, s *openapi.Schema, seenFields map[string]int) []fieldView {
	if len(s.Properties) == 0 {
		return nil
	}
	reqSet := toSet(s.Required)
	var fields []fieldView
	for _, propName := range orderedKeys(s) {
		prop := s.Properties[propName]
		req := reqSet[propName]
		tag := propName
		if !req {
			tag += ",omitzero"
		}
		fields = append(fields, fieldView{
			Name:    uniqueFieldName(toExportedIdent(propName), seenFields),
			Type:    e.fieldGoType(reqName, propName, prop, req, false),
			JSONTag: tag,
		})
	}
	return fields
}

func (e *emitter) responseGoType(s *openapi.Schema) (string, bool) {
	if s == nil {
		return "bool", false
	}
	if s.Type == "array" {
		return "[]" + e.valueGoType("", s.Items), false
	}
	base := e.valueGoType("", s)
	switch base {
	case "bool", "int64", "float64", "string", "json.RawMessage":
		return base, false
	default:
		return base, true
	}
}

func (e *emitter) resolveResponse(op *openapi.Operation) (int, *openapi.Schema) {
	extract := func(r *openapi.Response) *openapi.Schema {
		if r.XUnwrapped != nil {
			return r.XUnwrapped
		}
		if mt := r.Content["application/json"]; mt != nil {
			return mt.Schema
		}
		return nil
	}
	for _, codeStr := range []string{"200", "201", "202", "204"} {
		if r := op.Responses[codeStr]; r != nil {
			code, _ := strconv.Atoi(codeStr)
			return code, extract(r)
		}
	}
	for _, codeStr := range sortedKeys(op.Responses) {
		if len(codeStr) == 3 && codeStr[0] == '2' {
			if code, err := strconv.Atoi(codeStr); err == nil {
				return code, extract(op.Responses[codeStr])
			}
		}
	}
	return 200, nil
}

func (e *emitter) buildRequiredStructGraph() {
	if e.doc.Components == nil {
		return
	}
	for name, s := range e.doc.Components.Schemas {
		if s.Type != "object" || len(s.Properties) == 0 {
			continue
		}
		reqSet := toSet(s.Required)
		edges := make(map[string]bool)
		for _, propName := range orderedKeys(s) {
			if !reqSet[propName] {
				continue
			}
			prop := s.Properties[propName]
			if prop.Ref != "" {
				target := refName(prop.Ref)
				ts := e.doc.Components.Schemas[target]
				if ts != nil && ts.XKind != "file" && len(ts.OneOf) == 0 {
					edges[target] = true
				}
			}
		}
		e.reqValueRefs[name] = edges
	}
}

func (e *emitter) createsValueCycle(fromStruct, toStruct string) bool {
	if fromStruct == toStruct {
		return true
	}
	visited := make(map[string]bool)
	var dfs func(curr string) bool
	dfs = func(curr string) bool {
		if curr == fromStruct {
			return true
		}
		if visited[curr] {
			return false
		}
		visited[curr] = true
		for next := range e.reqValueRefs[curr] {
			if dfs(next) {
				return true
			}
		}
		return false
	}
	return dfs(toStruct)
}

func (e *emitter) fieldGoType(parentStruct, propName string, s *openapi.Schema, required bool, trackCycles bool) string {
	if s.Type == "array" {
		return "[]" + e.valueGoType(propName, s.Items)
	}
	base := e.valueGoType(propName, s)
	if !required {
		return "*" + base
	}
	if trackCycles && s.Ref != "" && e.doc.Components != nil {
		target := refName(s.Ref)
		ts := e.doc.Components.Schemas[target]
		if ts != nil && ts.XKind != "file" && len(ts.OneOf) == 0 {
			if e.createsValueCycle(parentStruct, target) {
				delete(e.reqValueRefs[parentStruct], target)
				return "*" + base
			}
		}
	}
	return base
}

func (e *emitter) valueGoType(propHint string, s *openapi.Schema) string {
	if s == nil {
		e.usesRawJSON = true
		return "json.RawMessage"
	}
	if s.Ref != "" {
		target := refName(s.Ref)
		if e.doc.Components != nil {
			if ts := e.doc.Components.Schemas[target]; ts != nil && ts.XKind == "file" {
				return "InputFile"
			}
		}
		return target
	}
	if len(s.OneOf) > 0 {
		return e.resolveInlineOneOf(propHint, s)
	}
	switch s.Type {
	case "integer":
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "string":
		if s.XKind == "file" {
			return "InputFile"
		}
		return "string"
	case "array":
		return "[]" + e.valueGoType(propHint, s.Items)
	default:
		e.usesRawJSON = true
		return "json.RawMessage"
	}
}

func (e *emitter) isFileSchemaRef(s *openapi.Schema) bool {
	if s.Ref == "" {
		return s.XKind == "file"
	}
	if e.doc.Components == nil {
		return false
	}
	ts := e.doc.Components.Schemas[refName(s.Ref)]
	return ts != nil && ts.XKind == "file"
}

func (e *emitter) resolveInlineOneOf(propHint string, s *openapi.Schema) string {
	branches := s.OneOf
	sigs := make([]string, len(branches))
	for i, b := range branches {
		sigs[i] = e.branchSignature(b)
	}
	sortedSigs := append([]string(nil), sigs...)
	sort.Strings(sortedSigs)
	key := strings.Join(sortedSigs, "|")
	if s.Discriminator != nil && s.Discriminator.PropertyName != "" {
		key += "#disc:" + s.Discriminator.PropertyName
	}
	if existing, ok := e.inlineByKey[key]; ok {
		return existing.Name
	}

	var objVariants []string
	var uBranches []inlineBranchView
	var nameParts []string
	seenBranchFields := make(map[string]int)

	for _, b := range branches {
		goT := e.valueGoType("", b)
		isObjRef := b.Ref != "" && !e.isFileSchemaRef(b)
		if isObjRef {
			objVariants = append(objVariants, goT)
		}
		kind := b.Type
		if e.isFileSchemaRef(b) {
			kind = "file"
		} else if b.Ref != "" {
			kind = "object"
		}
		rawName := goT
		if strings.HasPrefix(rawName, "[]") {
			rawName = strings.TrimPrefix(rawName, "[]") + "_slice"
		}
		fName := uniqueFieldName(toExportedIdent(rawName), seenBranchFields)
		uBranches = append(uBranches, inlineBranchView{
			FieldName:  fName,
			GoType:     goT,
			PrefixCond: jsonPrefixCondition(kind),
		})
		nameParts = append(nameParts, fName)
	}

	useVariantIface := len(objVariants) == len(branches) || len(objVariants) >= 2
	name := e.pickInlineUnionName(propHint, useVariantIface, nameParts)
	iu := &inlineUnionView{
		Name:         name,
		AllRefs:      useVariantIface,
		VariantIface: name + "Variant",
		MarkerMethod: "is" + name + "Variant",
		Branches:     uBranches,
	}
	if useVariantIface {
		tagByType := make(map[string]string)
		if s.Discriminator != nil && len(s.Discriminator.Mapping) > 0 {
			iu.DiscriminatorProp = s.Discriminator.PropertyName
			for _, tag := range sortedKeys(s.Discriminator.Mapping) {
				tName := refName(s.Discriminator.Mapping[tag])
				tagByType[tName] = tag
				iu.DiscriminatorCases = append(iu.DiscriminatorCases, discriminatorCase{
					Tag:      tag,
					TypeName: tName,
				})
			}
		}
		for _, b := range branches {
			if b.Ref != "" && !e.isFileSchemaRef(b) {
				vName := refName(b.Ref)
				iu.Variants = append(iu.Variants, variantTagView{
					TypeName: vName,
					Tag:      tagByType[vName],
				})
				continue
			}
			dv := e.allocDefinedVariant(name, b)
			iu.DefinedTypes = append(iu.DefinedTypes, dv)
			iu.Variants = append(iu.Variants, variantTagView{
				TypeName: dv.TypeName,
				Tag:      "",
			})
		}
		if iu.DiscriminatorProp == "" && len(objVariants) > 0 {
			iu.OverlapCases = e.buildOverlapCases(objVariants)
		}
	}
	e.inlineByKey[key] = iu
	e.inlineOrder = append(e.inlineOrder, iu)
	return name
}

func (e *emitter) pickInlineUnionName(propHint string, allRefs bool, parts []string) string {
	var base string
	switch {
	case allRefs && propHint != "":
		base = toExportedIdent(propHint) + "Union"
	case len(parts) == 2:
		base = parts[0] + "Or" + parts[1]
	case len(parts) > 2:
		base = parts[0] + "Or" + parts[1] + "Union"
	default:
		base = parts[0] + "Union"
	}
	cand := base
	for n := 2; e.usedNames[cand]; n++ {
		cand = fmt.Sprintf("%s%d", base, n)
	}
	e.usedNames[cand] = true
	return cand
}

func (e *emitter) branchSignature(s *openapi.Schema) string {
	if e.isFileSchemaRef(s) {
		return "file:InputFile"
	}
	if s.Ref != "" {
		return "ref:" + refName(s.Ref)
	}
	if s.Type == "array" {
		return "arr:" + e.branchSignature(s.Items)
	}
	return "prim:" + s.Type
}
