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
	capHint := max(len(pathParams), len(opParams))
	out := make([]Parameter, 0, capHint)
	idx := make(map[string]int, capHint)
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
		diffParams(key, oldDoc, oldE.params, newDoc, newE.params, out)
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

func paramEffectiveSchema(doc *Document, p Parameter) *Schema {
	if p.Schema != nil {
		return p.Schema
	}
	if len(p.Content) == 0 {
		return nil
	}
	if mt := findMedia(doc, p.Content, "application/x-www-form-urlencoded"); mt != nil && mt.Schema != nil {
		return mt.Schema
	}
	var cts []string
	for k := range p.Content {
		cts = append(cts, k)
	}
	sort.Strings(cts)
	for _, ct := range cts {
		if mt := resolveMediaTypeRef(doc, p.Content[ct]); mt != nil && mt.Schema != nil {
			return mt.Schema
		}
	}
	return nil
}

func paramWireStyle(p Parameter) (style string, explode bool) {
	style = p.Style
	if style == "" {
		switch p.In {
		case "path", "header":
			style = "simple"
		default:
			style = "form"
		}
	}
	if p.Explode != nil {
		explode = *p.Explode
	} else {
		explode = style == "form"
	}
	return style, explode
}

func diffParams(opKey string, oldDoc *Document, oldParams []Parameter, newDoc *Document, newParams []Parameter, out *[]Change) {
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
		oldS := paramEffectiveSchema(oldDoc, op)
		newS := paramEffectiveSchema(newDoc, np)
		oldSig := schemaSignature(oldS)
		newSig := schemaSignature(newS)
		if oldSig != newSig {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "parameter",
				Target:   target,
				Detail:   fmt.Sprintf("type changed from %s to %s", oldSig, newSig),
			})
		}
		if oldS != nil && newS != nil && oldS.Type == "array" && newS.Type == "array" {
			oStyle, oExp := paramWireStyle(op)
			nStyle, nExp := paramWireStyle(np)
			if oStyle != nStyle || oExp != nExp {
				*out = append(*out, Change{
					Kind:     ChangeModified,
					Breaking: true,
					Scope:    "parameter",
					Target:   target,
					Detail:   fmt.Sprintf("serialization changed from (%s, explode=%t) to (%s, explode=%t)", oStyle, oExp, nStyle, nExp),
				})
			}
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
