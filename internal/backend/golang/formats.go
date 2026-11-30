package golang

import (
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
