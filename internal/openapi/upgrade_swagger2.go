package openapi

import "strings"

// Pass 1: Swagger 2.0 -> OpenAPI 3.0 structure.
func upgradeSwagger2To30(root map[string]any) {
	delete(root, "swagger")
	root["openapi"] = "3.0.3"

	host, _ := root["host"].(string)
	basePath, _ := root["basePath"].(string)
	schemes := toStringSlice(root["schemes"])
	delete(root, "host")
	delete(root, "basePath")
	delete(root, "schemes")

	if host != "" || basePath != "" {
		if len(schemes) == 0 {
			if host != "" {
				schemes = []string{"https"}
			} else {
				schemes = []string{""}
			}
		}
		if basePath == "" {
			basePath = "/"
		} else if !strings.HasPrefix(basePath, "/") {
			basePath = "/" + basePath
		}
		var servers []any
		for _, sc := range schemes {
			var u string
			if host != "" {
				if sc == "" {
					sc = "https"
				}
				u = sc + "://" + host + strings.TrimRight(basePath, "/")
			} else {
				u = basePath
			}
			if u == "" {
				u = "/"
			}
			servers = append(servers, map[string]any{"url": u})
		}
		if len(servers) > 0 {
			root["servers"] = servers
		}
	}

	globalConsumes := toStringSlice(root["consumes"])
	globalProduces := toStringSlice(root["produces"])
	delete(root, "consumes")
	delete(root, "produces")

	if defs, ok := root["definitions"].(map[string]any); ok && len(defs) > 0 {
		comp := ensureComponents(root)
		comp["schemas"] = defs
	}
	delete(root, "definitions")

	if params, ok := root["parameters"].(map[string]any); ok && len(params) > 0 {
		converted := make(map[string]any, len(params))
		for k, v := range params {
			if pm, ok := v.(map[string]any); ok {
				if np, isBody := convertSwagger2Param(pm); !isBody && np != nil {
					converted[k] = np
				}
			}
		}
		if len(converted) > 0 {
			comp := ensureComponents(root)
			comp["parameters"] = converted
		}
	}
	delete(root, "parameters")

	if resps, ok := root["responses"].(map[string]any); ok && len(resps) > 0 {
		converted := make(map[string]any, len(resps))
		for k, v := range resps {
			if rm, ok := v.(map[string]any); ok {
				converted[k] = convertSwagger2Response(rm, globalProduces)
			}
		}
		comp := ensureComponents(root)
		comp["responses"] = converted
	}
	delete(root, "responses")

	if secDefs, ok := root["securityDefinitions"].(map[string]any); ok && len(secDefs) > 0 {
		converted := make(map[string]any, len(secDefs))
		for k, v := range secDefs {
			sm, ok := v.(map[string]any)
			if !ok {
				continue
			}
			t, _ := sm["type"].(string)
			switch t {
			case "basic":
				ns := map[string]any{
					"type":   "http",
					"scheme": "basic",
				}
				if d, ok := sm["description"]; ok {
					ns["description"] = d
				}
				converted[k] = ns
			case "oauth2":
				ns := map[string]any{"type": "oauth2"}
				if d, ok := sm["description"]; ok {
					ns["description"] = d
				}
				flowName, _ := sm["flow"].(string)
				flowObj := map[string]any{}
				if au, ok := sm["authorizationUrl"]; ok {
					flowObj["authorizationUrl"] = au
				}
				if tu, ok := sm["tokenUrl"]; ok {
					flowObj["tokenUrl"] = tu
				}
				if scopes, ok := sm["scopes"].(map[string]any); ok {
					flowObj["scopes"] = scopes
				} else {
					flowObj["scopes"] = map[string]any{}
				}
				oasFlow := flowName
				switch flowName {
				case "accessCode":
					oasFlow = "authorizationCode"
				case "application":
					oasFlow = "clientCredentials"
				}
				if oasFlow != "" {
					ns["flows"] = map[string]any{oasFlow: flowObj}
				}
				converted[k] = ns
			default:
				converted[k] = sm
			}
		}
		comp := ensureComponents(root)
		comp["securitySchemes"] = converted
	}
	delete(root, "securityDefinitions")

	if paths, ok := root["paths"].(map[string]any); ok {
		for _, rawItem := range paths {
			item, ok := rawItem.(map[string]any)
			if !ok {
				continue
			}
			if rawP, ok := item["parameters"].([]any); ok {
				var kept []any
				for _, rp := range rawP {
					if pm, ok := rp.(map[string]any); ok {
						if np, isBody := convertSwagger2Param(pm); !isBody && np != nil {
							kept = append(kept, np)
						}
					}
				}
				if len(kept) > 0 {
					item["parameters"] = kept
				} else {
					delete(item, "parameters")
				}
			}
			for _, verb := range []string{"get", "put", "post", "delete", "patch", "options", "head"} {
				if op, ok := item[verb].(map[string]any); ok {
					convertSwagger2Operation(op, globalConsumes, globalProduces)
				}
			}
		}
	}

	rewriteSwagger2Refs(root)
}

