package golang

import (
	"fmt"
	"strings"
)

func (e *emitter) annotateMultipart(schemas []schemaView, methods []methodView) bool {
	hasFileSchema := e.usesFileType
	if !hasFileSchema && e.doc.Components != nil {
		for _, s := range e.doc.Components.Schemas {
			if s != nil && s.XKind == "file" {
				hasFileSchema = true
				break
			}
		}
	}
	if !hasFileSchema {
		return false
	}

	fileTypes := map[string]bool{"InputFile": true}
	changed := true
	for changed {
		changed = false
		for i := range schemas {
			if st := schemas[i].Struct; st != nil && !fileTypes[st.Name] {
				for _, emb := range st.Embeds {
					if fileTypes[emb] {
						fileTypes[st.Name] = true
						changed = true
						break
					}
				}
				if !fileTypes[st.Name] {
					for _, f := range st.Fields {
						if fileTypes[stripTypeModifiers(f.Type)] {
							fileTypes[st.Name] = true
							changed = true
							break
						}
					}
				}
			}
			if u := schemas[i].Union; u != nil {
				for j := range u.DefinedTypes {
					dv := &u.DefinedTypes[j]
					if !fileTypes[dv.TypeName] && fileTypes[stripTypeModifiers(dv.UnderlyingType)] {
						fileTypes[dv.TypeName] = true
						changed = true
					}
				}
				if !fileTypes[u.Name] {
					for _, v := range u.Variants {
						if fileTypes[v.TypeName] {
							fileTypes[u.Name] = true
							changed = true
							break
						}
					}
				}
			}
		}
		for _, iu := range e.inlineOrder {
			if iu.AllRefs {
				for j := range iu.DefinedTypes {
					dv := &iu.DefinedTypes[j]
					if !fileTypes[dv.TypeName] && fileTypes[stripTypeModifiers(dv.UnderlyingType)] {
						fileTypes[dv.TypeName] = true
						changed = true
					}
				}
				if !fileTypes[iu.Name] {
					for _, v := range iu.Variants {
						if fileTypes[v.TypeName] {
							fileTypes[iu.Name] = true
							changed = true
							break
						}
					}
				}
			} else if !fileTypes[iu.Name] {
				for _, b := range iu.Branches {
					if fileTypes[stripTypeModifiers(b.GoType)] {
						fileTypes[iu.Name] = true
						changed = true
						break
					}
				}
			}
		}
	}

	directUnionFields := make(map[string]string)
	for _, iu := range e.inlineOrder {
		if !fileTypes[iu.Name] {
			continue
		}
		iu.HasFile = true
		if iu.AllRefs {
			populateDefinedVariants(iu.DefinedTypes, fileTypes)
			for _, v := range iu.Variants {
				if fileTypes[v.TypeName] {
					iu.FileVariants = append(iu.FileVariants, v.TypeName)
				}
			}
			continue
		}

		var hasBuf, hoistBuf, bindBuf strings.Builder
		for _, b := range iu.Branches {
			if b.GoType == "InputFile" {
				iu.HasDirectFile = true
				iu.DirectFileField = b.FieldName
			}
			if b.GoType == "string" {
				iu.StringField = b.FieldName
			}
			if fileTypes[stripTypeModifiers(b.GoType)] {
				ptrType := "*" + b.GoType
				writeLine(&hasBuf, genHasUploadCheck("u."+b.FieldName, ptrType, 0))
				writeLine(&hoistBuf, genHoistStmt("u."+b.FieldName, "u."+b.FieldName, ptrType, 0))
				writeLine(&bindBuf, genBindStmt("u."+b.FieldName, ptrType, "open", 0))
			}
		}
		if iu.HasDirectFile {
			directUnionFields[iu.Name] = iu.DirectFileField
			if iu.StringField != "" {
				fmt.Fprintf(&bindBuf, "if u.%s == nil && u.%s != nil {\nif name, ok := strings.CutPrefix(*u.%s, \"attach://\"); ok {\nif up, ok := open(name); ok {\nu.%s = &up\nu.%s = nil\n}\n}\n}\n",
					iu.DirectFileField, iu.StringField, iu.StringField, iu.DirectFileField, iu.StringField)
			}
		}
		hasBuf.WriteString("return false")
		hoistBuf.WriteString("return u")
		iu.HasUploadBody = hasBuf.String()
		iu.HoistBody = hoistBuf.String()
		iu.BindBody = strings.TrimSpace(bindBuf.String())
	}

	for i := range schemas {
		if st := schemas[i].Struct; st != nil && fileTypes[st.Name] {
			st.HasFile = true
			var hasBuf, hoistBuf, bindBuf strings.Builder
			hoistBuf.WriteString("if !s._hasUpload() {\nreturn s\n}\n")
			for _, emb := range st.Embeds {
				if fileTypes[emb] {
					writeLine(&hasBuf, genHasUploadCheck("s."+emb, emb, 0))
					writeLine(&hoistBuf, genHoistStmt("s."+emb, "s."+emb, emb, 0))
					writeLine(&bindBuf, genBindStmt("s."+emb, emb, "open", 0))
				}
			}
			for _, f := range st.Fields {
				if fileTypes[stripTypeModifiers(f.Type)] {
					writeLine(&hasBuf, genHasUploadCheck("s."+f.Name, f.Type, 0))
					writeLine(&hoistBuf, genHoistStmt("s."+f.Name, "s."+f.Name, f.Type, 0))
					writeLine(&bindBuf, genBindStmt("s."+f.Name, f.Type, "open", 0))
				}
			}
			hasBuf.WriteString("return false")
			hoistBuf.WriteString("return s")
			st.HasUploadBody = hasBuf.String()
			st.HoistBody = hoistBuf.String()
			st.BindBody = strings.TrimSpace(bindBuf.String())
		}
		if u := schemas[i].Union; u != nil && fileTypes[u.Name] {
			u.HasFile = true
			populateDefinedVariants(u.DefinedTypes, fileTypes)
			for _, v := range u.Variants {
				if fileTypes[v.TypeName] {
					u.FileVariants = append(u.FileVariants, v.TypeName)
				}
			}
		}
	}

	anyUploadMethod := false
	for i := range methods {
		m := &methods[i]
		if !m.HasBody || m.FormBody || m.TextBody {
			continue
		}
		for _, f := range m.RequestFields {
			if f.JSONTag != "-" && fileTypes[stripTypeModifiers(f.Type)] {
				m.HasUpload = true
				break
			}
		}
		if !m.HasUpload {
			continue
		}
		anyUploadMethod = true
		m.HasUploadBody, m.WriteMultipartBody, m.DecodeMultipartBody = e.buildMethodMultipartBodies(m.RequestFields, fileTypes, directUnionFields)
	}
	return anyUploadMethod
}

