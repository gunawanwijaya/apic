package golang

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func (e *emitter) allocProblemDetailsType() string {
	if e.problemTypeName != "" {
		return e.problemTypeName
	}
	e.problemTypeName = e.uniqueTypeName("ProblemDetails")
	e.usesBuiltinProblem = true
	return e.problemTypeName
}

func (e *emitter) lookupErrorMediaType(content map[string]*openapi.MediaType) (string, *openapi.MediaType) {
	if len(content) == 0 {
		return "", nil
	}
	if mt := e.lookupMediaType(content, "application/problem+json"); mt != nil {
		return "application/problem+json", mt
	}
	if mt := e.lookupMediaType(content, "application/json"); mt != nil {
		return "application/json", mt
	}
	for _, ct := range sortedKeys(content) {
		bm := baseMediaType(ct)
		if strings.HasSuffix(bm, "+json") {
			if mt := e.derefMediaType(content[ct]); mt != nil {
				return bm, mt
			}
		}
	}
	return "", nil
}

func isEmptyErrorSchema(s *openapi.Schema) bool {
	if s == nil {
		return true
	}
	return s.BoolSchema == nil &&
		s.Ref == "" &&
		s.Type == "" &&
		len(s.Properties) == 0 &&
		len(s.AllOf) == 0 &&
		len(s.OneOf) == 0 &&
		len(s.AnyOf) == 0 &&
		s.AdditionalProperties == nil &&
		len(s.Enum) == 0 &&
		s.Const == nil
}

func (e *emitter) resolveErrorSchemaType(goName, codeLabel, ct string, s *openapi.Schema) (string, bool) {
	isProblem := ct == "application/problem+json"
	if isEmptyErrorSchema(s) {
		if isProblem {
			return e.allocProblemDetailsType(), true
		}
		return "", false
	}
	if s.Ref == "" && (len(s.Properties) > 0 || len(s.AllOf) > 0) {
		tName := e.uniqueTypeName(goName + codeLabel + "Error")
		st := e.buildStructView(tName, s, false)
		e.extraStructs = append(e.extraStructs, st)
		return tName, true
	}
	goT := e.valueGoType(goName+codeLabel+"Error", s)
	if goT == "json.RawMessage" && isProblem {
		return e.allocProblemDetailsType(), true
	}
	return goT, true
}

func (e *emitter) buildMethodErrors(goName string, op *openapi.Operation) (exact []errorCaseView, ranges []errorCaseView, def *errorCaseView) {
	if e.doc.XEnvelope != nil || len(op.Responses) == 0 {
		return nil, nil, nil
	}

	for _, rawCode := range sortedKeys(op.Responses) {
		resp := op.Responses[rawCode]
		if resp == nil {
			continue
		}
		code := strings.TrimSpace(rawCode)
		if len(code) == 3 && code[0] == '2' {
			continue
		}

		ct, mt := e.lookupErrorMediaType(resp.Content)
		if mt == nil {
			continue
		}

		switch {
		case strings.EqualFold(code, "default"):
			goT, ok := e.resolveErrorSchemaType(goName, "Default", ct, mt.Schema)
			if !ok {
				continue
			}
			e.hasTypedErrors = true
			def = &errorCaseView{
				IsDefault:   true,
				GoType:      goT,
				ContentType: ct,
			}
		case len(code) == 3 && strings.EqualFold(code[1:], "XX"):
			cls := int(code[0] - '0')
			if cls != 4 && cls != 5 {
				continue
			}
			label := strings.ToUpper(code)
			goT, ok := e.resolveErrorSchemaType(goName, label, ct, mt.Schema)
			if !ok {
				continue
			}
			e.hasTypedErrors = true
			ranges = append(ranges, errorCaseView{
				RangeClass:  cls,
				GoType:      goT,
				ContentType: ct,
			})
		case len(code) == 3:
			num, err := strconv.Atoi(code)
			if err != nil || num < 300 || num > 599 {
				continue
			}
			goT, ok := e.resolveErrorSchemaType(goName, code, ct, mt.Schema)
			if !ok {
				continue
			}
			e.hasTypedErrors = true
			exact = append(exact, errorCaseView{
				StatusCode:  num,
				GoType:      goT,
				ContentType: ct,
			})
		}
	}

	sort.Slice(exact, func(i, j int) bool { return exact[i].StatusCode < exact[j].StatusCode })
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].RangeClass < ranges[j].RangeClass })
	return exact, ranges, def
}

func dedupErrorDecoders(methods []methodView) []errorDecoderView {
	byKey := make(map[string]string)
	var decoders []errorDecoderView
	for i := range methods {
		m := &methods[i]
		if !m.HasTypedErrors() {
			continue
		}
		var kb strings.Builder
		for _, ec := range m.ExactErrors {
			fmt.Fprintf(&kb, "e:%d=%s;", ec.StatusCode, ec.GoType)
		}
		for _, rc := range m.RangeErrors {
			fmt.Fprintf(&kb, "r:%d=%s;", rc.RangeClass, rc.GoType)
		}
		if m.DefaultError != nil {
			fmt.Fprintf(&kb, "d:%s;", m.DefaultError.GoType)
		}
		key := kb.String()
		if fn, ok := byKey[key]; ok {
			m.ErrorDecoderFunc = fn
			continue
		}
		fn := fmt.Sprintf("_apicErrDec%d", len(decoders)+1)
		byKey[key] = fn
		m.ErrorDecoderFunc = fn
		decoders = append(decoders, errorDecoderView{
			FuncName:     fn,
			ExactErrors:  m.ExactErrors,
			RangeErrors:  m.RangeErrors,
			DefaultError: m.DefaultError,
		})
	}
	return decoders
}
