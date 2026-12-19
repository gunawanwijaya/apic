package openapi

import (
	"fmt"
	"sort"
	"strings"
)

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

func primaryBodyInfo(doc *Document, rb *RequestBody) (string, *Schema) {
	if rb == nil {
		return "", nil
	}
	for _, ct := range []string{"application/json", "application/xml", "application/soap+xml", "multipart/form-data", "application/x-www-form-urlencoded", "text/plain"} {
		if mt := findMedia(doc, rb.Content, ct); mt != nil {
			if mt.Schema != nil {
				return ct, mt.Schema
			}
			if ct == "text/plain" {
				return ct, &Schema{Type: "string"}
			}
		}
	}
	return "", nil
}

func diffRequestBody(opKey string, oldDoc *Document, oldRB *RequestBody, newDoc *Document, newRB *RequestBody, out *[]Change) {
	oldCT, oldS := primaryBodyInfo(oldDoc, oldRB)
	newCT, newS := primaryBodyInfo(newDoc, newRB)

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

	if oldCT != newCT {
		*out = append(*out, Change{
			Kind:     ChangeModified,
			Breaking: true,
			Scope:    "requestBody",
			Target:   opKey,
			Detail:   fmt.Sprintf("media type changed from %s to %s", oldCT, newCT),
		})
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

func primaryResponseInfo(doc *Document, resps map[string]*Response) (code string, ct string, sig string, hdrs map[string]*Header) {
	inspect := func(c string, r *Response) (string, string, string, map[string]*Header) {
		if r.XUnwrapped != nil {
			return c, "envelope", schemaSignature(r.XUnwrapped), r.Headers
		}
		for _, media := range []string{
			"application/json",
			"application/xml",
			"application/soap+xml",
			"text/plain",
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
				if s == nil && media == "text/plain" {
					return c, media, "string", r.Headers
				}
				return c, media, schemaSignature(s), r.Headers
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
				return c, norm, schemaSignature(mt.Schema), r.Headers
			}
			return c, norm, "empty", r.Headers
		}
		return c, "empty", "empty", r.Headers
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
	return "", "empty", "empty", nil
}

func errorResponseMediaInfo(doc *Document, r *Response) (ct string, sig string) {
	if r == nil || len(r.Content) == 0 {
		return "", "empty"
	}
	for _, media := range []string{"application/problem+json", "application/json", "application/xml", "application/soap+xml"} {
		if mt := findMedia(doc, r.Content, media); mt != nil {
			if mt.Schema == nil && media == "application/problem+json" {
				return media, "problem"
			}
			return media, schemaSignature(mt.Schema)
		}
	}
	var cts []string
	for k := range r.Content {
		cts = append(cts, k)
	}
	sort.Strings(cts)
	for _, k := range cts {
		bm := baseMedia(k)
		if strings.HasSuffix(bm, "+json") {
			if mt := resolveMediaTypeRef(doc, r.Content[k]); mt != nil {
				return bm, schemaSignature(mt.Schema)
			}
		}
	}
	return "", "empty"
}

func isErrorStatusKey(code string) bool {
	c := strings.TrimSpace(code)
	if strings.EqualFold(c, "default") {
		return true
	}
	return len(c) == 3 && c[0] != '2'
}

func diffErrorResponses(opKey string, oldDoc *Document, oldResps map[string]*Response, newDoc *Document, newResps map[string]*Response, out *[]Change) {
	collect := func(doc *Document, resps map[string]*Response) map[string][2]string {
		m := make(map[string][2]string)
		for code, r := range resps {
			if !isErrorStatusKey(code) {
				continue
			}
			ct, sig := errorResponseMediaInfo(doc, r)
			if ct == "" {
				continue
			}
			m[strings.ToUpper(strings.TrimSpace(code))] = [2]string{ct, sig}
		}
		return m
	}
	oldErrs := collect(oldDoc, oldResps)
	newErrs := collect(newDoc, newResps)

	for code, oi := range oldErrs {
		target := opKey + " (error " + code + ")"
		ni, ok := newErrs[code]
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "errorResponse",
				Target:   target,
				Detail:   fmt.Sprintf("typed error response (%s) removed", oi[1]),
			})
			continue
		}
		if oi[0] != ni[0] {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "errorResponse",
				Target:   target,
				Detail:   fmt.Sprintf("media type changed from %s to %s", oi[0], ni[0]),
			})
		}
		if oi[1] != ni[1] {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "errorResponse",
				Target:   target,
				Detail:   fmt.Sprintf("schema changed from %s to %s", oi[1], ni[1]),
			})
		}
	}
	for code, ni := range newErrs {
		if _, ok := oldErrs[code]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "errorResponse",
				Target:   opKey + " (error " + code + ")",
				Detail:   fmt.Sprintf("typed error response added (%s, %s)", ni[0], ni[1]),
			})
		}
	}
}

func diffResponses(opKey string, oldDoc *Document, oldResps map[string]*Response, newDoc *Document, newResps map[string]*Response, out *[]Change) {
	oldCode, oldCT, oldSig, oldHdrs := primaryResponseInfo(oldDoc, oldResps)
	newCode, newCT, newSig, newHdrs := primaryResponseInfo(newDoc, newResps)

	diffResponseHeaders(opKey, oldHdrs, newHdrs, out)
	diffErrorResponses(opKey, oldDoc, oldResps, newDoc, newResps, out)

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

func diffResponseHeaders(opKey string, oldHdrs, newHdrs map[string]*Header, out *[]Change) {
	type hdrEntry struct {
		name string
		h    *Header
	}
	oldMap := make(map[string]hdrEntry, len(oldHdrs))
	for k, h := range oldHdrs {
		if h != nil {
			oldMap[strings.ToLower(k)] = hdrEntry{name: k, h: h}
		}
	}
	newMap := make(map[string]hdrEntry, len(newHdrs))
	for k, h := range newHdrs {
		if h != nil {
			newMap[strings.ToLower(k)] = hdrEntry{name: k, h: h}
		}
	}

	for lk, oh := range oldMap {
		nh, ok := newMap[lk]
		target := opKey + " (response header " + oh.name + ")"
		if !ok {
			*out = append(*out, Change{
				Kind:     ChangeRemoved,
				Breaking: true,
				Scope:    "responseHeader",
				Target:   target,
				Detail:   "response header removed",
			})
			continue
		}
		oldSig := schemaSignature(oh.h.Schema)
		newSig := schemaSignature(nh.h.Schema)
		if oldSig != newSig {
			*out = append(*out, Change{
				Kind:     ChangeModified,
				Breaking: true,
				Scope:    "responseHeader",
				Target:   target,
				Detail:   fmt.Sprintf("type changed from %s to %s", oldSig, newSig),
			})
		}
	}
	for lk, nh := range newMap {
		if _, ok := oldMap[lk]; !ok {
			*out = append(*out, Change{
				Kind:     ChangeAdded,
				Breaking: false,
				Scope:    "responseHeader",
				Target:   opKey + " (response header " + nh.name + ")",
				Detail:   "response header added",
			})
		}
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
