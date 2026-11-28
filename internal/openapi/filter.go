package openapi

import (
	"fmt"
	"sort"
	"strings"
)

// Filter returns a shallow-cloned Document pruned to the requested operationIds
// (or all operations if methods is empty) and reachable component schemas.
func Filter(doc *Document, methods []string, includeWebhooks bool) (*Document, error) {
	if doc == nil {
		return nil, nil
	}
	if len(methods) == 0 && len(doc.Paths) == 0 && len(doc.Webhooks) == 0 {
		cp := *doc
		return &cp, nil
	}

	allow := make(map[string]string, len(methods)) // lower -> original
	matched := make(map[string]bool, len(methods))
	for _, m := range methods {
		if t := strings.TrimSpace(m); t != "" {
			allow[strings.ToLower(t)] = t
		}
	}

	out := &Document{
		OpenAPI:      doc.OpenAPI,
		Info:         doc.Info,
		Servers:      doc.Servers,
		Security:     doc.Security,
		Webhooks:     doc.Webhooks,
		XEnvelope:    doc.XEnvelope,
		XSourceSHA:   doc.XSourceSHA,
		XReleaseDate: doc.XReleaseDate,
		Paths:        make(map[string]*PathItem),
	}
	if len(doc.Paths) > 0 {
		out.Paths = make(map[string]*PathItem, len(doc.Paths))
		for path, item := range doc.Paths {
			if item == nil {
				continue
			}
			filteredItem := filterPathItem(path, item, allow, matched)
			if filteredItem != nil {
				out.Paths[path] = filteredItem
			}
		}
	}

	if len(allow) > 0 {
		var missing []string
		for k, orig := range allow {
			if !matched[k] {
				missing = append(missing, orig)
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			return nil, fmt.Errorf("unknown method(s) in filter: %s", strings.Join(missing, ", "))
		}
	}

	if !includeWebhooks {
		out.Webhooks = nil
	}

	var srcSchemas map[string]*Schema
	var secSchemes map[string]*SecurityScheme
	if doc.Components != nil {
		srcSchemas = doc.Components.Schemas
		secSchemes = doc.Components.SecuritySchemes
	}

	reachable := make(map[string]bool)
	var visitSchema func(s *Schema)
	visitSchema = func(s *Schema) {
		if s == nil {
			return
		}
		if s.Ref != "" {
			name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
			if !reachable[name] {
				reachable[name] = true
				visitSchema(srcSchemas[name])
			}
		}
		if s.Discriminator != nil {
			for _, ref := range s.Discriminator.Mapping {
				name := strings.TrimPrefix(ref, "#/components/schemas/")
				if !reachable[name] {
					reachable[name] = true
					visitSchema(srcSchemas[name])
				}
			}
		}
		visitSchema(s.Items)
		visitSchema(s.AdditionalProperties)
		for _, sub := range s.AllOf {
			visitSchema(sub)
		}
		for _, sub := range s.OneOf {
			visitSchema(sub)
		}
		for _, sub := range s.AnyOf {
			visitSchema(sub)
		}
		for _, prop := range s.Properties {
			visitSchema(prop)
		}
	}

	visitOp := func(op *Operation) {
		if op == nil {
			return
		}
		for _, p := range op.Parameters {
			visitSchema(p.Schema)
		}
		if op.RequestBody != nil {
			for _, mt := range op.RequestBody.Content {
				if mt != nil {
					visitSchema(mt.Schema)
				}
			}
		}
		for _, resp := range op.Responses {
			if resp == nil {
				continue
			}
			visitSchema(resp.XUnwrapped)
			for _, mt := range resp.Content {
				if mt != nil {
					visitSchema(mt.Schema)
					visitSchema(mt.ItemSchema)
				}
			}
		}
	}

	for _, item := range out.Paths {
		for _, p := range item.Parameters {
			visitSchema(p.Schema)
		}
		for _, mo := range item.Operations() {
			visitOp(mo.Op)
		}
	}
	for _, item := range out.Webhooks {
		if item == nil {
			continue
		}
		for _, p := range item.Parameters {
			visitSchema(p.Schema)
		}
		for _, mo := range item.Operations() {
			visitOp(mo.Op)
		}
	}
	if out.XEnvelope != nil && out.XEnvelope.ParametersSchema != "" {
		if ps := srcSchemas[out.XEnvelope.ParametersSchema]; ps != nil {
			reachable[out.XEnvelope.ParametersSchema] = true
			visitSchema(ps)
		}
	}

	keptSchemas := make(map[string]*Schema, len(reachable))
	for name := range reachable {
		if s := srcSchemas[name]; s != nil {
			keptSchemas[name] = s
		}
	}
	out.Components = &Components{
		Schemas:         keptSchemas,
		SecuritySchemes: secSchemes,
	}
	return out, nil
}

func filterPathItem(path string, item *PathItem, allow map[string]string, matched map[string]bool) *PathItem {
	if len(allow) == 0 {
		if len(item.Operations()) == 0 {
			return nil
		}
		cp := *item
		return &cp
	}

	singleOp := len(item.Operations()) == 1
	keepOp := func(method string, op *Operation) *Operation {
		if op == nil {
			return nil
		}
		candidates := []string{
			strings.ToLower(EffectiveOperationID(method, path, op.OperationID)),
		}
		if op.OperationID != "" {
			candidates = append(candidates, strings.ToLower(op.OperationID))
		}
		if singleOp {
			candidates = append(candidates, strings.ToLower(strings.TrimPrefix(path, "/")))
		}
		var ok bool
		for _, c := range candidates {
			if _, exists := allow[c]; exists {
				matched[c] = true
				ok = true
			}
		}
		if ok {
			return op
		}
		return nil
	}

	cp := &PathItem{
		Get:    keepOp("GET", item.Get),
		Put:    keepOp("PUT", item.Put),
		Post:   keepOp("POST", item.Post),
		Delete: keepOp("DELETE", item.Delete),
		Patch:  keepOp("PATCH", item.Patch),
	}
	if len(cp.Operations()) == 0 {
		return nil
	}
	cp.Parameters = item.Parameters
	return cp
}
