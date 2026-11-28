package openapi

import "strings"

// Pass 2: OpenAPI 3.0 -> OpenAPI 3.2.1.
func upgrade30To32(root map[string]any) {
	if xwh, ok := root["x-webhooks"].(map[string]any); ok {
		if _, exists := root["webhooks"]; !exists {
			root["webhooks"] = xwh
		}
		delete(root, "x-webhooks")
	}
	walkDocumentSchemas(root, upgradeSchema30To32)
	promoteMultipartBinaryFiles(root)
}

func upgrade31To32(root map[string]any) {
	if xwh, ok := root["x-webhooks"].(map[string]any); ok {
		if _, exists := root["webhooks"]; !exists {
			root["webhooks"] = xwh
		}
		delete(root, "x-webhooks")
	}
	promoteMultipartBinaryFiles(root)
}

func walkDocumentSchemas(root map[string]any, fn func(map[string]any)) {
	if comp, ok := root["components"].(map[string]any); ok {
		if schemas, ok := comp["schemas"].(map[string]any); ok {
			for _, s := range schemas {
				walkSchemaNode(s, fn)
			}
		}
		if params, ok := comp["parameters"].(map[string]any); ok {
			for _, p := range params {
				if pm, ok := p.(map[string]any); ok {
					walkSchemaNode(pm["schema"], fn)
					walkMediaMap(pm["content"], fn)
				}
			}
		}
		if rbs, ok := comp["requestBodies"].(map[string]any); ok {
			for _, rb := range rbs {
				if rbm, ok := rb.(map[string]any); ok {
					walkMediaMap(rbm["content"], fn)
				}
			}
		}
		if resps, ok := comp["responses"].(map[string]any); ok {
			for _, r := range resps {
				if rm, ok := r.(map[string]any); ok {
					walkMediaMap(rm["content"], fn)
				}
			}
		}
		if mts, ok := comp["mediaTypes"].(map[string]any); ok {
			walkMediaMap(mts, fn)
		}
	}
	for _, bucket := range []string{"paths", "webhooks"} {
		if pm, ok := root[bucket].(map[string]any); ok {
			for _, rawItem := range pm {
				walkPathItemSchemas(rawItem, fn)
			}
		}
	}
}

func walkPathItemSchemas(rawItem any, fn func(map[string]any)) {
	item, ok := rawItem.(map[string]any)
	if !ok {
		return
	}
	if params, ok := item["parameters"].([]any); ok {
		for _, p := range params {
			if pm, ok := p.(map[string]any); ok {
				walkSchemaNode(pm["schema"], fn)
				walkMediaMap(pm["content"], fn)
			}
		}
	}
	visitOp := func(rawOp any) {
		op, ok := rawOp.(map[string]any)
		if !ok {
			return
		}
		if params, ok := op["parameters"].([]any); ok {
			for _, p := range params {
				if pm, ok := p.(map[string]any); ok {
					walkSchemaNode(pm["schema"], fn)
					walkMediaMap(pm["content"], fn)
				}
			}
		}
		if rb, ok := op["requestBody"].(map[string]any); ok {
			walkMediaMap(rb["content"], fn)
		}
		if resps, ok := op["responses"].(map[string]any); ok {
			for _, r := range resps {
				if rm, ok := r.(map[string]any); ok {
					walkMediaMap(rm["content"], fn)
					walkSchemaNode(rm["x-apic-result"], fn)
				}
			}
		}
	}
	for _, verb := range []string{"get", "put", "post", "delete", "patch", "query", "options", "head"} {
		visitOp(item[verb])
	}
	if addOps, ok := item["additionalOperations"].(map[string]any); ok {
		for _, rawOp := range addOps {
			visitOp(rawOp)
		}
	}
}

func walkMediaMap(rawContent any, fn func(map[string]any)) {
	cm, ok := rawContent.(map[string]any)
	if !ok {
		return
	}
	for _, rawMT := range cm {
		if mt, ok := rawMT.(map[string]any); ok {
			walkSchemaNode(mt["schema"], fn)
			walkSchemaNode(mt["itemSchema"], fn)
		}
	}
}

func walkSchemaNode(raw any, fn func(map[string]any)) {
	s, ok := raw.(map[string]any)
	if !ok || s == nil {
		return
	}
	if props, ok := s["properties"].(map[string]any); ok {
		for _, pv := range props {
			walkSchemaNode(pv, fn)
		}
	}
	if defs, ok := s["$defs"].(map[string]any); ok {
		for _, dv := range defs {
			walkSchemaNode(dv, fn)
		}
	}
	walkSchemaNode(s["items"], fn)
	walkSchemaNode(s["additionalProperties"], fn)
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		if arr, ok := s[key].([]any); ok {
			for _, elem := range arr {
				walkSchemaNode(elem, fn)
			}
		}
	}
	fn(s)
}

func hasNoProperties(s map[string]any) bool {
	props, ok := s["properties"].(map[string]any)
	return !ok || len(props) == 0
}

