package golang

import (
	"fmt"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func (e *emitter) enumScalarType(typeName string) (string, bool) {
	ts := e.schemaByGoName(typeName)
	if !e.isNamedEnumSchema(ts) {
		return "", false
	}
	if ts.Type == "integer" {
		return "int64", true
	}
	return "string", true
}

func (e *emitter) buildFormBodyCode(m *methodView) {
	var bodyFields []fieldView
	for _, f := range m.RequestFields {
		if f.JSONTag == "-" {
			continue
		}
		bodyFields = append(bodyFields, f)
	}
	e.hasFormBody = true
	e.needsNetURL = true

	var enc, dec strings.Builder
	writeLine(&enc, "\tv := make(url.Values)")
	for _, f := range bodyFields {
		wireName, _ := cutJSONTag(f.JSONTag)
		e.emitFormEncodeField(&enc, "v", "r."+f.Name, wireName, f.Type, "\t")
	}
	writeLine(&enc, "\treturn v")
	m.EncodeFormBody = strings.TrimRight(enc.String(), "\n")

	for _, f := range bodyFields {
		wireName, _ := cutJSONTag(f.JSONTag)
		e.emitFormDecodeField(&dec, "v", "r."+f.Name, wireName, f.Type, "\t")
	}
	writeLine(&dec, "\treturn nil")
	m.DecodeFormBody = strings.TrimRight(dec.String(), "\n")
}

func (e *emitter) buildQueryStringBinding(
	p openapi.Parameter,
	s *openapi.Schema,
	seenFields map[string]int,
) (qsView *queryStringView, reqField *fieldView, expandedParams []paramView, expandedFields []fieldView) {
	if s == nil {
		return nil, nil, nil, nil
	}
	e.needsNetURL = true

	// Case 1: $ref to a component object schema -> typed struct field on Request
	if s.Ref != "" && e.doc != nil && e.doc.Components != nil {
		targetRaw := refName(s.Ref)
		target := e.doc.Components.Schemas[targetRaw]
		if target != nil && len(unionBranches(target)) == 0 && !e.isNamedEnumSchema(target) && target.XKind != "file" {
			targetGo := e.goTypeName(targetRaw)
			structFields := e.buildBodyFields(targetGo, target, make(map[string]int))
			if len(structFields) > 0 {
				goName := uniqueFieldName(toExportedIdent(p.Name), seenFields)
				goType := targetGo
				if !p.Required {
					goType = "*" + targetGo
				}
				var enc, dec strings.Builder
				if p.Required {
					for _, f := range structFields {
						wName, _ := cutJSONTag(f.JSONTag)
						e.emitFormEncodeField(&enc, "q", "req."+goName+"."+f.Name, wName, f.Type, "\t")
					}
					for _, f := range structFields {
						wName, _ := cutJSONTag(f.JSONTag)
						e.emitFormDecodeField(&dec, "q", "req."+goName+"."+f.Name, wName, f.Type, "\t\t")
					}
				} else {
					writeLine(&enc, fmt.Sprintf("\tif req.%s != nil {", goName))
					for _, f := range structFields {
						wName, _ := cutJSONTag(f.JSONTag)
						e.emitFormEncodeField(&enc, "q", "req."+goName+"."+f.Name, wName, f.Type, "\t\t")
					}
					writeLine(&enc, "\t}")

					writeLine(&dec, "\t\tif len(q) > 0 {")
					writeLine(&dec, fmt.Sprintf("\t\t\tvar qsVal %s", targetGo))
					for _, f := range structFields {
						wName, _ := cutJSONTag(f.JSONTag)
						e.emitFormDecodeField(&dec, "q", "qsVal."+f.Name, wName, f.Type, "\t\t\t")
					}
					writeLine(&dec, fmt.Sprintf("\t\t\treq.%s = &qsVal", goName))
					writeLine(&dec, "\t\t}")
				}

				qsView = &queryStringView{
					FieldName:  goName,
					GoType:     goType,
					Required:   p.Required,
					EncodeBody: strings.TrimRight(enc.String(), "\n"),
					DecodeBody: strings.TrimRight(dec.String(), "\n"),
				}
				reqField = &fieldView{
					Name:    goName,
					Type:    goType,
					JSONTag: "-",
				}
				return qsView, reqField, nil, nil
			}
		}
	}

	// Case 2: inline object schema with declared properties -> expand directly as query params
	if len(s.Properties) > 0 {
		reqSet := toSet(s.Required)
		for _, propName := range orderedKeys(s) {
			propSchema := s.Properties[propName]
			subP := openapi.Parameter{
				Name:     propName,
				In:       "query",
				Required: p.Required && reqSet[propName],
				Schema:   propSchema,
			}
			if pv, fv, ok := e.buildParamView(subP, seenFields); ok {
				expandedParams = append(expandedParams, pv)
				expandedFields = append(expandedFields, fv)
			}
		}
		return nil, nil, expandedParams, expandedFields
	}

	// Case 3: free-form object / map[string]string
	goName := uniqueFieldName(toExportedIdent(p.Name), seenFields)
	var enc, dec strings.Builder
	writeLine(&enc, fmt.Sprintf("\tfor k, v := range req.%s {", goName))
	writeLine(&enc, "\t\tq.Set(k, v)")
	writeLine(&enc, "\t}")

	writeLine(&dec, "\t\tif len(q) > 0 {")
	writeLine(&dec, fmt.Sprintf("\t\t\treq.%s = make(map[string]string, len(q))", goName))
	writeLine(&dec, "\t\t\tfor k := range q {")
	writeLine(&dec, fmt.Sprintf("\t\t\t\treq.%s[k] = q.Get(k)", goName))
	writeLine(&dec, "\t\t\t}")
	writeLine(&dec, "\t\t}")
	qsView = &queryStringView{
		FieldName:  goName,
		GoType:     "map[string]string",
		Required:   p.Required,
		EncodeBody: strings.TrimRight(enc.String(), "\n"),
		DecodeBody: strings.TrimRight(dec.String(), "\n"),
	}
	reqField = &fieldView{
		Name:    goName,
		Type:    "map[string]string",
		JSONTag: "-",
	}
	return qsView, reqField, nil, nil
}

func (e *emitter) formOptFormatFunc(goType string) (string, bool) {
	switch goType {
	case "int64":
		e.hasFormInt = true
		return "_fmtInt64", true
	case "float64":
		e.hasFormFloat = true
		return "_fmtFloat64", true
	case "bool":
		e.hasFormBool = true
		return "strconv.FormatBool", true
	case "time.Time":
		e.hasFormTime = true
		e.usesTime = true
		return "_fmtTime", true
	}
	if e.isDateType(goType) {
		e.hasFormDate = true
		e.usesDate = true
		e.usesTime = true
		return "_fmtDate", true
	}
	return "", false
}

func (e *emitter) emitFormEncodeField(b *strings.Builder, valuesVar, fieldExpr, wireName, goType, indent string) {
	if goType == "[]byte" {
		e.hasFormBytes = true
		e.usesBytes = true
		writeLine(b, fmt.Sprintf("%sif len(%s) > 0 {", indent, fieldExpr))
		writeLine(b, fmt.Sprintf("%s\t%s.Set(%q, base64.StdEncoding.EncodeToString(%s))", indent, valuesVar, wireName, fieldExpr))
		writeLine(b, indent+"}")
		return
	}

	if goType == "map[string]string" {
		writeLine(b, fmt.Sprintf("%sfor k, val := range %s {", indent, fieldExpr))
		writeLine(b, fmt.Sprintf("%s\t%s.Set(%q+k+\"]\", val)", indent, valuesVar, wireName+"["))
		writeLine(b, indent+"}")
		return
	}

	if elemType, isSlice := strings.CutPrefix(goType, "[]"); isSlice {
		if elemType == "string" {
			writeLine(b, fmt.Sprintf("%s_qAddStrs(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
			return
		}
		if sc, ok := e.enumScalarType(elemType); ok && sc == "string" {
			writeLine(b, fmt.Sprintf("%s_qAddStrs(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
			return
		}
		if fmtExpr, ok := e.formFormatScalar("item", elemType); ok {
			writeLine(b, fmt.Sprintf("%sfor _, item := range %s {", indent, fieldExpr))
			writeLine(b, fmt.Sprintf("%s\t%s.Add(%q, %s)", indent, valuesVar, wireName, fmtExpr))
			writeLine(b, indent+"}")
			return
		}
		e.hasFormJSON = true
		writeLine(b, fmt.Sprintf("%s_qSliceJSON(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
		return
	}

	if innerType, isPtr := strings.CutPrefix(goType, "*"); isPtr {
		if innerType == "string" {
			writeLine(b, fmt.Sprintf("%s_qOptStr(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
			return
		}
		if sc, ok := e.enumScalarType(innerType); ok && sc == "string" {
			writeLine(b, fmt.Sprintf("%s_qOptStr(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
			return
		}
		if fn, ok := e.formOptFormatFunc(innerType); ok {
			writeLine(b, fmt.Sprintf("%s_qOpt(%s, %q, %s, %s)", indent, valuesVar, wireName, fieldExpr, fn))
			return
		}
		if fmtExpr, ok := e.formFormatScalar("*"+fieldExpr, innerType); ok {
			writeLine(b, fmt.Sprintf("%sif %s != nil {", indent, fieldExpr))
			writeLine(b, fmt.Sprintf("%s\t%s.Set(%q, %s)", indent, valuesVar, wireName, fmtExpr))
			writeLine(b, indent+"}")
			return
		}
		e.hasFormJSON = true
		writeLine(b, fmt.Sprintf("%s_qOptJSON(%s, %q, %s)", indent, valuesVar, wireName, fieldExpr))
		return
	}

	if fmtExpr, ok := e.formFormatScalar(fieldExpr, goType); ok {
		writeLine(b, fmt.Sprintf("%s%s.Set(%q, %s)", indent, valuesVar, wireName, fmtExpr))
		return
	}
	e.hasFormJSON = true
	if strings.HasPrefix(goType, "map[") {
		writeLine(b, fmt.Sprintf("%sif len(%s) > 0 {", indent, fieldExpr))
		writeLine(b, fmt.Sprintf("%s\tif raw, err := json.Marshal(%s); err == nil {", indent, fieldExpr))
		writeLine(b, fmt.Sprintf("%s\t\t%s.Set(%q, string(raw))", indent, valuesVar, wireName))
		writeLine(b, indent+"\t}")
		writeLine(b, indent+"}")
		return
	}
	writeLine(b, fmt.Sprintf("%sif raw, err := json.Marshal(%s); err == nil {", indent, fieldExpr))
	writeLine(b, fmt.Sprintf("%s\t%s.Set(%q, string(raw))", indent, valuesVar, wireName))
	writeLine(b, indent+"}")
}

func (e *emitter) emitFormDecodeField(b *strings.Builder, valuesVar, fieldExpr, wireName, goType, indent string) {
	if goType == "[]byte" {
		e.hasFormBytes = true
		e.usesBytes = true
		writeLine(b, fmt.Sprintf("%sif %s.Has(%q) {", indent, valuesVar, wireName))
		writeLine(b, fmt.Sprintf("%s\trawV, err := _parseBase64(%s.Get(%q))", indent, valuesVar, wireName))
		writeLine(b, indent+"\tif err != nil {")
		writeLine(b, fmt.Sprintf("%s\t\treturn fmt.Errorf(%q, err)", indent, "invalid form field "+wireName+": %w"))
		writeLine(b, indent+"\t}")
		writeLine(b, fmt.Sprintf("%s\t%s = rawV", indent, fieldExpr))
		writeLine(b, indent+"}")
		return
	}

	if goType == "map[string]string" {
		e.hasServerStrings = true
		writeLine(b, fmt.Sprintf("%sfor k, vals := range %s {", indent, valuesVar))
		writeLine(b, fmt.Sprintf("%s\tif rest, ok := strings.CutPrefix(k, %q); ok && strings.HasSuffix(rest, \"]\") && len(vals) > 0 {", indent, wireName+"["))
		writeLine(b, fmt.Sprintf("%s\t\tif %s == nil {", indent, fieldExpr))
		writeLine(b, fmt.Sprintf("%s\t\t\t%s = make(map[string]string)", indent, fieldExpr))
		writeLine(b, indent+"\t\t}")
		writeLine(b, fmt.Sprintf("%s\t\t%s[rest[:len(rest)-1]] = vals[0]", indent, fieldExpr))
		writeLine(b, indent+"\t}")
		writeLine(b, indent+"}")
		return
	}

	if elemType, isSlice := strings.CutPrefix(goType, "[]"); isSlice {
		if helper, scalar, ok := e.formParseScalar(elemType); ok {
			writeLine(b, fmt.Sprintf("%sfor _, raw := range %s[%q] {", indent, valuesVar, wireName))
			if helper == "" {
				if elemType == "string" {
					writeLine(b, fmt.Sprintf("%s\t%s = append(%s, raw)", indent, fieldExpr, fieldExpr))
				} else {
					writeLine(b, fmt.Sprintf("%s\t%s = append(%s, %s(raw))", indent, fieldExpr, fieldExpr, elemType))
				}
			} else {
				writeLine(b, fmt.Sprintf("%s\tval, err := %s(raw)", indent, helper))
				writeLine(b, indent+"\tif err != nil {")
				writeLine(b, fmt.Sprintf("%s\t\treturn fmt.Errorf(%q, err)", indent, "invalid form field "+wireName+": %w"))
				writeLine(b, indent+"\t}")
				if elemType == scalar {
					writeLine(b, fmt.Sprintf("%s\t%s = append(%s, val)", indent, fieldExpr, fieldExpr))
				} else {
					writeLine(b, fmt.Sprintf("%s\t%s = append(%s, %s(val))", indent, fieldExpr, fieldExpr, elemType))
				}
			}
			writeLine(b, indent+"}")
			return
		}
		e.hasFormJSON = true
		writeLine(b, fmt.Sprintf("%sif err := _formJSON(%s, %q, &%s); err != nil {", indent, valuesVar, wireName, fieldExpr))
		writeLine(b, indent+"\treturn err")
		writeLine(b, indent+"}")
		return
	}

	innerType, isPtr := strings.CutPrefix(goType, "*")
	if helper, scalar, ok := e.formParseScalar(innerType); ok {
		if isPtr && helper == "" {
			writeLine(b, fmt.Sprintf("%s_formOptStr(%s, %q, &%s)", indent, valuesVar, wireName, fieldExpr))
			return
		}
		if isPtr && helper != "" && innerType == scalar {
			writeLine(b, fmt.Sprintf("%sif err := _formOpt(%s, %q, %s, &%s); err != nil {", indent, valuesVar, wireName, helper, fieldExpr))
			writeLine(b, indent+"\treturn err")
			writeLine(b, indent+"}")
			return
		}
		writeLine(b, fmt.Sprintf("%sif %s.Has(%q) {", indent, valuesVar, wireName))
		if helper == "" {
			if innerType == "string" {
				writeLine(b, fmt.Sprintf("%s\t%s = %s.Get(%q)", indent, fieldExpr, valuesVar, wireName))
			} else {
				writeLine(b, fmt.Sprintf("%s\t%s = %s(%s.Get(%q))", indent, fieldExpr, innerType, valuesVar, wireName))
			}
		} else {
			writeLine(b, fmt.Sprintf("%s\trawV, err := %s(%s.Get(%q))", indent, helper, valuesVar, wireName))
			writeLine(b, indent+"\tif err != nil {")
			writeLine(b, fmt.Sprintf("%s\t\treturn fmt.Errorf(%q, err)", indent, "invalid form field "+wireName+": %w"))
			writeLine(b, indent+"\t}")
			valExpr := "rawV"
			if innerType != scalar {
				valExpr = fmt.Sprintf("%s(rawV)", innerType)
			}
			if isPtr {
				writeLine(b, fmt.Sprintf("%s\tval := %s", indent, valExpr))
				writeLine(b, fmt.Sprintf("%s\t%s = &val", indent, fieldExpr))
			} else {
				writeLine(b, fmt.Sprintf("%s\t%s = %s", indent, fieldExpr, valExpr))
			}
		}
		writeLine(b, indent+"}")
		return
	}

	e.hasFormJSON = true
	writeLine(b, fmt.Sprintf("%sif err := _formJSON(%s, %q, &%s); err != nil {", indent, valuesVar, wireName, fieldExpr))
	writeLine(b, indent+"\treturn err")
	writeLine(b, indent+"}")
}

func (e *emitter) formFormatScalar(expr, goType string) (string, bool) {
	switch goType {
	case "string":
		return expr, true
	case "int64":
		e.hasFormInt = true
		return fmt.Sprintf("strconv.FormatInt(%s, 10)", expr), true
	case "float64":
		e.hasFormFloat = true
		return fmt.Sprintf("strconv.FormatFloat(%s, 'f', -1, 64)", expr), true
	case "bool":
		e.hasFormBool = true
		return fmt.Sprintf("strconv.FormatBool(%s)", expr), true
	case "time.Time":
		e.hasFormTime = true
		e.usesTime = true
		return fmt.Sprintf("%s.Format(time.RFC3339Nano)", strings.TrimPrefix(expr, "*")), true
	case "[]byte":
		e.hasFormBytes = true
		e.usesBytes = true
		return fmt.Sprintf("base64.StdEncoding.EncodeToString(%s)", strings.TrimPrefix(expr, "*")), true
	}
	if e.isDateType(goType) {
		e.hasFormDate = true
		e.usesDate = true
		e.usesTime = true
		return fmt.Sprintf("%s.Format(time.DateOnly)", strings.TrimPrefix(expr, "*")), true
	}
	if scalar, ok := e.enumScalarType(goType); ok {
		if scalar == "int64" {
			e.hasFormInt = true
			return fmt.Sprintf("strconv.FormatInt(int64(%s), 10)", expr), true
		}
		return fmt.Sprintf("string(%s)", expr), true
	}
	return "", false
}

func (e *emitter) formParseScalar(goType string) (helper, scalar string, ok bool) {
	switch goType {
	case "string":
		return "", "string", true
	case "int64":
		e.hasFormInt = true
		return "_parseInt64", "int64", true
	case "float64":
		e.hasFormFloat = true
		return "_parseFloat64", "float64", true
	case "bool":
		e.hasFormBool = true
		return "_parseBool", "bool", true
	case "time.Time":
		e.hasFormTime = true
		e.usesTime = true
		return "_parseTime", "time.Time", true
	case "[]byte":
		e.hasFormBytes = true
		e.usesBytes = true
		return "_parseBase64", "[]byte", true
	}
	if e.isDateType(goType) {
		e.hasFormDate = true
		e.usesDate = true
		e.usesTime = true
		return "_parseDate", goType, true
	}
	if sc, isEnum := e.enumScalarType(goType); isEnum {
		if sc == "int64" {
			e.hasFormInt = true
			return "_parseInt64", "int64", true
		}
		return "", "string", true
	}
	return "", "", false
}
