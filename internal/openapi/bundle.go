package openapi

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/gunawanwijaya/apic/internal/depgraph"
)

const (
	jsonRefKey     = "\x24ref"
	jsonDefsKey    = "\x24defs"
	maxBundleDepth = 128
)

type refBundler struct {
	root       map[string]any
	isSwagger2 bool
	resolver   Resolver
	partial    bool
	graph      *depgraph.Builder
	docs       map[string]any
	hoisted    map[string]string
	usedNames  map[string]bool
	rootLoc    docLocation
}

func bundleExternalRefs(root map[string]any, opts UpgradeOptions) (*depgraph.Builder, error) {
	if !hasExternalRef(root) {
		return nil, nil
	}

	b := &refBundler{
		root:       root,
		isSwagger2: strings.HasPrefix(strings.TrimSpace(asStr(root["swagger"])), "2."),
		resolver:   opts.Resolver,
		partial:    opts.Partial,
		graph:      depgraph.New(),
		docs:       make(map[string]any),
		hoisted:    make(map[string]string),
		usedNames:  make(map[string]bool),
	}

	baseRef := strings.TrimSpace(opts.BaseRef)
	switch {
	case strings.Contains(baseRef, "://"):
		b.rootLoc = docLocation{isURL: true, target: baseRef}
	case baseRef != "":
		cleaned := path.Clean(strings.ReplaceAll(baseRef, "\\", "/"))
		b.rootLoc = docLocation{target: cleaned, dir: path.Dir(cleaned)}
	default:
		b.rootLoc = docLocation{dir: "."}
	}

	b.seedExistingSchemaNames()

	if err := b.bundleTopLevelSchemas(); err != nil {
		return nil, err
	}

	for _, k := range sortedAnyMapKeys(root) {
		if k == "definitions" || k == "components" {
			if err := b.walkContainer(k, root[k], b.rootLoc, nil, 0); err != nil {
				return nil, err
			}
			continue
		}
		val, err := b.walkNode(root[k], b.rootLoc, k == jsonDefsKey, nil, 0)
		if err != nil {
			return nil, err
		}
		root[k] = val
	}
	return b.graph, nil
}

func hasExternalRef(v any) bool {
	switch node := v.(type) {
	case map[string]any:
		if ref, ok := node[jsonRefKey].(string); ok && ref != "" && !strings.HasPrefix(ref, "#") {
			return true
		}
		for _, child := range node {
			if hasExternalRef(child) {
				return true
			}
		}
	case []any:
		for _, elem := range node {
			if hasExternalRef(elem) {
				return true
			}
		}
	}
	return false
}

func (b *refBundler) schemaBucket() (map[string]any, string) {
	if b.isSwagger2 {
		defs, ok := b.root["definitions"].(map[string]any)
		if !ok || defs == nil {
			defs = make(map[string]any)
			b.root["definitions"] = defs
		}
		return defs, "#/definitions/"
	}
	comp := ensureComponents(b.root)
	sc, ok := comp["schemas"].(map[string]any)
	if !ok || sc == nil {
		sc = make(map[string]any)
		comp["schemas"] = sc
	}
	return sc, "#/components/schemas/"
}

func (b *refBundler) seedExistingSchemaNames() {
	if defs, ok := b.root["definitions"].(map[string]any); ok {
		for k := range defs {
			b.usedNames[k] = true
		}
	}
	if comp, ok := b.root["components"].(map[string]any); ok {
		if sc, ok := comp["schemas"].(map[string]any); ok {
			for k := range sc {
				b.usedNames[k] = true
			}
		}
	}
}

func (b *refBundler) bundleTopLevelSchemas() error {
	var sc map[string]any
	var prefix string
	if b.isSwagger2 {
		sc, _ = b.root["definitions"].(map[string]any)
		prefix = "#/definitions/"
	} else if comp, ok := b.root["components"].(map[string]any); ok {
		sc, _ = comp["schemas"].(map[string]any)
		prefix = "#/components/schemas/"
	}
	if len(sc) == 0 {
		return nil
	}

	type pendingTop struct {
		name      string
		orig      map[string]any
		targetLoc docLocation
		ptr       string
	}
	var pending []pendingTop

	for _, name := range sortedAnyMapKeys(sc) {
		m, ok := sc[name].(map[string]any)
		if !ok {
			continue
		}
		ref, hasRef := m[jsonRefKey].(string)
		if !hasRef || ref == "" || strings.HasPrefix(ref, "#") {
			continue
		}
		targetLoc, ptr, err := b.parseRef(b.rootLoc, ref)
		if err != nil {
			return err
		}
		canonKey := targetLoc.key() + "#" + ptr
		if existing, ok := b.hoisted[canonKey]; ok {
			m[jsonRefKey] = existing
			continue
		}
		b.hoisted[canonKey] = prefix + name
		pending = append(pending, pendingTop{
			name:      name,
			orig:      m,
			targetLoc: targetLoc,
			ptr:       ptr,
		})
	}

	for _, p := range pending {
		targetNode, err := b.loadPointer(p.targetLoc, p.ptr)
		if err != nil {
			if !b.partial || errors.Is(err, depgraph.ErrPending) {
				return err
			}
			sc[p.name] = b.markMissingRef(p.targetLoc.key(), err.Error())
			continue
		}
		cloned := deepCloneAny(targetNode)
		bundled, err := b.walkNode(cloned, p.targetLoc, true, nil, 1)
		if err != nil {
			return err
		}
		if bm, ok := bundled.(map[string]any); ok {
			applyRefSiblings(bm, p.orig)
			sc[p.name] = bm
		} else {
			sc[p.name] = bundled
		}
	}
	return nil
}