func (e *emitter) buildMethodMultipartBodies(
	fields []fieldView,
	fileTypes map[string]bool,
	directUnionFields map[string]string,
) (hasBody, writeBody, decodeBody string) {
	var hasBuf, fieldsWriteBuf, decBuf strings.Builder
	usesHoistParts := false

	for _, f := range fields {
		if f.JSONTag == "-" {
			continue
		}
		wireName, isOmitZero := cutJSONTag(f.JSONTag)
		base := stripTypeModifiers(f.Type)
		isFile := fileTypes[base]

		if isFile {
			writeLine(&hasBuf, genHasUploadCheck("r."+f.Name, f.Type, 0))
		}

		switch {
		case f.Type == "InputFile":
			fmt.Fprintf(&fieldsWriteBuf, "if r.%s.Reader != nil {\nif err := _apic.writeFormFile(mw, %q, r.%s); err != nil {\nreturn err\n}\n} else if r.%s.Filename != \"\" {\nif err := mw.WriteField(%q, r.%s.Filename); err != nil {\nreturn err\n}\n}\n",
				f.Name, wireName, f.Name, f.Name, wireName, f.Name)
			fmt.Fprintf(&decBuf, "if up, ok := mp.openAttachment(%q); ok {\nr.%s = up\n} else if raw, ok := mp.val(%q); ok {\nr.%s = InputFile{Filename: raw}\nr.%s._bindAttachments(mp.openAttachment)\n}\n",
				wireName, f.Name, wireName, f.Name, f.Name)

		case f.Type == "*InputFile":
			fmt.Fprintf(&fieldsWriteBuf, "if r.%s != nil {\nif r.%s.Reader != nil {\nif err := _apic.writeFormFile(mw, %q, *r.%s); err != nil {\nreturn err\n}\n} else if r.%s.Filename != \"\" {\nif err := mw.WriteField(%q, r.%s.Filename); err != nil {\nreturn err\n}\n}\n}\n",
				f.Name, f.Name, wireName, f.Name, f.Name, wireName, f.Name)
			fmt.Fprintf(&decBuf, "if up, ok := mp.openAttachment(%q); ok {\nr.%s = &up\n} else if raw, ok := mp.val(%q); ok {\nv := InputFile{Filename: raw}\nv._bindAttachments(mp.openAttachment)\nr.%s = &v\n}\n",
				wireName, f.Name, wireName, f.Name)

		case directUnionFields[f.Type] != "":
			usesHoistParts = true
			dfField := directUnionFields[f.Type]
			fmt.Fprintf(&fieldsWriteBuf, "if df, ok := r.%s._directUpload(); ok {\nif err := _apic.writeFormFile(mw, %q, df); err != nil {\nreturn err\n}\n} else {\nh := r.%s._hoistUpload(parts)\nif err := _apic.writeMultipartJSON(mw, %q, h); err != nil {\nreturn err\n}\n}\n",
				f.Name, wireName, f.Name, wireName)
			fmt.Fprintf(&decBuf, "if up, ok := mp.openAttachment(%q); ok {\nr.%s = %s{%s: &up}\n} else if raw, ok := mp.val(%q); ok {\nif err := _apic.unmarshalMultipartJSON(raw, &r.%s); err != nil {\nreturn fmt.Errorf(\"field %s: %%w\", err)\n}\nr.%s._bindAttachments(mp.openAttachment)\n}\n",
				wireName, f.Name, f.Type, dfField, wireName, f.Name, wireName, f.Name)

		case strings.HasPrefix(f.Type, "*") && directUnionFields[f.Type[1:]] != "":
			usesHoistParts = true
			uType := f.Type[1:]
			dfField := directUnionFields[uType]
			fmt.Fprintf(&fieldsWriteBuf, "if r.%s != nil {\nif df, ok := r.%s._directUpload(); ok {\nif err := _apic.writeFormFile(mw, %q, df); err != nil {\nreturn err\n}\n} else {\nh := (*r.%s)._hoistUpload(parts)\nif err := _apic.writeMultipartJSON(mw, %q, h); err != nil {\nreturn err\n}\n}\n}\n",
				f.Name, f.Name, wireName, f.Name, wireName)
			fmt.Fprintf(&decBuf, "if up, ok := mp.openAttachment(%q); ok {\nr.%s = &%s{%s: &up}\n} else if raw, ok := mp.val(%q); ok {\nvar v %s\nif err := _apic.unmarshalMultipartJSON(raw, &v); err != nil {\nreturn fmt.Errorf(\"field %s: %%w\", err)\n}\nv._bindAttachments(mp.openAttachment)\nr.%s = &v\n}\n",
				wireName, f.Name, uType, dfField, wireName, uType, wireName, f.Name)

		case isFile:
			usesHoistParts = true
			hoistCode := fmt.Sprintf("var h %s\n%s\nif err := _apic.writeMultipartJSON(mw, %q, h); err != nil {\nreturn err\n}",
				f.Type, genHoistStmt("h", "r."+f.Name, f.Type, 0), wireName)
			if strings.HasPrefix(f.Type, "*") || ((strings.HasPrefix(f.Type, "[]") || strings.HasPrefix(f.Type, "map[")) && isOmitZero) {
				fmt.Fprintf(&fieldsWriteBuf, "if r.%s != nil {\n%s\n}\n", f.Name, hoistCode)
			} else {
				fmt.Fprintf(&fieldsWriteBuf, "{\n%s\n}\n", hoistCode)
			}
			fmt.Fprintf(&decBuf, "if raw, ok := mp.val(%q); ok {\nif err := _apic.unmarshalMultipartJSON(raw, &r.%s); err != nil {\nreturn fmt.Errorf(\"field %s: %%w\", err)\n}\n%s\n}\n",
				wireName, f.Name, wireName, genBindStmt("r."+f.Name, f.Type, "mp.openAttachment", 0))

		case f.Type == "string":
			if isOmitZero {
				fmt.Fprintf(&fieldsWriteBuf, "if r.%s != \"\" {\nif err := mw.WriteField(%q, r.%s); err != nil {\nreturn err\n}\n}\n", f.Name, wireName, f.Name)
			} else {
				fmt.Fprintf(&fieldsWriteBuf, "if err := mw.WriteField(%q, r.%s); err != nil {\nreturn err\n}\n", wireName, f.Name)
			}
			fmt.Fprintf(&decBuf, "if raw, ok := mp.val(%q); ok {\nr.%s = raw\n}\n", wireName, f.Name)

		case f.Type == "*string":
			fmt.Fprintf(&fieldsWriteBuf, "if r.%s != nil {\nif err := mw.WriteField(%q, *r.%s); err != nil {\nreturn err\n}\n}\n", f.Name, wireName, f.Name)
			fmt.Fprintf(&decBuf, "if raw, ok := mp.val(%q); ok {\nr.%s = &raw\n}\n", wireName, f.Name)

		default:
			if strings.HasPrefix(f.Type, "*") || ((strings.HasPrefix(f.Type, "[]") || strings.HasPrefix(f.Type, "map[")) && isOmitZero) {
				fmt.Fprintf(&fieldsWriteBuf, "if r.%s != nil {\nif err := _apic.writeMultipartJSON(mw, %q, r.%s); err != nil {\nreturn err\n}\n}\n", f.Name, wireName, f.Name)
			} else {
				fmt.Fprintf(&fieldsWriteBuf, "if err := _apic.writeMultipartJSON(mw, %q, r.%s); err != nil {\nreturn err\n}\n", wireName, f.Name)
			}
			e.emitMultipartScalarDecode(&decBuf, wireName, f.Name, f.Type)
		}
	}

	hasBuf.WriteString("return false")
	var writeBuf strings.Builder
	if usesHoistParts {
		writeBuf.WriteString("var _parts []_apicUploadPart\nparts := &_parts\n")
	}
	writeBuf.WriteString(fieldsWriteBuf.String())
	if usesHoistParts {
		writeBuf.WriteString("for _, p := range _parts {\nif err := _apic.writeFormFile(mw, p.fieldName, InputFile{Filename: p.filename, Reader: p.reader}); err != nil {\nreturn err\n}\n}\n")
	}
	writeBuf.WriteString("return nil")
	decBuf.WriteString("return mp.err")
	return hasBuf.String(), writeBuf.String(), decBuf.String()
}

