package openapi

import (
	"sort"
	"strings"
)

// clampMapTo31 down-levels OpenAPI 3.2-only constructs for external tools requiring strict 3.1.x.
func clampMapTo31(root map[string]any) {
	delete(root, "$self")

	if tags, ok := root["tags"].([]any); ok {
		for _, rawT := range tags {
			if tm, ok := rawT.(map[string]any); ok {
				delete(tm, "summary")
				delete(tm, "parent")
				delete(tm, "kind")
			}
		}
	}
	if servers, ok := root["servers"].([]any); ok {
		for _, rawS := range servers {
			if sm, ok := rawS.(map[string]any); ok {
				delete(sm, "name")
			}
		}
	}
	if comp, ok := root["components"].(map[string]any); ok {
		if mts, ok := comp["mediaTypes"].(map[string]any); ok {
			inlineMediaTypeRefs(root, mts)
			delete(comp, "mediaTypes")
		}
		if sec, ok := comp["securitySchemes"].(map[string]any); ok {
			for _, rawS := range sec {
				if sm, ok := rawS.(map[string]any); ok {
					delete(sm, "deprecated")
					delete(sm, "oauth2MetadataUrl")
				}
			}
		}
	}

	walkDocumentSchemas(root, func(s map[string]any) {
		if disc, ok := s["discriminator"].(map[string]any); ok {
			delete(disc, "defaultMapping")
		}
	})

	for _, bucket := range []string{"paths", "webhooks"} {
		pm, ok := root[bucket].(map[string]any)
		if !ok {
			continue
		}
		for _, rawItem := range pm {
			item, ok := rawItem.(map[string]any)
			if !ok {
				continue
			}
			delete(item, "query")
			delete(item, "additionalOperations")
			for _, verb := range []string{"get", "put", "post", "delete", "patch", "options", "head"} {
				op, ok := item[verb].(map[string]any)
				if !ok {
					continue
				}
				if resps, ok := op["responses"].(map[string]any); ok {
					var codes []string
					for c := range resps {
						codes = append(codes, c)
					}
					sort.Strings(codes)
					for _, c := range codes {
						if rm, ok := resps[c].(map[string]any); ok {
							delete(rm, "summary")
							if desc, _ := rm["description"].(string); desc == "" {
								rm["description"] = "Response " + c
							}
							clampContentMapTo31(rm["content"])
						}
					}
				}
				if rb, ok := op["requestBody"].(map[string]any); ok {
					clampContentMapTo31(rb["content"])
				}
			}
		}
	}
}

func inlineMediaTypeRefs(v any, mts map[string]any) {
	switch node := v.(type) {
	case map[string]any:
		if ref, ok := node["$ref"].(string); ok && strings.HasPrefix(ref, "#/components/mediaTypes/") {
			name := strings.TrimPrefix(ref, "#/components/mediaTypes/")
			if target, ok := mts[name].(map[string]any); ok {
				delete(node, "$ref")
				for k, tv := range target {
					node[k] = tv
				}
			}
		}
		for _, child := range node {
			inlineMediaTypeRefs(child, mts)
		}
	case []any:
		for _, elem := range node {
			inlineMediaTypeRefs(elem, mts)
		}
	}
}

func clampContentMapTo31(rawContent any) {
	cm, ok := rawContent.(map[string]any)
	if !ok {
		return
	}
	for _, rawMT := range cm {
		mt, ok := rawMT.(map[string]any)
		if !ok {
			continue
		}
		if is, hasItem := mt["itemSchema"]; hasItem {
			if _, hasSchema := mt["schema"]; !hasSchema {
				mt["schema"] = is
			}
			delete(mt, "itemSchema")
		}
	}
}
