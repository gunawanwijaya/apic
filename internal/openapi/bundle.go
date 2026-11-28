package openapi

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const (
	jsonRefKey     = "\x24ref"
	jsonDefsKey    = "\x24defs"
	maxBundleDepth = 128
)

type refBundler struct {
	root        map[string]any
	isSwagger2  bool
	allowRemote bool
	httpClient  *http.Client
	docs        map[string]any
	hoisted     map[string]string
	usedNames   map[string]bool
	rootLoc     docLocation
}

func bundleExternalRefs(root map[string]any, opts UpgradeOptions) error {
	if !hasExternalRef(root) {
		return nil
	}

	b := &refBundler{
		root:        root,
		isSwagger2:  strings.HasPrefix(strings.TrimSpace(asStr(root["swagger"])), "2."),
		allowRemote: opts.AllowRemote,
		httpClient:  &http.Client{Timeout: 15 * time.Second},
		docs:        make(map[string]any),
		hoisted:     make(map[string]string),
		usedNames:   make(map[string]bool),
	}

	if opts.BaseURL != "" {
		b.rootLoc = docLocation{isRemote: true, uri: opts.BaseURL}
	} else if opts.BaseDir != "" {
		absDir, err := filepath.Abs(filepath.Clean(opts.BaseDir))
		if err != nil {
			return fmt.Errorf("resolve base dir %q: %w", opts.BaseDir, err)
		}
		b.rootLoc = docLocation{dir: absDir}
	}

	b.seedExistingSchemaNames()

	// Process top-level named schema entries first so external schemas mounted directly
	// at components.schemas.<Name> (or definitions.<Name>) keep their exact name.
	if err := b.bundleTopLevelSchemas(); err != nil {
		return err
	}

	for _, k := range sortedAnyMapKeys(root) {
		if k == "definitions" || k == "components" {
			if err := b.walkContainer(k, root[k], b.rootLoc, nil, 0); err != nil {
				return err
			}
			continue
		}
		val, err := b.walkNode(root[k], b.rootLoc, k == jsonDefsKey, nil, 0)
		if err != nil {
			return err
		}
		root[k] = val
	}
	return nil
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

	// Pass 1: claim canonical keys for all top-level mounted external refs first.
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

	// Pass 2: load and recursively bundle each claimed top-level schema.
	for _, p := range pending {
		targetNode, err := b.loadPointer(p.targetLoc, p.ptr)
		if err != nil {
			return err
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
			switch {
			case k == "properties" || k == jsonDefsKey:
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
			case k == "schema" || k == "itemSchema" || k == "items" || k == "additionalProperties" ||
				k == "allOf" || k == "oneOf" || k == "anyOf" || k == "not":
				nv, err := b.walkNode(child, loc, true, inlineStack, depth+1)
				if err != nil {
					return nil, err
				}
				node[k] = nv
				continue
			case k == "paths" || k == "webhooks" || k == "parameters" || k == "requestBody" ||
				k == "responses" || k == "headers" || k == "content":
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
			return nil, err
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
		return nil, err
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