func convertSwagger2Operation(op map[string]any, globalConsumes, globalProduces []string) {
	consumes := toStringSlice(op["consumes"])
	if len(consumes) == 0 {
		consumes = globalConsumes
	}
	produces := toStringSlice(op["produces"])
	if len(produces) == 0 {
		produces = globalProduces
	}
	delete(op, "consumes")
	delete(op, "produces")
	delete(op, "schemes")

	var keptParams []any
	var bodyParam map[string]any
	var formParams []map[string]any
	hasFileForm := false

	if rawParams, ok := op["parameters"].([]any); ok {
		for _, rp := range rawParams {
			pm, ok := rp.(map[string]any)
			if !ok {
				continue
			}
			inLoc, _ := pm["in"].(string)
			switch inLoc {
			case "body":
				bodyParam = pm
			case "formData":
				formParams = append(formParams, pm)
				if t, _ := pm["type"].(string); t == "file" {
					hasFileForm = true
				}
			default:
				if np, _ := convertSwagger2Param(pm); np != nil {
					keptParams = append(keptParams, np)
				}
			}
		}
	}
	if len(keptParams) > 0 {
		op["parameters"] = keptParams
	} else {
		delete(op, "parameters")
	}

	if bodyParam != nil {
		cts := consumes
		if len(cts) == 0 {
			cts = []string{"application/json"}
		}
		schema, _ := bodyParam["schema"].(map[string]any)
		if schema == nil {
			schema = map[string]any{"type": "object"}
		}
		content := make(map[string]any, len(cts))
		for _, ct := range cts {
			content[ct] = map[string]any{"schema": schema}
		}
		rb := map[string]any{"content": content}
		if req, ok := bodyParam["required"].(bool); ok && req {
			rb["required"] = true
		}
		if desc, ok := bodyParam["description"].(string); ok && desc != "" {
			rb["description"] = desc
		}
		op["requestBody"] = rb
	} else if len(formParams) > 0 {
		props := make(map[string]any, len(formParams))
		var order []any
		var reqList []any
		for _, fp := range formParams {
			name, _ := fp["name"].(string)
			if name == "" {
				continue
			}
			order = append(order, name)
			if r, ok := fp["required"].(bool); ok && r {
				reqList = append(reqList, name)
			}
			ps := extractSwagger2InlineSchema(fp)
			if desc, ok := fp["description"].(string); ok && desc != "" {
				ps["description"] = desc
			}
			props[name] = ps
		}
		bodySchema := map[string]any{
			"type":                  "object",
			"properties":            props,
			"x-apic-property-order": order,
		}
		if len(reqList) > 0 {
			bodySchema["required"] = reqList
		}
		media := "application/x-www-form-urlencoded"
		if hasFileForm || slicesContainsFold(consumes, "multipart/form-data") {
			media = "multipart/form-data"
		}
		op["requestBody"] = map[string]any{
			"required": len(reqList) > 0,
			"content": map[string]any{
				media: map[string]any{"schema": bodySchema},
			},
		}
	}

	if resps, ok := op["responses"].(map[string]any); ok {
		for code, rv := range resps {
			if rm, ok := rv.(map[string]any); ok {
				resps[code] = convertSwagger2Response(rm, produces)
			}
		}
	}
}

