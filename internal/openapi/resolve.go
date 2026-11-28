package openapi

import (
	"fmt"
	"strings"
)

// Resolve normalizes a Document in-place by hoisting $defs into components.schemas
// and dereferencing non-schema component $refs (pathItems, parameters, requestBodies,
// responses, headers, and mediaTypes) with cycle detection.
func Resolve(doc *Document) error {
	if doc == nil {
		return nil
	}
	if err := hoistDocumentDefs(doc); err != nil {
		return err
	}
	for path, item := range doc.Paths {
		if item == nil {
			continue
		}
		resolved, err := resolvePathItem(doc, item, nil)
		if err != nil {
			return fmt.Errorf("path %s: %w", path, err)
		}
		doc.Paths[path] = resolved
	}
	for name, item := range doc.Webhooks {
		if item == nil {
			continue
		}
		resolved, err := resolvePathItem(doc, item, nil)
		if err != nil {
			return fmt.Errorf("webhook %s: %w", name, err)
		}
		doc.Webhooks[name] = resolved
	}
	return nil
}

func unescapeJSONPointer(tok string) string {
	s := strings.ReplaceAll(tok, "~1", "/")
	return strings.ReplaceAll(s, "~0", "~")
}

func cutComponentRef(ref, bucket string) (string, bool) {
	prefix := "#/components/" + bucket + "/"
	if !strings.HasPrefix(ref, prefix) {
		return "", false
	}
	return unescapeJSONPointer(strings.TrimPrefix(ref, prefix)), true
}

func resolvePathItem(doc *Document, item *PathItem, stack map[string]bool) (*PathItem, error) {
	if item == nil {
		return nil, nil
	}
	curr := *item
	if curr.Ref != "" {
		name, ok := cutComponentRef(curr.Ref, "pathItems")
		if !ok {
			return nil, fmt.Errorf("unsupported pathItem $ref %q", curr.Ref)
		}
		if stack[curr.Ref] {
			return nil, fmt.Errorf("circular pathItem $ref %q", curr.Ref)
		}
		if doc.Components == nil || doc.Components.PathItems[name] == nil {
			return nil, fmt.Errorf("unresolved pathItem $ref %q", curr.Ref)
		}
		nextStack := cloneRefStack(stack, curr.Ref)
		base, err := resolvePathItem(doc, doc.Components.PathItems[name], nextStack)
		if err != nil {
			return nil, err
		}
		merged := *base
		if curr.Summary != "" {
			merged.Summary = curr.Summary
		}
		if curr.Description != "" {
			merged.Description = curr.Description
		}
		if len(curr.Parameters) > 0 {
			merged.Parameters = mergeParamList(merged.Parameters, curr.Parameters)
		}
		if curr.Get != nil {
			merged.Get = curr.Get
		}
		if curr.Put != nil {
			merged.Put = curr.Put
		}
		if curr.Post != nil {
			merged.Post = curr.Post
		}
		if curr.Delete != nil {
			merged.Delete = curr.Delete
		}
		if curr.Patch != nil {
			merged.Patch = curr.Patch
		}
		if curr.Query != nil {
			merged.Query = curr.Query
		}
		for k, v := range curr.AdditionalOperations {
			if merged.AdditionalOperations == nil {
				merged.AdditionalOperations = make(map[string]*Operation)
			}
			merged.AdditionalOperations[k] = v
		}
		merged.Ref = ""
		curr = merged
	}

	params, err := resolveParamSlice(doc, curr.Parameters)
	if err != nil {
		return nil, err
	}
	curr.Parameters = params

	for _, slot := range []**Operation{&curr.Get, &curr.Put, &curr.Post, &curr.Delete, &curr.Patch, &curr.Query} {
		if *slot != nil {
			op, err := resolveOperation(doc, *slot)
			if err != nil {
				return nil, err
			}
			*slot = op
		}
	}
	if len(curr.AdditionalOperations) > 0 {
		add := make(map[string]*Operation, len(curr.AdditionalOperations))
		for verb, op := range curr.AdditionalOperations {
			if op == nil {
				continue
			}
			rop, err := resolveOperation(doc, op)
			if err != nil {
				return nil, err
			}
			add[verb] = rop
		}
		curr.AdditionalOperations = add
	}
	return &curr, nil
}

