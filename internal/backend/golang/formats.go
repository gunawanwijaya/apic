package golang

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func (e *emitter) allocDateType() string {
	if e.dateTypeName != "" {
		return e.dateTypeName
	}
	e.dateTypeName = e.uniqueTypeName("Date")
	e.usesDate = true
	e.usesTime = true
	return e.dateTypeName
}

func (e *emitter) isDateType(goType string) bool {
	return e.dateTypeName != "" && goType == e.dateTypeName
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
				customElem = e.goTypeName(tName)
			}
			elem = target
		}
	}

	scalar := "string"
	isBytes := false
	isDate := false
	if elem != nil {
		switch elem.Type {
		case "integer":
			scalar = "int64"
		case "number":
			scalar = "float64"
		case "boolean":
			scalar = "bool"
		case "string":
			switch elem.Format {
			case "date-time":
				scalar = "time.Time"
				e.usesTime = true
			case "date":
				scalar = e.allocDateType()
				isDate = true
			case "byte":
				scalar = "[]byte"
				isBytes = true
				e.usesBytes = true
			case "uuid":
				e.usesUUID = true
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
	case isBytes:
		goType = "[]byte"
	case !req:
		goType = "*" + elemType
	}

	var defExpr string
	if !req && !isSlice && p.Schema != nil {
		if expr, ok := e.defaultLiteralExpr(elemType, p.Schema); ok {
			defExpr = expr
		}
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
		IsBytes:      isBytes,
		IsDate:       isDate,
		ExplodeFalse: explodeFalse,
		Delimiter:    delimiter,
		DefaultExpr:  defExpr,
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
	switch {
	case pv.IsBytes:
		e.hasRespBytes = true
		e.usesBytes = true
	case pv.IsDate:
		e.hasRespDate = true
		e.usesDate = true
		e.usesTime = true
	case pv.ScalarType == "int64":
		e.hasRespInt = true
	case pv.ScalarType == "float64":
		e.hasRespFloat = true
	case pv.ScalarType == "bool":
		e.hasRespBool = true
	case pv.ScalarType == "time.Time":
		e.hasRespTime = true
		e.usesTime = true
	}
	return pv, true
}

func (e *emitter) defaultGetterForField(fieldName, fieldType string, s *openapi.Schema) (defaultGetterView, bool) {
	if s == nil {
		return defaultGetterView{}, false
	}
	if fieldType == "[]byte" {
		expr, ok := e.defaultLiteralExpr("[]byte", s)
		if !ok {
			return defaultGetterView{}, false
		}
		return defaultGetterView{
			MethodName:  fieldName + "OrDefault",
			FieldName:   fieldName,
			ReturnType:  "[]byte",
			DefaultExpr: expr,
			IsBytes:     true,
		}, true
	}
	inner, isPtr := strings.CutPrefix(fieldType, "*")
	if !isPtr {
		return defaultGetterView{}, false
	}
	expr, ok := e.defaultLiteralExpr(inner, s)
	if !ok {
		return defaultGetterView{}, false
	}
	return defaultGetterView{
		MethodName:  fieldName + "OrDefault",
		FieldName:   fieldName,
		ReturnType:  inner,
		DefaultExpr: expr,
	}, true
}

func (e *emitter) defaultLiteralExpr(goType string, s *openapi.Schema) (string, bool) {
	if s == nil {
		return "", false
	}
	raw := s.Default
	if raw == nil && s.Ref != "" && e.doc != nil && e.doc.Components != nil {
		if target := e.doc.Components.Schemas[refName(s.Ref)]; target != nil {
			raw = target.Default
		}
	}
	if raw == nil {
		return "", false
	}

	switch {
	case goType == "string":
		str, ok := raw.(string)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%q", str), true
	case goType == "int64":
		iv, ok := toInt64Default(raw)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("int64(%d)", iv), true
	case goType == "float64":
		fv, ok := toFloat64Default(raw)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("float64(%s)", strconv.FormatFloat(fv, 'g', -1, 64)), true
	case goType == "bool":
		bv, ok := raw.(bool)
		if !ok {
			return "", false
		}
		return strconv.FormatBool(bv), true
	case goType == "[]byte":
		str, ok := raw.(string)
		if !ok {
			return "", false
		}
		decoded, err := base64.StdEncoding.DecodeString(str)
		if err != nil {
			return "", false
		}
		return fmt.Sprintf("[]byte(%q)", string(decoded)), true
	case e.isDateType(goType):
		str, ok := raw.(string)
		if !ok {
			return "", false
		}
		t, err := time.Parse(time.DateOnly, str)
		if err != nil {
			return "", false
		}
		e.usesTime = true
		return fmt.Sprintf("%s{Time: time.Date(%d, %d, %d, 0, 0, 0, 0, time.UTC)}", goType, t.Year(), int(t.Month()), t.Day()), true
	case goType == "time.Time":
		str, ok := raw.(string)
		if !ok {
			return "", false
		}
		t, err := time.Parse(time.RFC3339Nano, str)
		if err != nil {
			return "", false
		}
		t = t.UTC()
		e.usesTime = true
		return fmt.Sprintf("time.Date(%d, %d, %d, %d, %d, %d, %d, time.UTC)", t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond()), true
	}

	if scalar, ok := e.enumScalarType(goType); ok {
		if scalar == "int64" {
			iv, ok := toInt64Default(raw)
			if !ok {
				return "", false
			}
			return fmt.Sprintf("%s(%d)", goType, iv), true
		}
		str, ok := raw.(string)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s(%q)", goType, str), true
	}
	return "", false
}

func toInt64Default(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		if float64(int64(n)) == n {
			return int64(n), true
		}
	case json.Number:
		if iv, err := n.Int64(); err == nil {
			return iv, true
		}
	}
	return 0, false
}

func toFloat64Default(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	case int:
		return float64(n), true
	case json.Number:
		if fv, err := n.Float64(); err == nil {
			return fv, true
		}
	}
	return 0, false
}