func (e *emitter) emitMultipartScalarDecode(decBuf *strings.Builder, wireName, fieldName, fieldType string) {
	inner, isPtr := strings.CutPrefix(fieldType, "*")
	var helper string
	switch {
	case inner == "int64":
		e.hasMultipartInt = true
		helper = "_apic.parseInt64"
	case inner == "float64":
		e.hasMultipartFloat = true
		helper = "_apic.parseFloat64"
	case inner == "bool":
		e.hasMultipartBool = true
		helper = "_apic.parseBool"
	case inner == "time.Time":
		e.hasMultipartTime = true
		e.usesTime = true
		helper = "_apic.parseTime"
	case e.isDateType(inner):
		e.hasMultipartDate = true
		e.usesDate = true
		e.usesTime = true
		helper = "_apic.parseDate"
	case fieldType == "[]byte":
		e.hasMultipartBytes = true
		e.usesBytes = true
		helper = "_apic.parseBase64"
	}
	if helper != "" {
		assign := fmt.Sprintf("r.%s = v", fieldName)
		if isPtr {
			assign = fmt.Sprintf("r.%s = &v", fieldName)
		}
		fmt.Fprintf(decBuf, "if raw, ok := mp.val(%q); ok {\nv, err := %s(raw)\nif err != nil {\nreturn fmt.Errorf(\"field %s: %%w\", err)\n}\n%s\n}\n", wireName, helper, wireName, assign)
		return
	}
	fmt.Fprintf(decBuf, "if raw, ok := mp.val(%q); ok {\nif err := _apic.unmarshalMultipartJSON(raw, &r.%s); err != nil {\nreturn fmt.Errorf(\"field %s: %%w\", err)\n}\n}\n", wireName, fieldName, wireName)
}

