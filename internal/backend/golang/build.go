package golang

import (
	"fmt"
	"sort"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func (e *emitter) buildSchemas() []schemaView {
	if e.doc.Components == nil {
		return nil
	}
	var names []string
	for name, s := range e.doc.Components.Schemas {
		if s == nil || s.XKind == "file" || s.IsFalse() || s.IsTrue() {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]schemaView, 0, len(names))
	for _, rawName := range names {
		s := e.doc.Components.Schemas[rawName]
		goName := e.goTypeName(rawName)
		if branches, _ := splitNullBranches(s); len(branches) > 0 {
			u := e.buildUnionView(goName, s, branches)
			out = append(out, schemaView{Union: &u})
			continue
		}
		if e.isNamedEnumSchema(s) {
			ev := e.buildEnumView(goName, s)
			out = append(out, schemaView{Enum: &ev})
			continue
		}
		st := e.buildStructView(goName, s, true)
		out = append(out, schemaView{Struct: &st})
	}
	return out
}

func (e *emitter) buildStructView(name string, s *openapi.Schema, trackCycles bool) structView {
	mergedProps := make(map[string]*openapi.Schema)
	var mergedOrder []string
	reqSet := make(map[string]bool)
	var embeds []string
	seenEmbeds := make(map[string]bool)

	addSchema := func(sub *openapi.Schema) {
		if sub == nil {
			return
		}
		for _, r := range sub.Required {
			reqSet[r] = true
		}
		for _, propName := range orderedKeys(sub) {
			if _, exists := mergedProps[propName]; !exists {
				mergedOrder = append(mergedOrder, propName)
			}
			mergedProps[propName] = sub.Properties[propName]
		}
	}

	for _, part := range s.AllOf {
		if part == nil {
			continue
		}
		if part.Ref != "" && e.doc.Components != nil {
			targetRaw := refName(part.Ref)
			targetGo := e.goTypeName(targetRaw)
			if ts := e.doc.Components.Schemas[targetRaw]; ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 && len(ts.Enum) == 0 {
				if !trackCycles || !e.createsValueCycle(name, targetGo) {
					if !seenEmbeds[targetGo] {
						seenEmbeds[targetGo] = true
						embeds = append(embeds, targetGo)
					}
					continue
				}
			}
			addSchema(e.doc.Components.Schemas[targetRaw])
			continue
		}
		addSchema(part)
	}
	addSchema(s)

	seenGoNames := make(map[string]int)
	var fields []fieldView
	var defaults []defaultGetterView
	for _, propName := range mergedOrder {
		prop := mergedProps[propName]
		inReq := reqSet[propName]
		nonNullReq := inReq && !isNullableSchema(prop)
		tag := propName
		if !inReq {
			tag += ",omitzero"
		}
		fName := uniqueFieldName(toExportedIdent(propName), seenGoNames)
		fType := e.fieldGoType(name, propName, prop, nonNullReq, trackCycles)
		fields = append(fields, fieldView{
			Name:    fName,
			Type:    fType,
			JSONTag: tag,
		})
		if dg, ok := e.defaultGetterForField(fName, fType, prop); ok {
			defaults = append(defaults, dg)
		}
	}
	return structView{
		Name:     name,
		Doc:      cleanDoc(s.Description),
		Embeds:   embeds,
		Fields:   fields,
		Defaults: defaults,
	}
}

func (e *emitter) buildEnumView(name string, s *openapi.Schema) enumView {
	goType := "string"
	if s.Type == "integer" {
		goType = "int64"
	}
	seenConsts := make(map[string]int)
	var consts []enumConstView
	for _, raw := range s.Enum {
		switch v := raw.(type) {
		case string:
			cName := uniqueFieldName(name+toExportedIdent(v), seenConsts)
			consts = append(consts, enumConstView{
				ConstName: cName,
				Literal:   fmt.Sprintf("%q", v),
			})
		case int64:
			cName := uniqueFieldName(fmt.Sprintf("%sVal%d", name, v), seenConsts)
			consts = append(consts, enumConstView{
				ConstName: cName,
				Literal:   fmt.Sprintf("%d", v),
			})
		case float64:
			iv := int64(v)
			cName := uniqueFieldName(fmt.Sprintf("%sVal%d", name, iv), seenConsts)
			consts = append(consts, enumConstView{
				ConstName: cName,
				Literal:   fmt.Sprintf("%d", iv),
			})
		}
	}
	return enumView{
		Name:   name,
		Doc:    cleanDoc(s.Description),
		GoType: goType,
		Consts: consts,
	}
}

func (e *emitter) buildUnionView(name string, s *openapi.Schema, branches []*openapi.Schema) unionView {
	u := unionView{
		Name:         name,
		Doc:          cleanDoc(s.Description),
		VariantIface: name + "Variant",
		MarkerMethod: "is" + name + "Variant",
	}

	tagByType := make(map[string]string)
	if s.Discriminator != nil && (len(s.Discriminator.Mapping) > 0 || s.Discriminator.DefaultMapping != "") {
		u.DiscriminatorProp = s.Discriminator.PropertyName
		for _, tag := range sortedKeys(s.Discriminator.Mapping) {
			tName := e.goTypeName(refName(s.Discriminator.Mapping[tag]))
			tagByType[tName] = tag
			u.DiscriminatorCases = append(u.DiscriminatorCases, discriminatorCase{
				Tag:      tag,
				TypeName: tName,
			})
		}
		if s.Discriminator.DefaultMapping != "" {
			u.DefaultVariant = e.goTypeName(refName(s.Discriminator.DefaultMapping))
		}
	}

	var objVariantNames []string
	seenVariants := make(map[string]bool)
	for _, sub := range branches {
		if sub.Ref != "" && !e.isFileSchemaRef(sub) {
			vName := e.goTypeName(refName(sub.Ref))
			objVariantNames = append(objVariantNames, vName)
			seenVariants[vName] = true
			u.Variants = append(u.Variants, variantTagView{
				TypeName: vName,
				Tag:      tagByType[vName],
			})
			continue
		}
		dv := e.allocDefinedVariant(name, sub)
		u.DefinedTypes = append(u.DefinedTypes, dv)
		seenVariants[dv.TypeName] = true
		u.Variants = append(u.Variants, variantTagView{
			TypeName: dv.TypeName,
			Tag:      "",
		})
	}
	if u.DefaultVariant != "" && !seenVariants[u.DefaultVariant] {
		u.Variants = append(u.Variants, variantTagView{
			TypeName: u.DefaultVariant,
			Tag:      tagByType[u.DefaultVariant],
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

func (e *emitter) buildBodyFields(reqName string, s *openapi.Schema, seenFields map[string]int) []fieldView {
	fields, _ := e.buildBodyFieldsWithDefaults(reqName, s, seenFields)
	return fields
}

func (e *emitter) buildBodyFieldsWithDefaults(reqName string, s *openapi.Schema, seenFields map[string]int) ([]fieldView, []defaultGetterView) {
	mergedProps := make(map[string]*openapi.Schema)
	var mergedOrder []string
	reqSet := make(map[string]bool)

	var collect func(sub *openapi.Schema)
	collect = func(sub *openapi.Schema) {
		if sub == nil {
			return
		}
		if sub.Ref != "" && e.doc.Components != nil {
			collect(e.doc.Components.Schemas[refName(sub.Ref)])
			return
		}
		for _, part := range sub.AllOf {
			collect(part)
		}
		for _, r := range sub.Required {
			reqSet[r] = true
		}
		for _, propName := range orderedKeys(sub) {
			if _, exists := mergedProps[propName]; !exists {
				mergedOrder = append(mergedOrder, propName)
			}
			mergedProps[propName] = sub.Properties[propName]
		}
	}
	collect(s)

	var fields []fieldView
	var defaults []defaultGetterView
	for _, propName := range mergedOrder {
		prop := mergedProps[propName]
		inReq := reqSet[propName]
		nonNullReq := inReq && !isNullableSchema(prop)
		tag := propName
		if !inReq {
			tag += ",omitzero"
		}
		fName := uniqueFieldName(toExportedIdent(propName), seenFields)
		fType := e.fieldGoType(reqName, propName, prop, nonNullReq, false)
		fields = append(fields, fieldView{
			Name:    fName,
			Type:    fType,
			JSONTag: tag,
		})
		if dg, ok := e.defaultGetterForField(fName, fType, prop); ok {
			defaults = append(defaults, dg)
		}
	}
	return fields, defaults
}

func (e *emitter) buildRequiredStructGraph() {
	if e.doc.Components == nil {
		return
	}
	for name, s := range e.doc.Components.Schemas {
		if s == nil || (len(s.Properties) == 0 && len(s.AllOf) == 0) {
			continue
		}
		fromGo := e.goTypeName(name)
		edges := make(map[string]bool)
		for _, part := range s.AllOf {
			if part != nil && part.Ref != "" {
				target := refName(part.Ref)
				if ts := e.doc.Components.Schemas[target]; ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 && len(ts.Enum) == 0 {
					edges[e.goTypeName(target)] = true
				}
			}
		}
		reqSet := toSet(s.Required)
		for _, propName := range orderedKeys(s) {
			prop := s.Properties[propName]
			if !reqSet[propName] || isNullableSchema(prop) {
				continue
			}
			if prop != nil && prop.Ref != "" {
				target := refName(prop.Ref)
				ts := e.doc.Components.Schemas[target]
				if ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 {
					edges[e.goTypeName(target)] = true
				}
			}
		}
		e.reqValueRefs[fromGo] = edges
	}
}
