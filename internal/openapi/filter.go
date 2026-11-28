package openapi

import (
	"fmt"
	"sort"
	"strings"
)

// Filter returns a resolved, pruned Document restricted to the requested operationIds
// (or all operations if methods is empty) and reachable component schemas.
func Filter(doc *Document, methods []string, includeWebhooks bool) (*Document, error) {
	if doc == nil {
		return nil, nil
	}

	work := cloneForResolve(doc)
	if err := Resolve(work); err != nil {
		return nil, err
	}

	if len(methods) == 0 && len(work.Paths) == 0 && len(work.Webhooks) == 0 {
		return work, nil
	}

	allow := make(map[string]string, len(methods)) // lower -> original
	matched := make(map[string]bool, len(methods))
	for _, m := range methods {
		if t := strings.TrimSpace(m); t != "" {
			allow[strings.ToLower(t)] = t
		}
	}

	out := &Document{
		OpenAPI:      work.OpenAPI,
		Self:         work.Self,
		Info:         work.Info,
		Tags:         work.Tags,
		Servers:      work.Servers,
		Security:     work.Security,
		Webhooks:     work.Webhooks,
		XEnvelope:    work.XEnvelope,
		XSourceSHA:   work.XSourceSHA,
		XReleaseDate: work.XReleaseDate,
		Paths:        make(map[string]*PathItem),
	}
	if len(work.Paths) > 0 {
		out.Paths = make(map[string]*PathItem, len(work.Paths))
		for path, item := range work.Paths {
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
	var srcMediaTypes map[string]*MediaType
	if work.Components != nil {
		srcSchemas = work.Components.Schemas
		secSchemes = work.Components.SecuritySchemes
		srcMediaTypes = work.Components.MediaTypes
	}

	reachable := make(map[string]bool)
	reachableMedia := make(map[string]bool)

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
			if dm := s.Discriminator.DefaultMapping; dm != "" {
				name := strings.TrimPrefix(dm, "#/components/schemas/")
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

	var visitMediaType func(mt *MediaType)
	visitMediaType = func(mt *MediaType) {
		if mt == nil {
			return
		}
		if strings.HasPrefix(mt.Ref, "#/components/mediaTypes/") {
			name := strings.TrimPrefix(mt.Ref, "#/components/mediaTypes/")
			if !reachableMedia[name] {
				reachableMedia[name] = true
				visitMediaType(srcMediaTypes[name])
			}
		}
		visitSchema(mt.Schema)
		visitSchema(mt.ItemSchema)
	}

	visitParam := func(p Parameter) {
		visitSchema(p.Schema)
		for _, mt := range p.Content {
			visitMediaType(mt)
		}
	}

	visitHeader := func(h *Header) {
		if h == nil {
			return
		}
		visitSchema(h.Schema)
		for _, mt := range h.Content {
			visitMediaType(mt)
		}
	}

	visitOp := func(op *Operation) {
		if op == nil {
			return
		}
		for _, p := range op.Parameters {
			visitParam(p)
		}
		if op.RequestBody != nil {
			for _, mt := range op.RequestBody.Content {
				visitMediaType(mt)
			}
		}
		for _, resp := range op.Responses {
			if resp == nil {
				continue
			}
			visitSchema(resp.XUnwrapped)
			for _, mt := range resp.Content {
				visitMediaType(mt)
			}
			for _, h := range resp.Headers {
				visitHeader(h)
			}
		}
	}

	for _, item := range out.Paths {
		for _, p := range item.Parameters {
			visitParam(p)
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
			visitParam(p)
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

	if inFile := srcSchemas["InputFile"]; inFile != nil && inFile.XKind == "file" && !reachable["InputFile"] {
		for name := range reachable {
			if sc := srcSchemas[name]; sc != nil && sc.XKind == "file" {
				reachable["InputFile"] = true
				break
			}
		}
	}

	keptSchemas := make(map[string]*Schema, len(reachable))
	for name := range reachable {
		if s := srcSchemas[name]; s != nil {
			keptSchemas[name] = s
		}
	}
	var keptMedia map[string]*MediaType
	if len(reachableMedia) > 0 {
		keptMedia = make(map[string]*MediaType, len(reachableMedia))
		for name := range reachableMedia {
			if mt := srcMediaTypes[name]; mt != nil {
				keptMedia[name] = mt
			}
		}
	}
	out.Components = &Components{
		Schemas:         keptSchemas,
		SecuritySchemes: secSchemes,
		MediaTypes:      keptMedia,
	}
	return out, nil
}

func cloneForResolve(doc *Document) *Document {
	cp := *doc
	if len(doc.Paths) > 0 {
		cp.Paths = make(map[string]*PathItem, len(doc.Paths))
		for k, v := range doc.Paths {
			cp.Paths[k] = v
		}
	}
	if len(doc.Webhooks) > 0 {
		cp.Webhooks = make(map[string]*PathItem, len(doc.Webhooks))
		for k, v := range doc.Webhooks {
			cp.Webhooks[k] = v
		}
	}
	if len(doc.Defs) > 0 {
		cp.Defs = make(map[string]*Schema, len(doc.Defs))
		for k, v := range doc.Defs {
			cp.Defs[k] = v
		}
	}
	if doc.Components != nil {
		comp := *doc.Components
		if len(doc.Components.Schemas) > 0 {
			comp.Schemas = make(map[string]*Schema, len(doc.Components.Schemas))
			for k, v := range doc.Components.Schemas {
				comp.Schemas[k] = v
			}
		}
		cp.Components = &comp
	}
	return &cp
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

	var keptAdditional map[string]*Operation
	for verb, op := range item.AdditionalOperations {
		if kept := keepOp(strings.ToUpper(strings.TrimSpace(verb)), op); kept != nil {
			if keptAdditional == nil {
				keptAdditional = make(map[string]*Operation)
			}
			keptAdditional[verb] = kept
		}
	}

	cp := &PathItem{
		Summary:              item.Summary,
		Description:          item.Description,
		Get:                  keepOp("GET", item.Get),
		Put:                  keepOp("PUT", item.Put),
		Post:                 keepOp("POST", item.Post),
		Delete:               keepOp("DELETE", item.Delete),
		Patch:                keepOp("PATCH", item.Patch),
		Query:                keepOp("QUERY", item.Query),
		AdditionalOperations: keptAdditional,
	}
	if len(cp.Operations()) == 0 {
		return nil
	}
	cp.Parameters = item.Parameters
	return cp
}