func resolveOperation(doc *Document, op *Operation) (*Operation, error) {
	cp := *op
	params, err := resolveParamSlice(doc, cp.Parameters)
	if err != nil {
		return nil, err
	}
	cp.Parameters = params

	if cp.RequestBody != nil {
		rb, err := resolveRequestBody(doc, cp.RequestBody, nil)
		if err != nil {
			return nil, err
		}
		cp.RequestBody = rb
	}

	if len(cp.Responses) > 0 {
		resps := make(map[string]*Response, len(cp.Responses))
		for code, r := range cp.Responses {
			if r == nil {
				continue
			}
			rr, err := resolveResponseObj(doc, r, nil)
			if err != nil {
				return nil, fmt.Errorf("response %s: %w", code, err)
			}
			resps[code] = rr
		}
		cp.Responses = resps
	}
	return &cp, nil
}

func resolveParamSlice(doc *Document, params []Parameter) ([]Parameter, error) {
	if len(params) == 0 {
		return nil, nil
	}
	out := make([]Parameter, 0, len(params))
	for _, p := range params {
		rp, err := resolveParameter(doc, p, nil)
		if err != nil {
			return nil, err
		}
		out = append(out, rp)
	}
	return out, nil
}

func resolveParameter(doc *Document, p Parameter, stack map[string]bool) (Parameter, error) {
	if p.Ref != "" {
		name, ok := cutComponentRef(p.Ref, "parameters")
		if !ok {
			return Parameter{}, fmt.Errorf("unsupported parameter $ref %q", p.Ref)
		}
		if stack[p.Ref] {
			return Parameter{}, fmt.Errorf("circular parameter $ref %q", p.Ref)
		}
		if doc.Components == nil || doc.Components.Parameters[name] == nil {
			return Parameter{}, fmt.Errorf("unresolved parameter $ref %q", p.Ref)
		}
		base, err := resolveParameter(doc, *doc.Components.Parameters[name], cloneRefStack(stack, p.Ref))
		if err != nil {
			return Parameter{}, err
		}
		if p.Description != "" {
			base.Description = p.Description
		}
		base.Ref = ""
		p = base
	}
	if len(p.Content) > 0 {
		cm, err := resolveMediaTypeMap(doc, p.Content)
		if err != nil {
			return Parameter{}, err
		}
		p.Content = cm
	}
	return p, nil
}

func resolveRequestBody(doc *Document, rb *RequestBody, stack map[string]bool) (*RequestBody, error) {
	if rb == nil {
		return nil, nil
	}
	curr := *rb
	if curr.Ref != "" {
		name, ok := cutComponentRef(curr.Ref, "requestBodies")
		if !ok {
			return nil, fmt.Errorf("unsupported requestBody $ref %q", curr.Ref)
		}
		if stack[curr.Ref] {
			return nil, fmt.Errorf("circular requestBody $ref %q", curr.Ref)
		}
		if doc.Components == nil || doc.Components.RequestBodies[name] == nil {
			return nil, fmt.Errorf("unresolved requestBody $ref %q", curr.Ref)
		}
		base, err := resolveRequestBody(doc, doc.Components.RequestBodies[name], cloneRefStack(stack, curr.Ref))
		if err != nil {
			return nil, err
		}
		merged := *base
		if curr.Description != "" {
			merged.Description = curr.Description
		}
		if curr.Required {
			merged.Required = true
		}
		merged.Ref = ""
		curr = merged
	}
	if len(curr.Content) > 0 {
		cm, err := resolveMediaTypeMap(doc, curr.Content)
		if err != nil {
			return nil, err
		}
		curr.Content = cm
	}
	return &curr, nil
}

