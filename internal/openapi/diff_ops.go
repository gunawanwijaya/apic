package openapi

import (
	"fmt"
	"sort"
	"strings"
)

type opEntry struct {
	method string
	path   string
	params []Parameter
	op     *Operation
}

func collectOps(paths map[string]*PathItem) map[string]opEntry {
	out := make(map[string]opEntry)
	for path, item := range paths {
		if item == nil {
			continue
		}
		for _, mo := range item.Operations() {
			key := mo.Method + " " + path
			out[key] = opEntry{
				method: mo.Method,
				path:   path,
				params: mergeParamList(item.Parameters, mo.Op.Parameters),
				op:     mo.Op,
			}
		}
	}
	return out
}

func mergeParamList(pathParams, opParams []Parameter) []Parameter {
	out := make([]Parameter, 0, len(pathParams)+len(opParams))
	idx := make(map[string]int, len(pathParams)+len(opParams))
	for _, p := range pathParams {
		k := p.In + ":" + strings.ToLower(p.Name)
		idx[k] = len(out)
		out = append(out, p)
	}
	for _, p := range opParams {
		k := p.In + ":" + strings.ToLower(p.Name)
		if i, ok := idx[k]; ok {
			out[i] = p
		} else {
			idx[k] = len(out)
			out = append(out, p)
		}
	}
	return out
}

func resolveMediaTypeRef(doc *Document, mt *MediaType) *MediaType {
	if mt == nil {
		return nil
	}
	if strings.HasPrefix(mt.Ref, "#/components/mediaTypes/") && doc != nil && doc.Components != nil {
		name := strings.TrimPrefix(mt.Ref, "#/components/mediaTypes/")
		if target := doc.Components.MediaTypes[name]; target != nil {
			return target
		}
	}
	return mt
}

func diffOperations(oldDoc, newDoc *Document, out *[]Change) {
	oldOps := collectOps(oldDoc.Paths)
	newOps := collectOps(newDoc.Paths)

	for key, oldE := range oldOps {
		newE, ok := newOps[key]
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "operation",
				Target:   key,
				Detail:   fmt.Sprintf("operation %q removed", EffectiveOperationID(oldE.method, oldE.path, oldE.op.OperationID)),
			})
			continue
		}

		oldID := EffectiveOperationID(oldE.method, oldE.path, oldE.op.OperationID)
		newID := EffectiveOperationID(newE.method, newE.path, newE.op.OperationID)
		if oldID != newID {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "operation",
				Target:   key,
				Detail:   fmt.Sprintf("operationId changed from %q to %q", oldID, newID),
			})
		}

		diffOpSecurity(key, oldDoc.Security, oldE.op.Security, newDoc.Security, newE.op.Security, out)
		diffParams(key, oldE.params, newE.params, out)
		diffRequestBody(key, oldDoc, oldE.op.RequestBody, newDoc, newE.op.RequestBody, out)
		diffResponses(key, oldDoc, oldE.op.Responses, newDoc, newE.op.Responses, out)
	}

	for key, newE := range newOps {
		if _, ok := oldOps[key]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "operation",
				Target:   key,
				Detail:   fmt.Sprintf("operation %q added", EffectiveOperationID(newE.method, newE.path, newE.op.OperationID)),
			})
		}
	}
}

func effectiveSecuritySchemes(docSec []map[string][]string, opSec *[]map[string][]string) (required bool, schemes []string) {
	var reqs []map[string][]string
	if opSec != nil {
		if len(*opSec) == 0 {
			return false, nil
		}
		reqs = *opSec
	} else if len(docSec) > 0 {
		reqs = docSec
	} else {
		return false, nil
	}
	seen := make(map[string]bool)
	for _, r := range reqs {
		if len(r) == 0 {
			return false, nil
		}
		for k := range r {
			if !seen[k] {
				seen[k] = true
				schemes = append(schemes, k)
			}
		}
	}
	if len(schemes) == 0 {
		return false, nil
	}
	sort.Strings(schemes)
	return true, schemes
}

