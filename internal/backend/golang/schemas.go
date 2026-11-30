package golang

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func unionBranches(s *openapi.Schema) []*openapi.Schema {
	if s == nil {
		return nil
	}
	if len(s.OneOf) > 0 {
		return s.OneOf
	}
	return s.AnyOf
}

func splitNullBranches(s *openapi.Schema) ([]*openapi.Schema, bool) {
	if s == nil {
		return nil, false
	}
	raw := unionBranches(s)
	if len(raw) == 0 {
		return nil, s.Nullable
	}
	hasNull := s.Nullable
	out := make([]*openapi.Schema, 0, len(raw))
	for _, b := range raw {
		if b == nil {
			continue
		}
		if b.IsNullOnly() {
			hasNull = true
			continue
		}
		out = append(out, b)
	}
	return out, hasNull
}

func isNullableSchema(s *openapi.Schema) bool {
	if s == nil {
		return false
	}
	_, hasNull := splitNullBranches(s)
	return hasNull
}

func (e *emitter) resolveInlineOneOf(propHint string, s *openapi.Schema, branches []*openapi.Schema) string {
	sigs := make([]string, len(branches))
	for i, b := range branches {
		sigs[i] = e.branchSignature(b)
	}
	sortedSigs := append([]string(nil), sigs...)
	sort.Strings(sortedSigs)
	key := strings.Join(sortedSigs, "|")
	if s.Discriminator != nil && s.Discriminator.PropertyName != "" {
		key += "#disc:" + s.Discriminator.PropertyName + ":" + s.Discriminator.DefaultMapping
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
		if rawName == "[]byte" {
			rawName = "bytes"
		} else if strings.HasPrefix(rawName, "[]") {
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

	useVariantIface := len(objVariants) == len(branches) || len(objVariants) >= 2 ||
		(s.Discriminator != nil && s.Discriminator.DefaultMapping != "")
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
		seenVariants := make(map[string]bool)
		if s.Discriminator != nil && (len(s.Discriminator.Mapping) > 0 || s.Discriminator.DefaultMapping != "") {
			iu.DiscriminatorProp = s.Discriminator.PropertyName
			for _, tag := range sortedKeys(s.Discriminator.Mapping) {
				tName := e.goTypeName(refName(s.Discriminator.Mapping[tag]))
				tagByType[tName] = tag
				iu.DiscriminatorCases = append(iu.DiscriminatorCases, discriminatorCase{
					Tag:      tag,
					TypeName: tName,
				})
			}
			if s.Discriminator.DefaultMapping != "" {
				iu.DefaultVariant = e.goTypeName(refName(s.Discriminator.DefaultMapping))
			}
		}
		for _, b := range branches {
			if b.Ref != "" && !e.isFileSchemaRef(b) {
				vName := e.goTypeName(refName(b.Ref))
				seenVariants[vName] = true
				iu.Variants = append(iu.Variants, variantTagView{
					TypeName: vName,
					Tag:      tagByType[vName],
				})
				continue
			}
			dv := e.allocDefinedVariant(name, b)
			iu.DefinedTypes = append(iu.DefinedTypes, dv)
			seenVariants[dv.TypeName] = true
			iu.Variants = append(iu.Variants, variantTagView{
				TypeName: dv.TypeName,
				Tag:      "",
			})
		}
		if iu.DefaultVariant != "" && !seenVariants[iu.DefaultVariant] {
			iu.Variants = append(iu.Variants, variantTagView{
				TypeName: iu.DefaultVariant,
				Tag:      tagByType[iu.DefaultVariant],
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

func (e *emitter) responseGoType(s *openapi.Schema) (string, bool) {
	if s == nil {
		return "bool", false
	}
	if s.Type == "array" {
		return "[]" + e.valueGoType("", s.Items), false
	}
	base := e.valueGoType("", s)
	if strings.HasPrefix(base, "[]") || strings.HasPrefix(base, "map[") || base == "json.RawMessage" {
		return base, false
	}
	if isNullableSchema(s) {
		return "*" + base, false
	}
	if e.isDateType(base) {
		return base, false
	}
	switch base {
	case "bool", "int64", "float64", "string", "time.Time":
		return base, false
	}
	if ts := e.schemaByGoName(base); e.isNamedEnumSchema(ts) {
		return base, false
	}
	return base, true
}

func (e *emitter) valueGoType(propHint string, s *openapi.Schema) string {
	if s == nil || s.IsTrue() || s.IsFalse() {
		e.usesRawJSON = true
		return "json.RawMessage"
	}
	if s.Ref != "" {
		target := refName(s.Ref)
		if e.doc.Components != nil {
			if ts := e.doc.Components.Schemas[target]; ts != nil && ts.XKind == "file" {
				e.usesFileType = true
				return "InputFile"
			}
		}
		return e.goTypeName(target)
	}
	if clean, hasNull := splitNullBranches(s); len(clean) > 0 {
		if hasNull && len(clean) == 1 {
			return e.valueGoType(propHint, clean[0])
		}
		return e.resolveInlineOneOf(propHint, s, clean)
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
			e.usesFileType = true
			return "InputFile"
		}
		switch s.Format {
		case "date-time":
			e.usesTime = true
			return "time.Time"
		case "date":
			return e.allocDateType()
		case "byte":
			e.usesBytes = true
			return "[]byte"
		case "uuid":
			e.usesUUID = true
		}
		return "string"
	case "array":
		return "[]" + e.valueGoType(propHint, s.Items)
	case "object":
		if s.AdditionalProperties != nil && !s.AdditionalProperties.IsFalse() {
			if s.AdditionalProperties.IsTrue() {
				e.usesRawJSON = true
				return "map[string]json.RawMessage"
			}
			valT := e.valueGoType(propHint+"Value", s.AdditionalProperties)
			return "map[string]" + valT
		}
		e.usesRawJSON = true
		return "json.RawMessage"
	default:
		if s.AdditionalProperties != nil && !s.AdditionalProperties.IsFalse() {
			if s.AdditionalProperties.IsTrue() {
				e.usesRawJSON = true
				return "map[string]json.RawMessage"
			}
			valT := e.valueGoType(propHint+"Value", s.AdditionalProperties)
			return "map[string]" + valT
		}
		e.usesRawJSON = true
		return "json.RawMessage"
	}
}

func (e *emitter) fieldGoType(parentStruct, propName string, s *openapi.Schema, nonNullRequired bool, trackCycles bool) string {
	if s != nil && s.Type == "array" {
		return "[]" + e.valueGoType(propName, s.Items)
	}
	base := e.valueGoType(propName, s)
	if strings.HasPrefix(base, "[]") || strings.HasPrefix(base, "map[") {
		return base
	}
	if !nonNullRequired {
		return "*" + base
	}
	if trackCycles && s != nil && s.Ref != "" && e.doc.Components != nil {
		target := refName(s.Ref)
		ts := e.doc.Components.Schemas[target]
		if ts != nil && ts.XKind != "file" && len(unionBranches(ts)) == 0 {
			targetGo := e.goTypeName(target)
			if e.createsValueCycle(parentStruct, targetGo) {
				delete(e.reqValueRefs[parentStruct], targetGo)
				return "*" + base
			}
		}
	}
	return base
}

func (e *emitter) pickInlineUnionName(propHint string, allRefs bool, parts []string) string {
	var base string
	switch {
	case allRefs && propHint != "":
		base = toExportedIdent(propHint) + "Union"
	case len(parts) > 2:
		base = parts[0] + "Or" + parts[1] + "Union"
	case len(parts) >= 2:
		base = parts[0] + "Or" + parts[1]
	case len(parts) >= 1:
		base = parts[0] + "Union"
	default:
		base = "Union"
	}
	cand := base
	for n := 2; e.usedNames[cand]; n++ {
		cand = fmt.Sprintf("%s%d", base, n)
	}
	e.usedNames[cand] = true
	return cand
}

func (e *emitter) detectIntConstUnion(variants []string) *constUnionView {
	if len(variants) < 2 || len(variants) > 2 || e.doc.Components == nil {
		return nil
	}
	v0, v1 := variants[0], variants[1]
	s0, s1 := e.schemaByGoName(v0), e.schemaByGoName(v1)
	if s0 == nil || s1 == nil {
		return nil
	}
	for prop, p0 := range s0.Properties {
		if val, ok := intConstValue(p0.Const); ok && s1.Properties[prop] != nil && s1.Properties[prop].Const == nil {
			return &constUnionView{JSONField: prop, ConstValue: val, MatchedVariant: v0, OtherVariant: v1}
		}
	}
	for prop, p1 := range s1.Properties {
		if val, ok := intConstValue(p1.Const); ok && s0.Properties[prop] != nil && s0.Properties[prop].Const == nil {
			return &constUnionView{JSONField: prop, ConstValue: val, MatchedVariant: v1, OtherVariant: v0}
		}
	}
	return nil
}

func (e *emitter) allocDefinedVariant(unionName string, sub *openapi.Schema) definedVariantView {
	goT := e.valueGoType(unionName, sub)
	kind := sub.Type
	suffix := toExportedIdent(goT)
	if e.isFileSchemaRef(sub) {
		kind = "file"
		suffix = "InputFile"
	} else if goT == "[]byte" {
		kind = "string"
		suffix = "Bytes"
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