func (b *refBundler) walkContainer(key string, val any, loc docLocation, inlineStack map[string]bool, depth int) error {
	m, ok := val.(map[string]any)
	if !ok {
		return nil
	}
	if key == "definitions" {
		for _, name := range sortedAnyMapKeys(m) {
			next, err := b.walkNode(m[name], loc, true, inlineStack, depth+1)
			if err != nil {
				return err
			}
			m[name] = next
		}
		return nil
	}
	for _, bucket := range sortedAnyMapKeys(m) {
		bm, ok := m[bucket].(map[string]any)
		if !ok {
			continue
		}
		isSchemaBucket := bucket == "schemas"
		for _, name := range sortedAnyMapKeys(bm) {
			next, err := b.walkNode(bm[name], loc, isSchemaBucket, inlineStack, depth+1)
			if err != nil {
				return err
			}
			bm[name] = next
		}
	}
	return nil
}

func (b *refBundler) walkNode(v any, loc docLocation, inSchema bool, inlineStack map[string]bool, depth int) (any, error) {
	if depth > maxBundleDepth {
		return nil, fmt.Errorf("bundle: maximum $ref nesting depth (%d) exceeded", maxBundleDepth)
	}
	switch node := v.(type) {
	case map[string]any:
		if ref, ok := node[jsonRefKey].(string); ok && ref != "" {
			isExternal := !strings.HasPrefix(ref, "#") || loc.external
			if isExternal {
				return b.resolveExternalRef(node, ref, loc, inSchema, inlineStack, depth)
			}
		}
		for _, k := range sortedAnyMapKeys(node) {
			child := node[k]
			switch k {
			case "properties", jsonDefsKey:
				if pm, ok := child.(map[string]any); ok {
					for _, pk := range sortedAnyMapKeys(pm) {
						nv, err := b.walkNode(pm[pk], loc, true, inlineStack, depth+1)
						if err != nil {
							return nil, err
						}
						pm[pk] = nv
					}
					continue
				}
			case "schema", "itemSchema", "items", "additionalProperties", "allOf", "oneOf", "anyOf", "not":
				nv, err := b.walkNode(child, loc, true, inlineStack, depth+1)
				if err != nil {
					return nil, err
				}
				node[k] = nv
				continue
			case "paths", "webhooks", "parameters", "requestBody", "responses", "headers", "content":
				nv, err := b.walkNode(child, loc, false, inlineStack, depth+1)
				if err != nil {
					return nil, err
				}
				node[k] = nv
				continue
			}
			nv, err := b.walkNode(child, loc, inSchema, inlineStack, depth+1)
			if err != nil {
				return nil, err
			}
			node[k] = nv
		}
		return node, nil

	case []any:
		for i := range node {
			nv, err := b.walkNode(node[i], loc, inSchema, inlineStack, depth+1)
			if err != nil {
				return nil, err
			}
			node[i] = nv
		}
		return node, nil

	default:
		return v, nil
	}
}

func (b *refBundler) resolveExternalRef(
	node map[string]any,
	ref string,
	loc docLocation,
	inSchema bool,
	inlineStack map[string]bool,
	depth int,
) (any, error) {
	targetLoc, ptr, err := b.parseRef(loc, ref)
	if err != nil {
		return nil, err
	}
	canonKey := targetLoc.key() + "#" + ptr

	if inSchema {
		if existing, ok := b.hoisted[canonKey]; ok {
			node[jsonRefKey] = existing
			return node, nil
		}
		targetVal, err := b.loadPointer(targetLoc, ptr)
		if err != nil {
			if !b.partial || errors.Is(err, depgraph.ErrPending) {
				return nil, err
			}
			return b.markMissingRef(targetLoc.key(), err.Error()), nil
		}
		bucket, prefix := b.schemaBucket()
		name := b.allocSchemaName(targetLoc, ptr)
		localRef := prefix + name
		b.hoisted[canonKey] = localRef

		cloned := deepCloneAny(targetVal)
		bundled, err := b.walkNode(cloned, targetLoc, true, nil, depth+1)
		if err != nil {
			return nil, err
		}
		bucket[name] = bundled
		node[jsonRefKey] = localRef
		return node, nil
	}

	if inlineStack[canonKey] {
		return nil, fmt.Errorf("circular external $ref %q", ref)
	}
	targetVal, err := b.loadPointer(targetLoc, ptr)
	if err != nil {
		if !b.partial || errors.Is(err, depgraph.ErrPending) {
			return nil, err
		}
		return b.markMissingRef(targetLoc.key(), err.Error()), nil
	}
	nextStack := cloneRefStack(inlineStack, canonKey)
	cloned := deepCloneAny(targetVal)
	bundled, err := b.walkNode(cloned, targetLoc, false, nextStack, depth+1)
	if err != nil {
		return nil, err
	}
	if bm, ok := bundled.(map[string]any); ok {
		applyRefSiblings(bm, node)
		return bm, nil
	}
	return bundled, nil
}