func convertSwagger2Param(pm map[string]any) (map[string]any, bool) {
	if _, hasRef := pm["$ref"]; hasRef {
		return pm, false
	}
	inLoc, _ := pm["in"].(string)
	if inLoc == "body" || inLoc == "formData" {
		return nil, true
	}
	out := map[string]any{
		"name": pm["name"],
		"in":   inLoc,
	}
	if desc, ok := pm["description"]; ok {
		out["description"] = desc
	}
	if req, ok := pm["required"].(bool); ok && (req || inLoc == "path") {
		out["required"] = true
	} else if inLoc == "path" {
		out["required"] = true
	}
	if cf, _ := pm["collectionFormat"].(string); cf != "" {
		switch cf {
		case "multi":
			out["style"] = "form"
			out["explode"] = true
		case "csv":
			out["style"] = "form"
			out["explode"] = false
		case "ssv":
			out["style"] = "spaceDelimited"
			out["explode"] = false
		case "pipes":
			out["style"] = "pipeDelimited"
			out["explode"] = false
		}
	}
	if existingSchema, ok := pm["schema"].(map[string]any); ok {
		out["schema"] = existingSchema
	} else {
		out["schema"] = extractSwagger2InlineSchema(pm)
	}
	return out, false
}

func extractSwagger2InlineSchema(src map[string]any) map[string]any {
	s := make(map[string]any)
	t, _ := src["type"].(string)
	if t == "file" {
		s["type"] = "string"
		s["format"] = "binary"
		s["x-apic-kind"] = "file"
		return s
	}
	if t != "" {
		s["type"] = t
	}
	for _, k := range []string{"format", "enum", "default", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "items", "nullable", "x-nullable"} {
		if v, ok := src[k]; ok {
			s[k] = v
		}
	}
	if len(s) == 0 {
		s["type"] = "string"
	}
	return s
}

func convertSwagger2Response(rm map[string]any, produces []string) map[string]any {
	if _, hasRef := rm["$ref"]; hasRef {
		return rm
	}
	out := make(map[string]any)
	if desc, ok := rm["description"]; ok {
		out["description"] = desc
	}
	if hdrs, ok := rm["headers"].(map[string]any); ok && len(hdrs) > 0 {
		nh := make(map[string]any, len(hdrs))
		for hk, hv := range hdrs {
			if hm, ok := hv.(map[string]any); ok {
				entry := make(map[string]any)
				if d, ok := hm["description"]; ok {
					entry["description"] = d
				}
				if _, hasSchema := hm["schema"]; hasSchema {
					entry["schema"] = hm["schema"]
				} else {
					entry["schema"] = extractSwagger2InlineSchema(hm)
				}
				nh[hk] = entry
			}
		}
		out["headers"] = nh
	}
	if schema, ok := rm["schema"].(map[string]any); ok {
		cts := produces
		if len(cts) == 0 {
			if st, _ := schema["type"].(string); st == "file" {
				cts = []string{"application/octet-stream"}
			} else {
				cts = []string{"application/json"}
			}
		}
		if st, _ := schema["type"].(string); st == "file" {
			schema = map[string]any{"type": "string", "format": "binary", "x-apic-kind": "file"}
		}
		content := make(map[string]any, len(cts))
		for _, ct := range cts {
			content[ct] = map[string]any{"schema": schema}
		}
		out["content"] = content
	}
	return out
}

func rewriteSwagger2Refs(v any) {
	switch node := v.(type) {
	case map[string]any:
		if ref, ok := node["$ref"].(string); ok {
			switch {
			case strings.HasPrefix(ref, "#/definitions/"):
				node["$ref"] = "#/components/schemas/" + strings.TrimPrefix(ref, "#/definitions/")
			case strings.HasPrefix(ref, "#/parameters/"):
				node["$ref"] = "#/components/parameters/" + strings.TrimPrefix(ref, "#/parameters/")
			case strings.HasPrefix(ref, "#/responses/"):
				node["$ref"] = "#/components/responses/" + strings.TrimPrefix(ref, "#/responses/")
			}
		}
		for _, child := range node {
			rewriteSwagger2Refs(child)
		}
	case []any:
		for _, elem := range node {
			rewriteSwagger2Refs(elem)
		}
	}
}
