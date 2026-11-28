package openapi

import (
	"fmt"
	"sort"
	"strings"
)

type ChangeKind string

const (
	ChangeAdded    ChangeKind = "added"
	ChangeRemoved  ChangeKind = "removed"
	ChangeModified ChangeKind = "modified"
)

type Change struct {
	Kind     ChangeKind `json:"kind"`
	Breaking bool       `json:"breaking"`
	Scope    string     `json:"scope"`
	Target   string     `json:"target"`
	Detail   string     `json:"detail"`
}

type DiffReport struct {
	OldVersion string   `json:"oldVersion,omitempty"`
	NewVersion string   `json:"newVersion,omitempty"`
	Changes    []Change `json:"changes,omitempty"`
}

func (r DiffReport) BreakingCount() int {
	n := 0
	for _, c := range r.Changes {
		if c.Breaking {
			n++
		}
	}
	return n
}

func (r DiffReport) HasBreaking() bool {
	return r.BreakingCount() > 0
}

func (r DiffReport) String() string {
	var b strings.Builder
	if r.OldVersion != "" || r.NewVersion != "" {
		fmt.Fprintf(&b, "OpenAPI diff (%s -> %s)\n", r.OldVersion, r.NewVersion)
	}
	if len(r.Changes) == 0 {
		b.WriteString("No API changes detected.\n")
		return b.String()
	}

	var breaking, nonBreaking []Change
	for _, c := range r.Changes {
		if c.Breaking {
			breaking = append(breaking, c)
		} else {
			nonBreaking = append(nonBreaking, c)
		}
	}

	if len(breaking) > 0 {
		fmt.Fprintf(&b, "\nBreaking changes (%d):\n", len(breaking))
		for _, c := range breaking {
			fmt.Fprintf(&b, "  ! [%s] %s %s: %s\n", c.Kind, c.Scope, c.Target, c.Detail)
		}
	}
	if len(nonBreaking) > 0 {
		fmt.Fprintf(&b, "\nNon-breaking changes (%d):\n", len(nonBreaking))
		for _, c := range nonBreaking {
			prefix := "+"
			if c.Kind == ChangeModified {
				prefix = "~"
			}
			fmt.Fprintf(&b, "  %s [%s] %s %s: %s\n", prefix, c.Kind, c.Scope, c.Target, c.Detail)
		}
	}
	return b.String()
}

// Diff computes a deterministic semantic diff between two OpenAPI 3.1.0 documents.
func Diff(oldDoc, newDoc *Document) DiffReport {
	var rep DiffReport
	if oldDoc != nil {
		rep.OldVersion = oldDoc.Info.Version
	}
	if newDoc != nil {
		rep.NewVersion = newDoc.Info.Version
	}
	if oldDoc == nil || newDoc == nil {
		return rep
	}

	var changes []Change
	diffOperations(oldDoc, newDoc, &changes)
	diffWebhooks(oldDoc, newDoc, &changes)
	diffSchemas(oldDoc, newDoc, &changes)
	diffSecuritySchemes(oldDoc, newDoc, &changes)

	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Breaking != changes[j].Breaking {
			return changes[i].Breaking
		}
		if changes[i].Scope != changes[j].Scope {
			return changes[i].Scope < changes[j].Scope
		}
		if changes[i].Target != changes[j].Target {
			return changes[i].Target < changes[j].Target
		}
		if changes[i].Kind != changes[j].Kind {
			return changes[i].Kind < changes[j].Kind
		}
		return changes[i].Detail < changes[j].Detail
	})
	rep.Changes = changes
	return rep
}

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
		diffResponses(key, oldE.op.Responses, newE.op.Responses, out)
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

func findMedia(content map[string]*MediaType, target string) *MediaType {
	if mt := content[target]; mt != nil {
		return mt
	}
	var keys []string
	for k := range content {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if baseMedia(k) == target && content[k] != nil {
			return content[k]
		}
	}
	return nil
}

func primaryBodySchema(rb *RequestBody) *Schema {
	if rb == nil {
		return nil
	}
	for _, ct := range []string{"application/json", "multipart/form-data"} {
		if mt := findMedia(rb.Content, ct); mt != nil && mt.Schema != nil {
			return mt.Schema
		}
	}
	return nil
}

func diffRequestBody(opKey string, oldDoc *Document, oldRB *RequestBody, newDoc *Document, newRB *RequestBody, out *[]Change) {
	oldS := primaryBodySchema(oldRB)
	newS := primaryBodySchema(newRB)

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

func primaryResponseInfo(resps map[string]*Response) (code string, ct string, sig string) {
	inspect := func(c string, r *Response) (string, string, string) {
		if r.XUnwrapped != nil {
			return c, "envelope", schemaSignature(r.XUnwrapped)
		}
		for _, media := range []string{"application/json", "text/event-stream", "application/x-ndjson", "application/ndjson"} {
			if mt := findMedia(r.Content, media); mt != nil {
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
			mt := r.Content[cts[0]]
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

func diffResponses(opKey string, oldResps, newResps map[string]*Response, out *[]Change) {
	oldCode, oldCT, oldSig := primaryResponseInfo(oldResps)
	newCode, newCT, newSig := primaryResponseInfo(newResps)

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