func diffOpSecurity(opKey string, oldDocSec []map[string][]string, oldOpSec *[]map[string][]string, newDocSec []map[string][]string, newOpSec *[]map[string][]string, out *[]Change) {
	oldReq, oldSchemes := effectiveSecuritySchemes(oldDocSec, oldOpSec)
	newReq, newSchemes := effectiveSecuritySchemes(newDocSec, newOpSec)
	switch {
	case !oldReq && newReq:
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: true,
			Scope:    "security",
			Target:   opKey,
			Detail:   fmt.Sprintf("authentication required (%s)", strings.Join(newSchemes, ", ")),
		})
	case oldReq && !newReq:
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: false,
			Scope:    "security",
			Target:   opKey,
			Detail:   "endpoint became public",
		})
	case oldReq && newReq && strings.Join(oldSchemes, "|") != strings.Join(newSchemes, "|"):
		newSet := make(map[string]bool, len(newSchemes))
		for _, s := range newSchemes {
			newSet[s] = true
		}
		breaking := false
		for _, s := range oldSchemes {
			if !newSet[s] {
				breaking = true
				break
			}
		}
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: breaking,
			Scope:    "security",
			Target:   opKey,
			Detail:   fmt.Sprintf("security schemes changed from [%s] to [%s]", strings.Join(oldSchemes, ", "), strings.Join(newSchemes, ", ")),
		})
	}
}

func diffParams(opKey string, oldParams, newParams []Parameter, out *[]Change) {
	oldMap := make(map[string]Parameter, len(oldParams))
	for _, p := range oldParams {
		oldMap[p.In+":"+p.Name] = p
	}
	newMap := make(map[string]Parameter, len(newParams))
	for _, p := range newParams {
		newMap[p.In+":"+p.Name] = p
	}

	for k, op := range oldMap {
		np, ok := newMap[k]
		target := opKey + " (" + op.In + " " + op.Name + ")"
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "parameter",
				Target:   target,
				Detail:   "parameter removed",
			})
			continue
		}
		oldReq := op.Required || op.In == "path"
		newReq := np.Required || np.In == "path"
		if !oldReq && newReq {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "parameter",
				Target:   target,
				Detail:   "parameter became required",
			})
		} else if oldReq && !newReq {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: false,
				Scope:    "parameter",
				Target:   target,
				Detail:   "parameter became optional",
			})
		}
		oldSig := schemaSignature(op.Schema)
		newSig := schemaSignature(np.Schema)
		if oldSig != newSig {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "parameter",
				Target:   target,
				Detail:   fmt.Sprintf("type changed from %s to %s", oldSig, newSig),
			})
		}
	}

	for k, np := range newMap {
		if _, ok := oldMap[k]; !ok {
			req := np.Required || np.In == "path"
			detail := "optional parameter added"
			if req {
				detail = "required parameter added"
			}
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: req,
				Scope:    "parameter",
				Target:   opKey + " (" + np.In + " " + np.Name + ")",
				Detail:   detail,
			})
		}
	}
}

func baseMedia(ct string) string {
	b, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(ct)), ";")
	return strings.TrimSpace(b)
}

func findMedia(doc *Document, content map[string]*MediaType, target string) *MediaType {
	if mt := content[target]; mt != nil {
		return resolveMediaTypeRef(doc, mt)
	}
	var keys []string
	for k := range content {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if baseMedia(k) == target && content[k] != nil {
			return resolveMediaTypeRef(doc, content[k])
		}
	}
	return nil
}

func primaryBodySchema(doc *Document, rb *RequestBody) *Schema {
	if rb == nil {
		return nil
	}
	for _, ct := range []string{"application/json", "multipart/form-data", "application/x-www-form-urlencoded"} {
		if mt := findMedia(doc, rb.Content, ct); mt != nil && mt.Schema != nil {
			return mt.Schema
		}
	}
	return nil
}