func genHasUploadCheck(expr, goType string, depth int) string {
	if elem, ok := strings.CutPrefix(goType, "*"); ok {
		return fmt.Sprintf("if %s != nil {\n%s\n}", expr, genHasUploadCheck("(*"+expr+")", elem, depth+1))
	}
	if elem, ok := strings.CutPrefix(goType, "[]"); ok {
		idx := fmt.Sprintf("i%d", depth)
		return fmt.Sprintf("for %s := range %s {\n%s\n}", idx, expr, genHasUploadCheck(fmt.Sprintf("%s[%s]", expr, idx), elem, depth+1))
	}
	if elem, ok := strings.CutPrefix(goType, "map[string]"); ok {
		k := fmt.Sprintf("k%d", depth)
		v := fmt.Sprintf("mv%d", depth)
		return fmt.Sprintf("for %s, %s := range %s {\n_ = %s\n%s\n}", k, v, expr, k, genHasUploadCheck(v, elem, depth+1))
	}
	return fmt.Sprintf("if %s._hasUpload() {\nreturn true\n}", expr)
}

func populateDefinedVariants(dvs []definedVariantView, fileTypes map[string]bool) {
	for i := range dvs {
		dv := &dvs[i]
		if !fileTypes[dv.TypeName] {
			continue
		}
		dv.HasFile = true
		dv.HasUploadBody = fmt.Sprintf("raw := %s(v)\n%s\nreturn false", dv.UnderlyingType, genHasUploadCheck("raw", dv.UnderlyingType, 0))
		dv.HoistBody = fmt.Sprintf("if !v._hasUpload() {\nreturn v\n}\nvar raw %s\n%s\nreturn %s(raw)",
			dv.UnderlyingType, genHoistStmt("raw", fmt.Sprintf("%s(v)", dv.UnderlyingType), dv.UnderlyingType, 0), dv.TypeName)
		dv.BindBody = fmt.Sprintf("raw := (*%s)(v)\n%s", dv.UnderlyingType, genBindStmt("(*raw)", dv.UnderlyingType, "open", 0))
	}
}

