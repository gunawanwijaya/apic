package openapi

import (
	"strings"

	"github.com/gunawanwijaya/apic/internal/depgraph"
)

const missingRefKey = "x-apic-missing-ref"

func (b *refBundler) markMissingRef(target, reason string) map[string]any {
	b.graph.AddMissingRef(target, reason)
	return map[string]any{missingRefKey: target}
}

func pruneOpenAPIPartial(root map[string]any, gb *depgraph.Builder) *depgraph.Report {
	if gb == nil || !gb.HasMissing() {
		return nil
	}

	if comp, ok := root["components"].(map[string]any); ok {
		if schemas, ok := comp["schemas"].(map[string]any); ok {
			for _, name := range sortedAnyMapKeys(schemas) {
				sid := depgraph.SchemaID(name)
				gb.Register(sid, depgraph.KindSchema, name)
				collectNodeDeps(schemas[name], sid, gb)
			}
		}
	}

	scanPathMap := func(bucket string, m map[string]any) {
		for _, p := range sortedAnyMapKeys(m) {
			pi, ok := m[p].(map[string]any)
			if !ok {
				continue
			}
			if tgt, ok := pi[missingRefKey].(string); ok && tgt != "" {
				oid := depgraph.OpID(bucket + ":" + p)
				gb.Register(oid, depgraph.KindOperation, p)
				gb.AddDep(oid, depgraph.RefID(tgt))
				continue
			}
			pathParams := pi["parameters"]
			for _, mKey := range []string{"get", "put", "post", "delete", "options", "head", "patch", "trace", "query"} {
				op, ok := pi[mKey].(map[string]any)
				if !ok {
					continue
				}
				label := strings.ToUpper(mKey) + " " + p
				if opID, _ := op["operationId"].(string); opID != "" {
					label = opID
				}
				oid := depgraph.OpID(bucket + ":" + strings.ToUpper(mKey) + " " + p)
				gb.Register(oid, depgraph.KindOperation, label)
				collectNodeDeps(pathParams, oid, gb)
				collectNodeDeps(op, oid, gb)
			}
		}
	}

	if paths, ok := root["paths"].(map[string]any); ok {
		scanPathMap("paths", paths)
	}
	if webhooks, ok := root["webhooks"].(map[string]any); ok {
		scanPathMap("webhooks", webhooks)
	}

	rep := gb.Build()
	if rep == nil {
		return nil
	}

	if comp, ok := root["components"].(map[string]any); ok {
		if schemas, ok := comp["schemas"].(map[string]any); ok {
			for name := range schemas {
				if gb.IsBlocked(depgraph.SchemaID(name)) {
					delete(schemas, name)
				}
			}
		}
		for _, sec := range []string{"parameters", "responses", "requestBodies", "headers", "pathItems"} {
			if m, ok := comp[sec].(map[string]any); ok {
				for name, val := range m {
					if subtreeHasBlocked(val, gb) {
						delete(m, name)
					}
				}
			}
		}
	}

	prunePathMap := func(bucket string, m map[string]any) {
		for p, rawPI := range m {
			pi, ok := rawPI.(map[string]any)
			if !ok {
				continue
			}
			if _, isMiss := pi[missingRefKey]; isMiss || gb.IsBlocked(depgraph.OpID(bucket+":"+p)) {
				delete(m, p)
				continue
			}
			for _, mKey := range []string{"get", "put", "post", "delete", "options", "head", "patch", "trace", "query"} {
				if _, exists := pi[mKey]; !exists {
					continue
				}
				if gb.IsBlocked(depgraph.OpID(bucket + ":" + strings.ToUpper(mKey) + " " + p)) {
					delete(pi, mKey)
				}
			}
			if !hasAnyOperation(pi) {
				delete(m, p)
			}
		}
	}

	if paths, ok := root["paths"].(map[string]any); ok {
		prunePathMap("paths", paths)
	}
	if webhooks, ok := root["webhooks"].(map[string]any); ok {
		prunePathMap("webhooks", webhooks)
	}
	return rep
}

func collectNodeDeps(v any, ownerID string, gb *depgraph.Builder) {
	switch node := v.(type) {
	case map[string]any:
		if tgt, ok := node[missingRefKey].(string); ok && tgt != "" {
			gb.AddDep(ownerID, depgraph.RefID(tgt))
			return
		}
		if ref, ok := node[jsonRefKey].(string); ok {
			if name, ok := strings.CutPrefix(ref, "#/components/schemas/"); ok && name != "" {
				gb.AddDep(ownerID, depgraph.SchemaID(name))
			}
		}
		for _, k := range sortedAnyMapKeys(node) {
			collectNodeDeps(node[k], ownerID, gb)
		}
	case []any:
		for _, elem := range node {
			collectNodeDeps(elem, ownerID, gb)
		}
	}
}

func subtreeHasBlocked(v any, gb *depgraph.Builder) bool {
	switch node := v.(type) {
	case map[string]any:
		if _, ok := node[missingRefKey]; ok {
			return true
		}
		if ref, ok := node[jsonRefKey].(string); ok {
			if name, ok := strings.CutPrefix(ref, "#/components/schemas/"); ok && gb.IsBlocked(depgraph.SchemaID(name)) {
				return true
			}
		}
		for _, child := range node {
			if subtreeHasBlocked(child, gb) {
				return true
			}
		}
	case []any:
		for _, elem := range node {
			if subtreeHasBlocked(elem, gb) {
				return true
			}
		}
	}
	return false
}

func hasAnyOperation(pi map[string]any) bool {
	for _, mKey := range []string{"get", "put", "post", "delete", "options", "head", "patch", "trace", "query", "additionalOperations"} {
		if pi[mKey] != nil {
			return true
		}
	}
	return false
}
