package openapi

import (
	"fmt"
	"sort"
	"strings"
)

// hoistDocumentDefs hoists root Document.$defs and nested Schema.$defs into
// Document.Components.Schemas and rewrites all local #/$defs/*, #/definitions/*,
// and #/components/schemas/<Parent>/$defs/<Name> $refs.
func hoistDocumentDefs(doc *Document) error {
	if doc == nil {
		return nil
	}
	refMap := make(map[string]string)

	ensureSchemas := func() map[string]*Schema {
		if doc.Components == nil {
			doc.Components = &Components{}
		}
		if doc.Components.Schemas == nil {
			doc.Components.Schemas = make(map[string]*Schema)
		}
		return doc.Components.Schemas
	}

	allocSchemaName := func(preferred string) string {
		schemas := ensureSchemas()
		cand := preferred
		for n := 2; schemas[cand] != nil; n++ {
			cand = fmt.Sprintf("%s%d", preferred, n)
		}
		return cand
	}

	var hoistNested func(parentName, ptrPrefix string, s *Schema)
	hoistNested = func(parentName, ptrPrefix string, s *Schema) {
		if s == nil {
			return
		}
		if len(s.Defs) > 0 {
			schemas := ensureSchemas()
			keys := sortedMapKeys(s.Defs)
			for _, defKey := range keys {
				defSchema := s.Defs[defKey]
				if defSchema == nil {
					continue
				}
				preferred := defKey
				if parentName != "" && schemas[preferred] != nil {
					preferred = parentName + "_" + defKey
				}
				targetName := allocSchemaName(preferred)
				schemas[targetName] = defSchema

				targetRef := "#/components/schemas/" + targetName
				if ptrPrefix != "" {
					refMap[ptrPrefix+"/$defs/"+defKey] = targetRef
				}
				if _, exists := refMap["#/$defs/"+defKey]; !exists {
					refMap["#/$defs/"+defKey] = targetRef
				}
				if _, exists := refMap["#/definitions/"+defKey]; !exists {
					refMap["#/definitions/"+defKey] = targetRef
				}
				hoistNested(targetName, "#/components/schemas/"+targetName, defSchema)
			}
			s.Defs = nil
		}

		for _, k := range sortedMapKeys(s.Properties) {
			hoistNested(parentName, ptrPrefix+"/properties/"+k, s.Properties[k])
		}
		hoistNested(parentName, ptrPrefix+"/items", s.Items)
		hoistNested(parentName, ptrPrefix+"/additionalProperties", s.AdditionalProperties)
		for i, sub := range s.AllOf {
			hoistNested(parentName, fmt.Sprintf("%s/allOf/%d", ptrPrefix, i), sub)
		}
		for i, sub := range s.OneOf {
			hoistNested(parentName, fmt.Sprintf("%s/oneOf/%d", ptrPrefix, i), sub)
		}
		for i, sub := range s.AnyOf {
			hoistNested(parentName, fmt.Sprintf("%s/anyOf/%d", ptrPrefix, i), sub)
		}
	}

	if len(doc.Defs) > 0 {
		schemas := ensureSchemas()
		for _, defKey := range sortedMapKeys(doc.Defs) {
			defSchema := doc.Defs[defKey]
			if defSchema == nil {
				continue
			}
			targetName := allocSchemaName(defKey)
			schemas[targetName] = defSchema
			targetRef := "#/components/schemas/" + targetName
			refMap["#/$defs/"+defKey] = targetRef
			refMap["#/definitions/"+defKey] = targetRef
			hoistNested(targetName, "#/components/schemas/"+targetName, defSchema)
		}
		doc.Defs = nil
	}

	if doc.Components != nil {
		for _, sName := range sortedMapKeys(doc.Components.Schemas) {
			hoistNested(sName, "#/components/schemas/"+sName, doc.Components.Schemas[sName])
		}
		for _, pName := range sortedMapKeys(doc.Components.Parameters) {
			if p := doc.Components.Parameters[pName]; p != nil {
				hoistNested(pName, "#/components/parameters/"+pName+"/schema", p.Schema)
				for _, ct := range sortedMapKeys(p.Content) {
					if mt := p.Content[ct]; mt != nil {
						hoistNested(pName, "", mt.Schema)
						hoistNested(pName, "", mt.ItemSchema)
					}
				}
			}
		}
		for _, rbName := range sortedMapKeys(doc.Components.RequestBodies) {
			if rb := doc.Components.RequestBodies[rbName]; rb != nil {
				for _, ct := range sortedMapKeys(rb.Content) {
					if mt := rb.Content[ct]; mt != nil {
						hoistNested(rbName, "", mt.Schema)
						hoistNested(rbName, "", mt.ItemSchema)
					}
				}
			}
		}
		for _, rName := range sortedMapKeys(doc.Components.Responses) {
			if r := doc.Components.Responses[rName]; r != nil {
				hoistNested(rName, "", r.XUnwrapped)
				for _, ct := range sortedMapKeys(r.Content) {
					if mt := r.Content[ct]; mt != nil {
						hoistNested(rName, "", mt.Schema)
						hoistNested(rName, "", mt.ItemSchema)
					}
				}
				for _, hName := range sortedMapKeys(r.Headers) {
					if h := r.Headers[hName]; h != nil {
						hoistNested(hName, "", h.Schema)
					}
				}
			}
		}
		for _, hName := range sortedMapKeys(doc.Components.Headers) {
			if h := doc.Components.Headers[hName]; h != nil {
				hoistNested(hName, "", h.Schema)
			}
		}
		for _, mtName := range sortedMapKeys(doc.Components.MediaTypes) {
			if mt := doc.Components.MediaTypes[mtName]; mt != nil {
				hoistNested(mtName, "", mt.Schema)
				hoistNested(mtName, "", mt.ItemSchema)
			}
		}
	}

	visitItems := func(items map[string]*PathItem) {
		for _, k := range sortedMapKeys(items) {
			item := items[k]
			if item == nil {
				continue
			}
			for i := range item.Parameters {
				hoistNested("", "", item.Parameters[i].Schema)
			}
			for _, mo := range item.Operations() {
				op := mo.Op
				for i := range op.Parameters {
					hoistNested("", "", op.Parameters[i].Schema)
				}
				if op.RequestBody != nil {
					for _, ct := range sortedMapKeys(op.RequestBody.Content) {
						if mt := op.RequestBody.Content[ct]; mt != nil {
							hoistNested("", "", mt.Schema)
							hoistNested("", "", mt.ItemSchema)
						}
					}
				}
				for _, code := range sortedMapKeys(op.Responses) {
					if r := op.Responses[code]; r != nil {
						hoistNested("", "", r.XUnwrapped)
						for _, ct := range sortedMapKeys(r.Content) {
							if mt := r.Content[ct]; mt != nil {
								hoistNested("", "", mt.Schema)
								hoistNested("", "", mt.ItemSchema)
							}
						}
						for _, hk := range sortedMapKeys(r.Headers) {
							if h := r.Headers[hk]; h != nil {
								hoistNested("", "", h.Schema)
							}
						}
					}
				}
			}
		}
	}
	visitItems(doc.Paths)
	visitItems(doc.Webhooks)

	if len(refMap) == 0 {
		return nil
	}

	var rewriteSchema func(scopePrefix string, s *Schema)
	rewriteSchema = func(scopePrefix string, s *Schema) {
		if s == nil {
			return
		}
		if s.Ref != "" {
			s.Ref = rewriteSchemaRef(s.Ref, scopePrefix, refMap)
		}
		if s.Discriminator != nil {
			for k, v := range s.Discriminator.Mapping {
				s.Discriminator.Mapping[k] = rewriteSchemaRef(v, scopePrefix, refMap)
			}
			if s.Discriminator.DefaultMapping != "" {
				s.Discriminator.DefaultMapping = rewriteSchemaRef(s.Discriminator.DefaultMapping, scopePrefix, refMap)
			}
		}
		for _, prop := range s.Properties {
			rewriteSchema(scopePrefix, prop)
		}
		rewriteSchema(scopePrefix, s.Items)
		rewriteSchema(scopePrefix, s.AdditionalProperties)
		for _, sub := range s.AllOf {
			rewriteSchema(scopePrefix, sub)
		}
		for _, sub := range s.OneOf {
			rewriteSchema(scopePrefix, sub)
		}
		for _, sub := range s.AnyOf {
			rewriteSchema(scopePrefix, sub)
		}
	}

	if doc.Components != nil {
		for sName, s := range doc.Components.Schemas {
			rewriteSchema("#/components/schemas/"+sName, s)
		}
		for _, p := range doc.Components.Parameters {
			if p != nil {
				rewriteSchema("", p.Schema)
				for _, mt := range p.Content {
					if mt != nil {
						rewriteSchema("", mt.Schema)
						rewriteSchema("", mt.ItemSchema)
					}
				}
			}
		}
		for _, rb := range doc.Components.RequestBodies {
			if rb != nil {
				for _, mt := range rb.Content {
					if mt != nil {
						rewriteSchema("", mt.Schema)
						rewriteSchema("", mt.ItemSchema)
					}
				}
			}
		}
		for _, r := range doc.Components.Responses {
			if r != nil {
				rewriteSchema("", r.XUnwrapped)
				for _, mt := range r.Content {
					if mt != nil {
						rewriteSchema("", mt.Schema)
						rewriteSchema("", mt.ItemSchema)
					}
				}
				for _, h := range r.Headers {
					if h != nil {
						rewriteSchema("", h.Schema)
					}
				}
			}
		}
		for _, h := range doc.Components.Headers {
			if h != nil {
				rewriteSchema("", h.Schema)
			}
		}
		for _, mt := range doc.Components.MediaTypes {
			if mt != nil {
				rewriteSchema("", mt.Schema)
				rewriteSchema("", mt.ItemSchema)
			}
		}
	}

	rewriteItems := func(items map[string]*PathItem) {
		for _, item := range items {
			if item == nil {
				continue
			}
			for i := range item.Parameters {
				rewriteSchema("", item.Parameters[i].Schema)
			}
			for _, mo := range item.Operations() {
				op := mo.Op
				for i := range op.Parameters {
					rewriteSchema("", op.Parameters[i].Schema)
				}
				if op.RequestBody != nil {
					for _, mt := range op.RequestBody.Content {
						if mt != nil {
							rewriteSchema("", mt.Schema)
							rewriteSchema("", mt.ItemSchema)
						}
					}
				}
				for _, r := range op.Responses {
					if r != nil {
						rewriteSchema("", r.XUnwrapped)
						for _, mt := range r.Content {
							if mt != nil {
								rewriteSchema("", mt.Schema)
								rewriteSchema("", mt.ItemSchema)
							}
						}
						for _, h := range r.Headers {
							if h != nil {
								rewriteSchema("", h.Schema)
							}
						}
					}
				}
			}
		}
	}
	rewriteItems(doc.Paths)
	rewriteItems(doc.Webhooks)
	return nil
}

func rewriteSchemaRef(ref, scopePrefix string, refMap map[string]string) string {
	if mapped, ok := refMap[ref]; ok {
		return mapped
	}
	if scopePrefix != "" && strings.HasPrefix(ref, "#/$defs/") {
		scoped := scopePrefix + "/$defs/" + strings.TrimPrefix(ref, "#/$defs/")
		if mapped, ok := refMap[scoped]; ok {
			return mapped
		}
	}
	return ref
}

func sortedMapKeys[V any](m map[string]V) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