func genHoistStmt(lhs, rhs, goType string, depth int) string {
	if elem, ok := strings.CutPrefix(goType, "*"); ok {
		v := fmt.Sprintf("v%d", depth)
		return fmt.Sprintf("if %s != nil {\nvar %s %s\n%s\n%s = &%s\n}",
			rhs, v, elem, genHoistStmt(v, "(*"+rhs+")", elem, depth+1), lhs, v)
	}
	if elem, ok := strings.CutPrefix(goType, "[]"); ok {
		s := fmt.Sprintf("s%d", depth)
		idx := fmt.Sprintf("i%d", depth)
		return fmt.Sprintf("if %s != nil {\n%s := make(%s, len(%s))\nfor %s := range %s {\n%s\n}\n%s = %s\n}",
			rhs, s, goType, rhs, idx, rhs, genHoistStmt(fmt.Sprintf("%s[%s]", s, idx), fmt.Sprintf("%s[%s]", rhs, idx), elem, depth+1), lhs, s)
	}
	if elem, ok := strings.CutPrefix(goType, "map[string]"); ok {
		m := fmt.Sprintf("m%d", depth)
		k := fmt.Sprintf("k%d", depth)
		v := fmt.Sprintf("mv%d", depth)
		hv := fmt.Sprintf("hmv%d", depth)
		return fmt.Sprintf("if %s != nil {\n%s := make(%s, len(%s))\nfor %s, %s := range %s {\nvar %s %s\n%s\n%s[%s] = %s\n}\n%s = %s\n}",
			rhs, m, goType, rhs, k, v, rhs, hv, elem, genHoistStmt(hv, v, elem, depth+1), m, k, hv, lhs, m)
	}
	return fmt.Sprintf("%s = %s._hoistUpload(parts)", lhs, rhs)
}

func genBindStmt(expr, goType, openExpr string, depth int) string {
	if elem, ok := strings.CutPrefix(goType, "*"); ok {
		return fmt.Sprintf("if %s != nil {\n%s\n}", expr, genBindStmt("(*"+expr+")", elem, openExpr, depth+1))
	}
	if elem, ok := strings.CutPrefix(goType, "[]"); ok {
		idx := fmt.Sprintf("i%d", depth)
		return fmt.Sprintf("for %s := range %s {\n%s\n}", idx, expr, genBindStmt(fmt.Sprintf("%s[%s]", expr, idx), elem, openExpr, depth+1))
	}
	if elem, ok := strings.CutPrefix(goType, "map[string]"); ok {
		k := fmt.Sprintf("k%d", depth)
		v := fmt.Sprintf("mv%d", depth)
		return fmt.Sprintf("for %s, %s := range %s {\n%s\n%s[%s] = %s\n}",
			k, v, expr, genBindStmt(v, elem, openExpr, depth+1), expr, k, v)
	}
	return fmt.Sprintf("%s._bindAttachments(%s)", expr, openExpr)
}
