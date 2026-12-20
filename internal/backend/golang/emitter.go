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
	schemaGoNames      map[string]string
	schemaRawByGo      map[string]string
	reqValueRefs       map[string]map[string]bool
	usesRawJSON        bool
	usesFileType       bool
	usesTime           bool
	usesDate           bool
	dateTypeName       string
	usesBytes          bool
	usesUUID           bool
	needsNetURL        bool
	hasIntParam        bool
	hasFloatParam      bool
	hasBoolParam       bool
	hasTimeParam       bool
	hasDateParam       bool
	hasBytesParam      bool
	hasRespInt         bool
	hasRespFloat       bool
	hasRespBool        bool
	hasRespTime        bool
	hasRespDate        bool
	hasRespBytes       bool
	hasRespHeaders     bool
	hasTypedErrors     bool
	usesBuiltinProblem bool
	problemTypeName    string
	hasFormBody        bool
	hasFormInt         bool
	hasFormFloat       bool
	hasFormBool        bool
	hasFormTime        bool
	hasFormDate        bool
	hasFormBytes       bool
	hasFormJSON        bool
	hasTextBody        bool
	hasTextResp        bool
	hasServerStrings   bool
	hasMultipartInt    bool
	hasMultipartFloat  bool
	hasMultipartBool   bool
	hasMultipartTime   bool
	hasMultipartDate   bool
	hasMultipartBytes  bool
	hasSSE             bool
	hasNDJSON          bool
	hasJSONSeq         bool
	hasBinaryResp      bool
	hasBearerAuth      bool
}

func newEmitter(doc *openapi.Document, opts Options) *emitter {
	e := &emitter{
		doc:           doc,
		opts:          opts,
		inlineByKey:   make(map[string]*inlineUnionView),
		usedNames:     make(map[string]bool),
		schemaGoNames: make(map[string]string),
		schemaRawByGo: make(map[string]string),
		reqValueRefs:  make(map[string]map[string]bool),
	}
	if doc.Components != nil {
		names := sortedKeys(doc.Components.Schemas)
		for _, raw := range names {
			if isValidSchemaGoIdent(raw) && toExportedIdent(raw) == raw {
				e.schemaGoNames[raw] = raw
				e.schemaRawByGo[raw] = raw
				e.usedNames[raw] = true
			}
		}
		for _, raw := range names {
			if _, ok := e.schemaGoNames[raw]; ok {
				continue
			}
			base := toExportedIdent(raw)
			if !isValidSchemaGoIdent(base) {
				base += "Schema"
			}
			goName := e.uniqueTypeName(base)
			e.schemaGoNames[raw] = goName
			e.schemaRawByGo[goName] = raw
		}
	}
	e.buildRequiredStructGraph()
	return e
}

func (e *emitter) goTypeName(raw string) string {
	if name, ok := e.schemaGoNames[raw]; ok {
		return name
	}
	return raw
}

func (e *emitter) schemaByGoName(goName string) *openapi.Schema {
	if e.doc.Components == nil {
		return nil
	}
	if raw, ok := e.schemaRawByGo[goName]; ok {
		return e.doc.Components.Schemas[raw]
	}
	return e.doc.Components.Schemas[goName]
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
		if vs := e.schemaByGoName(vName); vs != nil {
			known = orderedKeys(vs)
			req = vs.Required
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
	capHint := max(len(pathParams), len(opParams))
	out := make([]openapi.Parameter, 0, capHint)
	idxByKey := make(map[string]int, capHint)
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

func (e *emitter) requestBodyInfo(op *openapi.Operation) (schema *openapi.Schema, kind string) {
	if op.RequestBody == nil {
		return nil, ""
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
			return resolve(mt.Schema), "json"
		}
	}
	if mt := e.lookupMediaType(op.RequestBody.Content, "application/x-www-form-urlencoded"); mt != nil && mt.Schema != nil {
		return resolve(mt.Schema), "form"
	}
	if mt := e.lookupMediaType(op.RequestBody.Content, "text/plain"); mt != nil {
		return resolve(mt.Schema), "text"
	}
	return nil, ""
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

func (e *emitter) schemaHasFile(s *openapi.Schema, visited map[*openapi.Schema]bool) bool {
	if s == nil {
		return false
	}
	if s.XKind == "file" || s.Format == "binary" {
		return true
	}
	if visited == nil {
		visited = make(map[*openapi.Schema]bool)
	}
	if visited[s] {
		return false
	}
	visited[s] = true
	if s.Ref != "" && e.doc.Components != nil {
		if target := e.doc.Components.Schemas[refName(s.Ref)]; target != nil {
			return e.schemaHasFile(target, visited)
		}
	}
	if e.schemaHasFile(s.Items, visited) || e.schemaHasFile(s.AdditionalProperties, visited) {
		return true
	}
	for _, prop := range s.Properties {
		if e.schemaHasFile(prop, visited) {
			return true
		}
	}
	for _, sub := range s.AllOf {
		if e.schemaHasFile(sub, visited) {
			return true
		}
	}
	for _, sub := range unionBranches(s) {
		if e.schemaHasFile(sub, visited) {
			return true
		}
	}
	return false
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
	if s.Type == "string" {
		switch s.Format {
		case "date-time":
			return "prim:time.Time"
		case "date":
			return "prim:Date"
		case "byte":
			return "prim:[]byte"
		}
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