func upgradeSchema30To32(s map[string]any) {
	if exMin, ok := s["exclusiveMinimum"].(bool); ok {
		if exMin {
			if minVal, hasMin := s["minimum"]; hasMin {
				s["exclusiveMinimum"] = minVal
				delete(s, "minimum")
			} else {
				delete(s, "exclusiveMinimum")
			}
		} else {
			delete(s, "exclusiveMinimum")
		}
	}
	if exMax, ok := s["exclusiveMaximum"].(bool); ok {
		if exMax {
			if maxVal, hasMax := s["maximum"]; hasMax {
				s["exclusiveMaximum"] = maxVal
				delete(s, "maximum")
			} else {
				delete(s, "exclusiveMaximum")
			}
		} else {
			delete(s, "exclusiveMaximum")
		}
	}

	if ex, hasEx := s["example"]; hasEx {
		if _, hasExamples := s["examples"]; !hasExamples {
			s["examples"] = []any{ex}
		}
		delete(s, "example")
	}

	nullable := false
	if nb, ok := s["nullable"].(bool); ok && nb {
		nullable = true
	}
	if xnb, ok := s["x-nullable"].(bool); ok && xnb {
		nullable = true
	}
	delete(s, "nullable")
	delete(s, "x-nullable")

	if !nullable {
		return
	}

	if allOf, ok := s["allOf"].([]any); ok && len(allOf) == 1 && hasNoProperties(s) {
		if elem, ok := allOf[0].(map[string]any); ok && elem["$ref"] != nil {
			delete(s, "allOf")
			s["anyOf"] = []any{
				elem,
				map[string]any{"type": "null"},
			}
			return
		}
	}

	if ref, ok := s["$ref"].(string); ok && ref != "" {
		delete(s, "$ref")
		s["anyOf"] = []any{
			map[string]any{"$ref": ref},
			map[string]any{"type": "null"},
		}
		return
	}

	for _, comb := range []string{"oneOf", "anyOf"} {
		if arr, ok := s[comb].([]any); ok && len(arr) > 0 {
			hasNull := false
			for _, b := range arr {
				if bm, ok := b.(map[string]any); ok && bm["type"] == "null" {
					hasNull = true
					break
				}
			}
			if !hasNull {
				s[comb] = append(arr, map[string]any{"type": "null"})
			}
			return
		}
	}

	switch tv := s["type"].(type) {
	case string:
		if tv != "" && tv != "null" {
			s["type"] = []any{tv, "null"}
		} else {
			s["type"] = "null"
		}
	case []any:
		hasNull := false
		for _, tok := range tv {
			if tok == "null" {
				hasNull = true
				break
			}
		}
		if !hasNull {
			s["type"] = append(tv, "null")
		}
	}
}

func promoteMultipartBinaryFiles(root map[string]any) {
	var schemas map[string]any
	if comp, ok := root["components"].(map[string]any); ok {
		schemas, _ = comp["schemas"].(map[string]any)
	}

	needsSharedFile := false
	var markBinary func(raw any)
	markBinary = func(raw any) {
		s, ok := raw.(map[string]any)
		if !ok || s == nil {
			return
		}
		if ref, _ := s["$ref"].(string); strings.HasPrefix(ref, "#/components/schemas/") && schemas != nil {
			tName := strings.TrimPrefix(ref, "#/components/schemas/")
			if target, ok := schemas[tName].(map[string]any); ok {
				if isBinaryFileSchemaMap(target) {
					target["x-apic-kind"] = "file"
				}
			}
			return
		}
		if isBinaryFileSchemaMap(s) {
			s["x-apic-kind"] = "file"
			needsSharedFile = true
			return
		}
		if props, ok := s["properties"].(map[string]any); ok {
			for _, pv := range props {
				markBinary(pv)
			}
		}
		markBinary(s["items"])
		markBinary(s["additionalProperties"])
		for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
			if arr, ok := s[comb].([]any); ok {
				for _, elem := range arr {
					markBinary(elem)
				}
			}
		}
	}

	visitContent := func(rawContent any) {
		cm, ok := rawContent.(map[string]any)
		if !ok {
			return
		}
		for ct, rawMT := range cm {
			if baseMedia(ct) == "multipart/form-data" {
				if mt, ok := rawMT.(map[string]any); ok {
					markBinary(mt["schema"])
				}
			}
		}
	}

	if comp, ok := root["components"].(map[string]any); ok {
		if rbs, ok := comp["requestBodies"].(map[string]any); ok {
			for _, rb := range rbs {
				if rbm, ok := rb.(map[string]any); ok {
					visitContent(rbm["content"])
				}
			}
		}
	}
	if paths, ok := root["paths"].(map[string]any); ok {
		for _, rawItem := range paths {
			item, ok := rawItem.(map[string]any)
			if !ok {
				continue
			}
			for _, verb := range []string{"get", "put", "post", "delete", "patch", "query"} {
				if op, ok := item[verb].(map[string]any); ok {
					if rb, ok := op["requestBody"].(map[string]any); ok {
						visitContent(rb["content"])
					}
				}
			}
			if addOps, ok := item["additionalOperations"].(map[string]any); ok {
				for _, rawOp := range addOps {
					if op, ok := rawOp.(map[string]any); ok {
						if rb, ok := op["requestBody"].(map[string]any); ok {
							visitContent(rb["content"])
						}
					}
				}
			}
		}
	}

	if needsSharedFile {
		comp := ensureComponents(root)
		sc, ok := comp["schemas"].(map[string]any)
		if !ok || sc == nil {
			sc = make(map[string]any)
			comp["schemas"] = sc
		}
		if _, exists := sc["InputFile"]; !exists {
			sc["InputFile"] = map[string]any{
				"type":        "string",
				"format":      "binary",
				"x-apic-kind": "file",
			}
		}
	}
}

func isBinaryFileSchemaMap(s map[string]any) bool {
	if s["x-apic-kind"] == "file" {
		return true
	}
	if fmtStr, _ := s["format"].(string); fmtStr == "binary" {
		return true
	}
	if cmt, _ := s["contentMediaType"].(string); cmt == "application/octet-stream" {
		return true
	}
	return false
}