func diffRequestBody(opKey string, oldDoc *Document, oldRB *RequestBody, newDoc *Document, newRB *RequestBody, out *[]Change) {
	oldS := primaryBodySchema(oldDoc, oldRB)
	newS := primaryBodySchema(newDoc, newRB)

	switch {
	case oldS == nil && newS == nil:
		return
	case oldS == nil && newS != nil:
		*out = append(*out, Change{
			Kind:     ChangeAdded,
			Breaking: newRB.Required,
			Scope:    "requestBody",
			Target:   opKey,
			Detail:   "request body added",
		})
		return
	case oldS != nil && newS == nil:
		*out = append(*out, Change{
			Kind:     ChangeRemoved,
			Breaking: true,
			Scope:    "requestBody",
			Target:   opKey,
			Detail:   "request body removed",
		})
		return
	}

	if oldS.Ref == "" && newS.Ref == "" {
		oFlat := flattenObjectSchema(oldDoc, oldS)
		nFlat := flattenObjectSchema(newDoc, newS)
		if len(oFlat.Properties) > 0 || len(nFlat.Properties) > 0 {
			diffObjectProperties("requestBody", opKey, oFlat, nFlat, out)
			return
		}
	}
	oldSig := schemaSignature(oldS)
	newSig := schemaSignature(newS)
	if oldSig != newSig {
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: true,
			Scope:    "requestBody",
			Target:   opKey,
			Detail:   fmt.Sprintf("schema changed from %s to %s", oldSig, newSig),
		})
	}
}

func primaryResponseInfo(doc *Document, resps map[string]*Response) (code string, ct string, sig string) {
	inspect := func(c string, r *Response) (string, string, string) {
		if r.XUnwrapped != nil {
			return c, "envelope", schemaSignature(r.XUnwrapped)
		}
		for _, media := range []string{
			"application/json",
			"text/event-stream",
			"application/x-ndjson",
			"application/ndjson",
			"application/jsonl",
			"application/json-seq",
		} {
			if mt := findMedia(doc, r.Content, media); mt != nil {
				s := mt.ItemSchema
				if s == nil {
					s = mt.Schema
				}
				return c, media, schemaSignature(s)
			}
		}
		var cts []string
		for k := range r.Content {
			cts = append(cts, k)
		}
		sort.Strings(cts)
		if len(cts) > 0 {
			mt := resolveMediaTypeRef(doc, r.Content[cts[0]])
			norm := baseMedia(cts[0])
			if mt != nil {
				return c, norm, schemaSignature(mt.Schema)
			}
			return c, norm, "empty"
		}
		return c, "empty", "empty"
	}

	for _, c := range []string{"200", "201", "202", "204"} {
		if r := resps[c]; r != nil {
			return inspect(c, r)
		}
	}
	var codes []string
	for c := range resps {
		if len(c) == 3 && c[0] == '2' {
			codes = append(codes, c)
		}
	}
	sort.Strings(codes)
	if len(codes) > 0 {
		return inspect(codes[0], resps[codes[0]])
	}
	return "", "empty", "empty"
}

func diffResponses(opKey string, oldDoc *Document, oldResps map[string]*Response, newDoc *Document, newResps map[string]*Response, out *[]Change) {
	oldCode, oldCT, oldSig := primaryResponseInfo(oldDoc, oldResps)
	newCode, newCT, newSig := primaryResponseInfo(newDoc, newResps)

	if oldCT != newCT {
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: true,
			Scope:    "response",
			Target:   opKey,
			Detail:   fmt.Sprintf("response media type changed from %s (%s) to %s (%s)", oldCT, oldCode, newCT, newCode),
		})
		return
	}
	if oldSig != newSig {
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: true,
			Scope:    "response",
			Target:   opKey,
			Detail:   fmt.Sprintf("response schema changed from %s to %s", oldSig, newSig),
		})
	}
}

func diffWebhooks(oldDoc, newDoc *Document, out *[]Change) {
	for k := range oldDoc.Webhooks {
		if _, ok := newDoc.Webhooks[k]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "webhook",
				Target:   k,
				Detail:   "webhook removed",
			})
		}
	}
	for k := range newDoc.Webhooks {
		if _, ok := oldDoc.Webhooks[k]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "webhook",
				Target:   k,
				Detail:   "webhook added",
			})
		}
	}
}