func resolveResponseObj(doc *Document, r *Response, stack map[string]bool) (*Response, error) {
	if r == nil {
		return nil, nil
	}
	curr := *r
	if curr.Ref != "" {
		name, ok := cutComponentRef(curr.Ref, "responses")
		if !ok {
			return nil, fmt.Errorf("unsupported response $ref %q", curr.Ref)
		}
		if stack[curr.Ref] {
			return nil, fmt.Errorf("circular response $ref %q", curr.Ref)
		}
		if doc.Components == nil || doc.Components.Responses[name] == nil {
			return nil, fmt.Errorf("unresolved response $ref %q", curr.Ref)
		}
		base, err := resolveResponseObj(doc, doc.Components.Responses[name], cloneRefStack(stack, curr.Ref))
		if err != nil {
			return nil, err
		}
		merged := *base
		if curr.Summary != "" {
			merged.Summary = curr.Summary
		}
		if curr.Description != "" {
			merged.Description = curr.Description
		}
		merged.Ref = ""
		curr = merged
	}
	if len(curr.Headers) > 0 {
		hdrs := make(map[string]*Header, len(curr.Headers))
		for hk, hv := range curr.Headers {
			if hv == nil {
				continue
			}
			rh, err := resolveHeader(doc, hv, nil)
			if err != nil {
				return nil, fmt.Errorf("header %s: %w", hk, err)
			}
			hdrs[hk] = rh
		}
		curr.Headers = hdrs
	}
	if len(curr.Content) > 0 {
		cm, err := resolveMediaTypeMap(doc, curr.Content)
		if err != nil {
			return nil, err
		}
		curr.Content = cm
	}
	return &curr, nil
}

func resolveHeader(doc *Document, h *Header, stack map[string]bool) (*Header, error) {
	if h == nil {
		return nil, nil
	}
	curr := *h
	if curr.Ref != "" {
		name, ok := cutComponentRef(curr.Ref, "headers")
		if !ok {
			return nil, fmt.Errorf("unsupported header $ref %q", curr.Ref)
		}
		if stack[curr.Ref] {
			return nil, fmt.Errorf("circular header $ref %q", curr.Ref)
		}
		if doc.Components == nil || doc.Components.Headers[name] == nil {
			return nil, fmt.Errorf("unresolved header $ref %q", curr.Ref)
		}
		base, err := resolveHeader(doc, doc.Components.Headers[name], cloneRefStack(stack, curr.Ref))
		if err != nil {
			return nil, err
		}
		merged := *base
		if curr.Description != "" {
			merged.Description = curr.Description
		}
		merged.Ref = ""
		curr = merged
	}
	if len(curr.Content) > 0 {
		cm, err := resolveMediaTypeMap(doc, curr.Content)
		if err != nil {
			return nil, err
		}
		curr.Content = cm
	}
	return &curr, nil
}

func resolveMediaTypeMap(doc *Document, content map[string]*MediaType) (map[string]*MediaType, error) {
	out := make(map[string]*MediaType, len(content))
	for ct, mt := range content {
		if mt == nil {
			continue
		}
		rmt, err := resolveMediaTypeObj(doc, mt, nil)
		if err != nil {
			return nil, err
		}
		out[ct] = rmt
	}
	return out, nil
}

func resolveMediaTypeObj(doc *Document, mt *MediaType, stack map[string]bool) (*MediaType, error) {
	if mt == nil {
		return nil, nil
	}
	curr := *mt
	if curr.Ref != "" {
		name, ok := cutComponentRef(curr.Ref, "mediaTypes")
		if !ok {
			return nil, fmt.Errorf("unsupported mediaType $ref %q", curr.Ref)
		}
		if stack[curr.Ref] {
			return nil, fmt.Errorf("circular mediaType $ref %q", curr.Ref)
		}
		if doc.Components == nil || doc.Components.MediaTypes[name] == nil {
			return nil, fmt.Errorf("unresolved mediaType $ref %q", curr.Ref)
		}
		base, err := resolveMediaTypeObj(doc, doc.Components.MediaTypes[name], cloneRefStack(stack, curr.Ref))
		if err != nil {
			return nil, err
		}
		curr = *base
		curr.Ref = ""
	}
	return &curr, nil
}

func cloneRefStack(src map[string]bool, add string) map[string]bool {
	out := make(map[string]bool, len(src)+1)
	for k, v := range src {
		out[k] = v
	}
	out[add] = true
	return out
}
