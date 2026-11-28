package golang

import (
	"fmt"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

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

type emitter struct {
	doc                *openapi.Document
	opts               Options
	inlineByKey        map[string]*inlineUnionView
	inlineOrder        []*inlineUnionView
	extraStructs       []structView
	usedNames          map[string]bool
	reqValueRefs       map[string]map[string]bool
	usesRawJSON        bool
	usesTime           bool
	needsNetURL        bool
	hasIntParam        bool
	hasFloatParam      bool
	hasBoolParam       bool
	hasTimeParam       bool
	hasRespInt         bool
	hasRespFloat       bool
	hasRespBool        bool
	hasRespTime        bool
	hasRespHeaders     bool
	hasTypedErrors     bool
	usesBuiltinProblem bool
	problemTypeName    string
	hasFormBody        bool
	hasFormInt         bool
	hasFormFloat       bool
	hasFormBool        bool
	hasFormTime        bool
	hasFormJSON        bool
	hasServerStrings   bool
	hasMultipartInt    bool
	hasMultipartFloat  bool
	hasMultipartBool   bool
	hasSSE             bool
	hasNDJSON          bool
	hasJSONSeq         bool
	hasBinaryResp      bool
	hasBearerAuth      bool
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

func (e *emitter) uniqueTypeName(base string) string {
	cand := base
	for n := 2; e.usedNames[cand]; n++ {
		cand = fmt.Sprintf("%s%d", base, n)
	}
	e.usedNames[cand] = true
	return cand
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

func (e *emitter) isNamedEnumSchema(s *openapi.Schema) bool {
	return s != nil && len(s.Enum) > 0 && len(s.Properties) == 0 && len(s.AllOf) == 0 && len(unionBranches(s)) == 0
}

func (e *emitter) buildParamView(p openapi.Parameter, seenFields map[string]int) (paramView, fieldView, bool) {
	if p.In != "path" && p.In != "query" && p.In != "header" && p.In != "cookie" {
		return paramView{}, fieldView{}, false
	}
	raw := p.Schema
	if raw != nil {
		if clean, _ := splitNullBranches(raw); len(clean) == 1 {
			raw = clean[0]
		}
	}
	isSlice := false
	if raw != nil {
		resolved := raw
		if resolved.Ref != "" && e.doc.Components != nil {
			if target := e.doc.Components.Schemas[refName(resolved.Ref)]; target != nil {
				resolved = target
			}
		}
		if resolved.Type == "array" {
			isSlice = true
			raw = resolved.Items
		}
	}

	elem := raw
	customElem := ""
	if elem != nil && elem.Ref != "" && e.doc.Components != nil {
		tName := refName(elem.Ref)
		if target := e.doc.Components.Schemas[tName]; target != nil {
			if e.isNamedEnumSchema(target) {
				customElem = tName
			}
			elem = target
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
		case "string":
			if elem.Format == "date-time" {
				scalar = "time.Time"
				e.usesTime = true
			}
		}
	}
	elemType := scalar
	if customElem != "" && (scalar == "string" || scalar == "int64") {
		elemType = customElem
	}

	explodeFalse := false
	delimiter := ","
	if isSlice {
		switch p.Style {
		case "spaceDelimited":
			delimiter = " "
			if p.Explode == nil || !*p.Explode {
				explodeFalse = true
			}
		case "pipeDelimited":
			delimiter = "|"
			if p.Explode == nil || !*p.Explode {
				explodeFalse = true
			}
		default:
			if p.Explode != nil && !*p.Explode {
				explodeFalse = true
			}
		}
		if explodeFalse {
			e.hasServerStrings = true
		}
	}

	req := (p.Required || p.In == "path") && !isNullableSchema(p.Schema)
	goType := elemType
	switch {
	case isSlice:
		goType = "[]" + elemType
	case !req:
		goType = "*" + elemType
	}

	goName := uniqueFieldName(toExportedIdent(p.Name), seenFields)
	pv := paramView{
		WireName:     p.Name,
		GoName:       goName,
		ScalarType:   scalar,
		ElemType:     elemType,
		GoType:       goType,
		Required:     req,
		IsSlice:      isSlice,
		ExplodeFalse: explodeFalse,
		Delimiter:    delimiter,
	}
	fv := fieldView{
		Name:    goName,
		Type:    goType,
		JSONTag: "-",
	}
	return pv, fv, true
}

func (e *emitter) buildResponseHeaderView(name string, h *openapi.Header, seenFields map[string]int) (paramView, bool) {
	if h == nil {
		return paramView{}, false
	}
	pv, _, ok := e.buildParamView(openapi.Parameter{
		Name:     name,
		In:       "header",
		Required: h.Required,
		Style:    h.Style,
		Explode:  h.Explode,
		Schema:   h.Schema,
	}, seenFields)
	if !ok {
		return paramView{}, false
	}
	e.hasRespHeaders = true
	switch pv.ScalarType {
	case "int64":
		e.hasRespInt = true
	case "float64":
		e.hasRespFloat = true
	case "bool":
		e.hasRespBool = true
	case "time.Time":
		e.hasRespTime = true
		e.usesTime = true
	}
	return pv, true
}

func baseMediaType(ct string) string {
	b, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(ct)), ";")
	return strings.TrimSpace(b)
}

func (e *emitter) derefMediaType(mt *openapi.MediaType) *openapi.MediaType {
	if mt == nil {
		return nil
	}
	if strings.HasPrefix(mt.Ref, "#/components/mediaTypes/") && e.doc != nil && e.doc.Components != nil {
		name := strings.TrimPrefix(mt.Ref, "#/components/mediaTypes/")
		if target := e.doc.Components.MediaTypes[name]; target != nil {
			return target
		}
	}
	return mt
}

func (e *emitter) lookupMediaType(content map[string]*openapi.MediaType, target string) *openapi.MediaType {
	if mt := e.derefMediaType(content[target]); mt != nil {
		return mt
	}
	for _, ct := range sortedKeys(content) {
		if baseMediaType(ct) == target {
			if mt := e.derefMediaType(content[ct]); mt != nil {
				return mt
			}
		}
	}
	return nil
}

func (e *emitter) requestBodyInfo(op *openapi.Operation) (schema *openapi.Schema, isForm bool) {
	if op.RequestBody == nil {
		return nil, false
	}
	resolve := func(s *openapi.Schema) *openapi.Schema {
		if s != nil && s.Ref != "" && e.doc.Components != nil {
			if target := e.doc.Components.Schemas[refName(s.Ref)]; target != nil {
				return target
			}
		}
		return s
	}
	for _, ct := range []string{"application/json", "multipart/form-data"} {
		if mt := e.lookupMediaType(op.RequestBody.Content, ct); mt != nil && mt.Schema != nil {
			return resolve(mt.Schema), false
		}
	}
	if mt := e.lookupMediaType(op.RequestBody.Content, "application/x-www-form-urlencoded"); mt != nil && mt.Schema != nil {
		return resolve(mt.Schema), true
	}
	return nil, false
}

func (e *emitter) requestBodySchema(op *openapi.Operation) *openapi.Schema {
	s, _ := e.requestBodyInfo(op)
	return s
}

func isBinaryMediaType(ct string, mt *openapi.MediaType) bool {
	base := baseMediaType(ct)
	if base == "application/octet-stream" || base == "application/pdf" ||
		strings.HasPrefix(base, "image/") ||
		strings.HasPrefix(base, "audio/") ||
		strings.HasPrefix(base, "video/") {
		return true
	}
	if mt != nil && mt.Schema != nil && (mt.Schema.Format == "binary" || mt.Schema.XKind == "file") {
		return true
	}
	return false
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
	if s.Type == "string" && s.Format == "date-time" {
		return "prim:time.Time"
	}
	return "prim:" + s.Type
}

func stripTypeModifiers(goType string) string {
	for {
		if rest, ok := strings.CutPrefix(goType, "*"); ok {
			goType = rest
			continue
		}
		if rest, ok := strings.CutPrefix(goType, "[]"); ok {
			goType = rest
			continue
		}
		if rest, ok := strings.CutPrefix(goType, "map[string]"); ok {
			goType = rest
			continue
		}
		return goType
	}
}

func cutJSONTag(tag string) (string, bool) {
	name, rest, hasComma := strings.Cut(tag, ",")
	if !hasComma {
		return name, false
	}
	return name, strings.Contains(rest, "omitzero") || strings.Contains(rest, "omitempty")
}

func writeLine(b *strings.Builder, s string) {
	b.WriteString(s)
	b.WriteByte('\n')
}
