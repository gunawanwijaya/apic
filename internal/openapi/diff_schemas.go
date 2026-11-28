package openapi

import (
	"fmt"
	"sort"
	"strings"
)

func flattenObjectSchema(doc *Document, s *Schema) *Schema {
	if s == nil || len(s.AllOf) == 0 {
		return s
	}
	props := make(map[string]*Schema)
	var req []string
	seen := make(map[string]bool)

	var visit func(sub *Schema)
	visit = func(sub *Schema) {
		if sub == nil {
			return
		}
		if sub.Ref != "" && doc != nil && doc.Components != nil {
			tName := strings.TrimPrefix(sub.Ref, "#/components/schemas/")
			if seen[tName] {
				return
			}
			seen[tName] = true
			visit(doc.Components.Schemas[tName])
			return
		}
		for _, part := range sub.AllOf {
			visit(part)
		}
		req = append(req, sub.Required...)
		for k, v := range sub.Properties {
			props[k] = v
		}
	}
	visit(s)
	return &Schema{
		Type:       "object",
		Properties: props,
		Required:   req,
	}
}

func diffSchemas(oldDoc, newDoc *Document, out *[]Change) {
	var oldSchemas, newSchemas map[string]*Schema
	if oldDoc.Components != nil {
		oldSchemas = oldDoc.Components.Schemas
	}
	if newDoc.Components != nil {
		newSchemas = newDoc.Components.Schemas
	}

	for name, os := range oldSchemas {
		ns, ok := newSchemas[name]
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "schema",
				Target:   name,
				Detail:   "schema removed",
			})
			continue
		}
		if os == nil || ns == nil {
			continue
		}

		oldVariants := schemaUnionBranches(os)
		newVariants := schemaUnionBranches(ns)
		if len(oldVariants) > 0 || len(newVariants) > 0 {
			diffUnionVariants(name, oldVariants, newVariants, out)
		}

		if len(os.Enum) > 0 || len(ns.Enum) > 0 {
			diffEnumValues(name, os.Enum, ns.Enum, out)
		}

		oFlat := flattenObjectSchema(oldDoc, os)
		nFlat := flattenObjectSchema(newDoc, ns)
		if len(oFlat.Properties) > 0 || len(nFlat.Properties) > 0 {
			diffObjectProperties("property", name, oFlat, nFlat, out)
		}

		if len(oldVariants) == 0 && len(newVariants) == 0 && len(oFlat.Properties) == 0 && len(nFlat.Properties) == 0 {
			oldSig := schemaSignature(os)
			newSig := schemaSignature(ns)
			if oldSig != newSig {
				*out = append(*out, Change{
					Kind:     ChangeModified,
					Breaking: true,
					Scope:    "schema",
					Target:   name,
					Detail:   fmt.Sprintf("type changed from %s to %s", oldSig, newSig),
				})
			}
		}
	}

	for name := range newSchemas {
		if _, ok := oldSchemas[name]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "schema",
				Target:   name,
				Detail:   "schema added",
			})
		}
	}
}

func isSchemaNullable(s *Schema) bool {
	if s == nil {
		return false
	}
	if s.Nullable {
		return true
	}
	for _, b := range schemaUnionBranches(s) {
		if b != nil && b.IsNullOnly() {
			return true
		}
	}
	return false
}

func diffObjectProperties(scope, parent string, os, ns *Schema, out *[]Change) {
	oldReq := make(map[string]bool, len(os.Required))
	for _, r := range os.Required {
		oldReq[r] = true
	}
	newReq := make(map[string]bool, len(ns.Required))
	for _, r := range ns.Required {
		newReq[r] = true
	}

	for prop, op := range os.Properties {
		target := parent + "." + prop
		np, ok := ns.Properties[prop]
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    scope,
				Target:   target,
				Detail:   "property removed",
			})
			continue
		}
		oReq := oldReq[prop] && !isSchemaNullable(op)
		nReq := newReq[prop] && !isSchemaNullable(np)
		if !oReq && nReq {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    scope,
				Target:   target,
				Detail:   "property became required (non-pointer)",
			})
		} else if oReq && !nReq {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    scope,
				Target:   target,
				Detail:   "property became optional/nullable (pointer type change)",
			})
		}
		oldSig := schemaSignature(op)
		newSig := schemaSignature(np)
		if oldSig != newSig {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    scope,
				Target:   target,
				Detail:   fmt.Sprintf("type changed from %s to %s", oldSig, newSig),
			})
		}
	}

	for prop, np := range ns.Properties {
		if _, ok := os.Properties[prop]; !ok {
			nReq := newReq[prop]
			detail := fmt.Sprintf("optional property added (%s)", schemaSignature(np))
			if nReq {
				detail = fmt.Sprintf("required property added (%s)", schemaSignature(np))
			}
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: nReq,
				Scope:    scope,
				Target:   parent + "." + prop,
				Detail:   detail,
			})
		}
	}
}

