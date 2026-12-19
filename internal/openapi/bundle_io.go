package openapi

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gunawanwijaya/apic/internal/yaml"
)

const (
	maxBundleFiles    = 256
	maxBundleFileSize = 32 << 20
)

type docLocation struct {
	external bool
	isURL    bool
	target   string // canonical resolver target (POSIX path or URL)
	dir      string // POSIX parent dir for relative path resolution
}

func (l docLocation) key() string {
	return l.target
}

func (b *refBundler) parseRef(curr docLocation, ref string) (docLocation, string, error) {
	target, ptr, _ := strings.Cut(ref, "#")
	if target == "" {
		return curr, ptr, nil
	}
	if b.resolver == nil && !b.partial {
		return docLocation{}, "", fmt.Errorf("composite schema external $ref %q requires a resolver (pass -resolver <cmd>; implicit directory and network access are forbidden)", ref)
	}
	if strings.Contains(target, "://") {
		if _, err := url.Parse(target); err != nil {
			return docLocation{}, "", fmt.Errorf("invalid URI in external $ref %q: %w", ref, err)
		}
		return docLocation{external: true, isURL: true, target: target}, ptr, nil
	}
	if curr.isURL {
		baseU, err := url.Parse(curr.target)
		if err != nil {
			return docLocation{}, "", fmt.Errorf("invalid base URL %q: %w", curr.target, err)
		}
		relU, err := url.Parse(target)
		if err != nil {
			return docLocation{}, "", fmt.Errorf("invalid relative $ref %q: %w", ref, err)
		}
		resolved := baseU.ResolveReference(relU)
		if resolved.Scheme == "" {
			return docLocation{}, "", fmt.Errorf("invalid resolved URL in $ref %q", ref)
		}
		return docLocation{external: true, isURL: true, target: resolved.String()}, ptr, nil
	}
	norm := strings.ReplaceAll(strings.TrimSpace(target), "\\", "/")
	var resolved string
	if strings.HasPrefix(norm, "/") {
		resolved = path.Clean(norm)
	} else {
		base := curr.dir
		if base == "" {
			base = "."
		}
		resolved = path.Clean(path.Join(base, norm))
	}
	return docLocation{external: true, target: resolved, dir: path.Dir(resolved)}, ptr, nil
}

func (b *refBundler) loadDocument(loc docLocation) (any, error) {
	key := loc.key()
	if cached, ok := b.docs[key]; ok {
		return cached, nil
	}
	if len(b.docs) >= maxBundleFiles {
		return nil, fmt.Errorf("bundle: exceeded maximum external file limit (%d)", maxBundleFiles)
	}

	if b.resolver == nil {
		return nil, fmt.Errorf("no resolver configured for %q", key)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := b.resolver(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("resolve external $ref %q: %w", key, err)
	}
	if len(raw) > maxBundleFileSize {
		return nil, fmt.Errorf("external $ref %q exceeds max size (%d bytes)", key, maxBundleFileSize)
	}

	js, err := yaml.ToJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("parse external $ref %q: %w", key, err)
	}
	parsed, err := decodePreservingPropertyOrder(js)
	if err != nil {
		return nil, fmt.Errorf("decode external $ref %q: %w", key, err)
	}
	b.docs[key] = parsed
	return parsed, nil
}

func (b *refBundler) loadPointer(loc docLocation, ptr string) (any, error) {
	doc, err := b.loadDocument(loc)
	if err != nil {
		return nil, err
	}
	if ptr == "" || ptr == "/" {
		return doc, nil
	}
	if !strings.HasPrefix(ptr, "/") {
		return nil, fmt.Errorf("invalid JSON pointer %q in %q", ptr, loc.key())
	}
	if unesc, err := url.PathUnescape(ptr); err == nil {
		ptr = unesc
	}
	curr := doc
	for _, rawTok := range strings.Split(ptr[1:], "/") {
		tok := unescapeJSONPointer(rawTok)
		switch node := curr.(type) {
		case map[string]any:
			next, ok := node[tok]
			if !ok {
				return nil, fmt.Errorf("JSON pointer %q not found in %q", ptr, loc.key())
			}
			curr = next
		case []any:
			idx, err := strconv.Atoi(tok)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, fmt.Errorf("JSON pointer %q index out of range in %q", ptr, loc.key())
			}
			curr = node[idx]
		default:
			return nil, fmt.Errorf("JSON pointer %q traverses non-container in %q", ptr, loc.key())
		}
	}
	return curr, nil
}

func (b *refBundler) allocSchemaName(loc docLocation, ptr string) string {
	rawBase := ""
	if ptr != "" && ptr != "/" {
		parts := strings.Split(strings.Trim(ptr, "/"), "/")
		rawBase = unescapeJSONPointer(parts[len(parts)-1])
	}
	if rawBase == "" {
		base := path.Base(loc.target)
		if loc.isURL {
			if u, err := url.Parse(loc.target); err == nil {
				base = path.Base(u.Path)
			}
		}
		rawBase = strings.TrimSuffix(base, path.Ext(base))
	}
	base := sanitizeSchemaIdent(rawBase)
	cand := base
	for i := 2; b.usedNames[cand]; i++ {
		cand = fmt.Sprintf("%s%d", base, i)
	}
	b.usedNames[cand] = true
	return cand
}

func sanitizeSchemaIdent(raw string) string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(parts) == 0 {
		return "ExternalSchema"
	}
	var b strings.Builder
	for _, p := range parts {
		runes := []rune(p)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	out := b.String()
	if unicode.IsDigit(rune(out[0])) {
		return "Schema" + out
	}
	return out
}

func applyRefSiblings(dst, refObj map[string]any) {
	for k, v := range refObj {
		if k == jsonRefKey {
			continue
		}
		dst[k] = v
	}
}

func deepCloneAny(v any) any {
	switch node := v.(type) {
	case map[string]any:
		cp := make(map[string]any, len(node))
		for k, child := range node {
			cp[k] = deepCloneAny(child)
		}
		return cp
	case []any:
		cp := make([]any, len(node))
		for i, elem := range node {
			cp[i] = deepCloneAny(elem)
		}
		return cp
	default:
		return v
	}
}

func sortedAnyMapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func asStr(v any) string {
	s, _ := v.(string)
	return s
}
