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
		if s.XKind == "file" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]schemaView, 0, len(names))
	for _, name := range names {
		s := e.doc.Components.Schemas[name]
		if branches := unionBranches(s); len(branches) > 0 {
			u := e.buildUnionView(name, s)
			out = append(out, schemaView{Union: &u})
			continue
		}
		if len(s.Enum) > 0 && len(s.Properties) == 0 && len(s.AllOf) == 0 {
			ev := e.buildEnumView(name, s)
			out = append(out, schemaView{Enum: &ev})
			continue
		}
		st := e.buildStructView(name, s, true)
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
			target := refName(part.Ref)
			if ts := e.doc.Components.Schemas[target]; ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 && len(ts.Enum) == 0 {
				if !trackCycles || !e.createsValueCycle(name, target) {
					if !seenEmbeds[target] {
						seenEmbeds[target] = true
						embeds = append(embeds, target)
					}
					continue
				}
			}
			addSchema(e.doc.Components.Schemas[target])
			continue
		}
		addSchema(part)
	}
	addSchema(s)

	seenGoNames := make(map[string]int)
	var fields []fieldView
	for _, propName := range mergedOrder {
		prop := mergedProps[propName]
		req := reqSet[propName] && !prop.Nullable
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
		Embeds: embeds,
		Fields: fields,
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
	for _, sub := range unionBranches(s) {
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

func (e *emitter) buildBodyFields(reqName string, s *openapi.Schema, seenFields map[string]int) []fieldView {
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
	for _, propName := range mergedOrder {
		prop := mergedProps[propName]
		req := reqSet[propName] && !prop.Nullable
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
				if ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 {
					edges[target] = true
				}
			}
		}
		e.reqValueRefs[name] = edges
	}
}
