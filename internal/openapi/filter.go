package openapi

import (
	"fmt"
	"sort"
	"strings"
)

// Filter restricts doc to the requested operationIds and tree-shakes unreachable schemas.
func Filter(doc *Document, methods []string, keepWebhooks bool) (*Document, error) {
	if len(methods) == 0 {
		return doc, nil
	}

	byLower := make(map[string]string, len(doc.Paths))
	for path, item := range doc.Paths {
		if item.Post != nil {
			byLower[strings.ToLower(item.Post.OperationID)] = path
		}
	}

	keptPaths := make(map[string]*PathItem, len(methods))
	var unknown []string
	for _, raw := range methods {
		m := strings.TrimSpace(raw)
		if m == "" {
			continue
		}
		path, ok := byLower[strings.ToLower(m)]
		if !ok {
			unknown = append(unknown, m)
			continue
		}
		keptPaths[path] = doc.Paths[path]
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("unknown method(s): %s", strings.Join(unknown, ", "))
	}

	keepSchemas := make(map[string]bool)
	var markSchema func(s *Schema)
	markName := func(name string) {
		if name == "" || keepSchemas[name] || doc.Components == nil {
			return
		}
		target := doc.Components.Schemas[name]
		if target == nil {
			return
		}
		keepSchemas[name] = true
		markSchema(target)
	}
	markSchema = func(s *Schema) {
		if s == nil {
			return
		}
		if s.Ref != "" {
			markName(strings.TrimPrefix(s.Ref, "#/components/schemas/"))
		}
		markSchema(s.Items)
		for _, sub := range s.OneOf {
			markSchema(sub)
		}
		for _, prop := range s.Properties {
			markSchema(prop)
		}
	}

	// for name, s := range doc.Components.Schemas {
	// 	if s.XKind == "file" {
	// 		markName(name)
	// 	}
	// }
	if doc.XEnvelope != nil && doc.XEnvelope.ParametersSchema != "" {
		markName(doc.XEnvelope.ParametersSchema)
	}
	if keepWebhooks {
		for _, item := range doc.Webhooks {
			if item.Post != nil && item.Post.RequestBody != nil {
				for _, mt := range item.Post.RequestBody.Content {
					markSchema(mt.Schema)
				}
			}
		}
	}
	for _, item := range keptPaths {
		op := item.Post
		if op == nil {
			continue
		}
		if op.RequestBody != nil {
			for _, mt := range op.RequestBody.Content {
				markSchema(mt.Schema)
			}
		}
		for _, resp := range op.Responses {
			markSchema(resp.XUnwrapped)
			for _, mt := range resp.Content {
				markSchema(mt.Schema)
			}
		}
	}

	filteredSchemas := make(map[string]*Schema, len(keepSchemas))
	if doc.Components != nil {
		for name := range keepSchemas {
			filteredSchemas[name] = doc.Components.Schemas[name]
		}
	}

	out := *doc
	out.Paths = keptPaths
	out.Components = &Components{Schemas: filteredSchemas}
	return &out, nil
}