func diffUnionVariants(name string, oldBranches, newBranches []*Schema, out *[]Change) {
	oldSet := make(map[string]bool, len(oldBranches))
	for _, b := range oldBranches {
		oldSet[schemaSignature(b)] = true
	}
	newSet := make(map[string]bool, len(newBranches))
	for _, b := range newBranches {
		newSet[schemaSignature(b)] = true
	}

	for sig := range oldSet {
		if !newSet[sig] {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "union",
				Target:   name,
				Detail:   fmt.Sprintf("variant %s removed", sig),
			})
		}
	}
	for sig := range newSet {
		if !oldSet[sig] {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "union",
				Target:   name,
				Detail:   fmt.Sprintf("variant %s added", sig),
			})
		}
	}
}

func diffEnumValues(name string, oldVals, newVals []any, out *[]Change) {
	oldSet := make(map[string]bool, len(oldVals))
	for _, v := range oldVals {
		oldSet[formatConstVal(v)] = true
	}
	newSet := make(map[string]bool, len(newVals))
	for _, v := range newVals {
		newSet[formatConstVal(v)] = true
	}

	for v := range oldSet {
		if !newSet[v] {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "enum",
				Target:   name,
				Detail:   fmt.Sprintf("enum value %s removed", v),
			})
		}
	}
	for v := range newSet {
		if !oldSet[v] {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "enum",
				Target:   name,
				Detail:   fmt.Sprintf("enum value %s added", v),
			})
		}
	}
}

func diffSecuritySchemes(oldDoc, newDoc *Document, out *[]Change) {
	var oldSec, newSec map[string]*SecurityScheme
	if oldDoc.Components != nil {
		oldSec = oldDoc.Components.SecuritySchemes
	}
	if newDoc.Components != nil {
		newSec = newDoc.Components.SecuritySchemes
	}

	for name, os := range oldSec {
		ns, ok := newSec[name]
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "securityScheme",
				Target:   name,
				Detail:   "security scheme removed",
			})
			continue
		}
		if os == nil || ns == nil {
			continue
		}
		if os.Type != ns.Type || os.Scheme != ns.Scheme || os.In != ns.In || os.Name != ns.Name {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "securityScheme",
				Target:   name,
				Detail:   fmt.Sprintf("changed from (%s %s %s %s) to (%s %s %s %s)", os.Type, os.Scheme, os.In, os.Name, ns.Type, ns.Scheme, ns.In, ns.Name),
			})
		}
	}
	for name := range newSec {
		if _, ok := oldSec[name]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "securityScheme",
				Target:   name,
				Detail:   "security scheme added",
			})
		}
	}
}

func schemaUnionBranches(s *Schema) []*Schema {
	if s == nil {
		return nil
	}
	if len(s.OneOf) > 0 {
		return s.OneOf
	}
	return s.AnyOf
}

func schemaSignature(s *Schema) string {
	if s == nil || s.IsTrue() {
		return "any"
	}
	if s.IsFalse() {
		return "never"
	}
	if s.IsNullOnly() {
		return "null"
	}
	var base string
	hasNull := s.Nullable
	switch {
	case s.Ref != "":
		base = strings.TrimPrefix(s.Ref, "#/components/schemas/")
	case s.XKind == "file":
		base = "file"
	case len(s.OneOf) > 0 || len(s.AnyOf) > 0:
		branches := schemaUnionBranches(s)
		var parts []string
		for _, b := range branches {
			if b != nil && b.IsNullOnly() {
				hasNull = true
				continue
			}
			parts = append(parts, schemaSignature(b))
		}
		sort.Strings(parts)
		if len(parts) == 1 {
			base = parts[0]
		} else if len(s.OneOf) > 0 {
			base = "oneOf(" + strings.Join(parts, "|") + ")"
		} else {
			base = "anyOf(" + strings.Join(parts, "|") + ")"
		}
	case len(s.AllOf) > 0:
		parts := make([]string, len(s.AllOf))
		for i, b := range s.AllOf {
			parts[i] = schemaSignature(b)
		}
		sort.Strings(parts)
		base = "allOf(" + strings.Join(parts, "&") + ")"
	case s.Type == "array":
		base = "[]" + schemaSignature(s.Items)
	case s.AdditionalProperties != nil && !s.AdditionalProperties.IsFalse():
		base = "map[string]" + schemaSignature(s.AdditionalProperties)
	case s.Type != "":
		base = s.Type
		if s.Format != "" {
			base += "(" + s.Format + ")"
		}
	default:
		base = "any"
	}
	if hasNull {
		return base + "|null"
	}
	return base
}

func formatConstVal(v any) string {
	switch t := v.(type) {
	case string:
		return fmt.Sprintf("%q", t)
	case float64:
		if float64(int64(t)) == t {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	default:
		return fmt.Sprintf("%v", v)
	}
}
