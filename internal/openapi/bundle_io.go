package openapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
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
	isRemote bool
	filePath string // cleaned absolute local file path
	dir      string // base directory for local relative refs
	uri      string // normalized remote URL
}

func (l docLocation) key() string {
	if l.isRemote {
		return l.uri
	}
	return l.filePath
}

func (b *refBundler) parseRef(curr docLocation, ref string) (docLocation, string, error) {
	target, ptr, _ := strings.Cut(ref, "#")
	if target == "" {
		return curr, ptr, nil
	}
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		if b.remoteFetcher == nil {
			return docLocation{}, "", fmt.Errorf("remote external $ref %q is disabled (pass -remote-tool ./ref.sh)", ref)
		}
		return docLocation{external: true, isRemote: true, uri: target}, ptr, nil
	}
	if strings.Contains(target, "://") {
		return docLocation{}, "", fmt.Errorf("unsupported URI scheme in external $ref %q", ref)
	}
	if curr.isRemote {
		baseU, err := url.Parse(curr.uri)
		if err != nil {
			return docLocation{}, "", fmt.Errorf("invalid base URL %q: %w", curr.uri, err)
		}
		relU, err := url.Parse(target)
		if err != nil {
			return docLocation{}, "", fmt.Errorf("invalid relative $ref %q: %w", ref, err)
		}
		resolved := baseU.ResolveReference(relU)
		if resolved.Scheme != "http" && resolved.Scheme != "https" {
			return docLocation{}, "", fmt.Errorf("unsupported resolved scheme in $ref %q", ref)
		}
		if b.remoteFetcher == nil {
			return docLocation{}, "", fmt.Errorf("remote external $ref %q is disabled (pass -remote-tool ./ref.sh)", resolved.String())
		}
		return docLocation{external: true, isRemote: true, uri: resolved.String()}, ptr, nil
	}
	if b.localFetcher != nil {
		rel, err := resolveVirtualRefPath(curr.dir, target, ref)
		if err != nil {
			return docLocation{}, "", err
		}
		return docLocation{external: true, filePath: rel, dir: path.Dir(rel)}, ptr, nil
	}
	if curr.dir == "" {
		return docLocation{}, "", fmt.Errorf("external $ref %q requires BaseDir", ref)
	}
	abs, err := resolveLocalRefPath(b.rootLoc.dir, curr.dir, target, ref)
	if err != nil {
		return docLocation{}, "", err
	}
	return docLocation{external: true, filePath: abs, dir: filepath.Dir(abs)}, ptr, nil
}

func resolveVirtualRefPath(currDir, target, ref string) (string, error) {
	if strings.HasPrefix(target, "/") || strings.Contains(target, "\\") {
		return "", fmt.Errorf("external $ref %q escapes virtual root", ref)
	}
	base := currDir
	if base == "" {
		base = "."
	}
	joined := path.Clean(path.Join(base, target))
	if joined == "." || joined == ".." || strings.HasPrefix(joined, "../") || strings.HasPrefix(joined, "/") {
		return "", fmt.Errorf("external $ref %q escapes virtual root", ref)
	}
	return joined, nil
}

func isWithinBaseDir(baseDir, targetPath string) bool {
	rel, err := filepath.Rel(baseDir, targetPath)
	if err != nil {
		return false
	}
	return rel != "." && filepath.IsLocal(rel)
}

func evalPathSymlinks(p string) (string, error) {
	real, err := filepath.EvalSymlinks(p)
	if err == nil {
		return real, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	if _, lerr := os.Lstat(p); lerr == nil {
		return "", err
	}
	parentDir := filepath.Dir(p)
	if parentDir == p {
		return p, nil
	}
	realParent, err := evalPathSymlinks(parentDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(realParent, filepath.Base(p)), nil
}

func resolveLocalRefPath(rootDir, currDir, target, ref string) (string, error) {
	if filepath.IsAbs(target) || strings.HasPrefix(target, "/") || strings.HasPrefix(target, `\`) {
		return "", fmt.Errorf("external $ref %q escapes BaseDir", ref)
	}
	joined := filepath.Join(currDir, filepath.FromSlash(target))
	abs, err := filepath.Abs(filepath.Clean(joined))
	if err != nil {
		return "", fmt.Errorf("resolve $ref path %q: %w", ref, err)
	}
	if !isWithinBaseDir(rootDir, abs) {
		return "", fmt.Errorf("external $ref %q escapes BaseDir", ref)
	}
	realAbs, err := evalPathSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve $ref symlinks %q: %w", ref, err)
	}
	if !isWithinBaseDir(rootDir, realAbs) {
		return "", fmt.Errorf("external $ref %q escapes BaseDir via symlink", ref)
	}
	return realAbs, nil
}

func readFileBounded(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("exceeds max size (%d bytes)", maxBytes)
	}
	return raw, nil
}

func writeFileAtomic(dst string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".apic-ref-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (b *refBundler) loadDocument(loc docLocation) (any, error) {
	key := loc.key()
	if cached, ok := b.docs[key]; ok {
		return cached, nil
	}
	if len(b.docs) >= maxBundleFiles {
		return nil, fmt.Errorf("bundle: exceeded maximum external file limit (%d)", maxBundleFiles)
	}

	var raw []byte
	var err error
	if loc.isRemote {
		raw, err = b.loadRemoteBytes(loc.uri)
		if err != nil {
			return nil, err
		}
	} else if b.localFetcher != nil {
		raw, err = b.localFetcher(loc.filePath)
		if err != nil {
			return nil, fmt.Errorf("read external $ref %q: %w", loc.filePath, err)
		}
		if len(raw) > maxBundleFileSize {
			return nil, fmt.Errorf("external $ref %q exceeds max size (%d bytes)", loc.filePath, maxBundleFileSize)
		}
	} else {
		raw, err = readFileBounded(loc.filePath, maxBundleFileSize)
		if err != nil {
			return nil, fmt.Errorf("read external $ref %q: %w", loc.filePath, err)
		}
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

func (b *refBundler) loadRemoteBytes(rawURL string) ([]byte, error) {
	var cachePath string
	if b.cacheDir != "" {
		sum := sha256.Sum256([]byte(rawURL))
		cachePath = filepath.Join(b.cacheDir, hex.EncodeToString(sum[:])+".body")
		if !b.refreshCache {
			if cached, err := readFileBounded(cachePath, maxBundleFileSize); err == nil {
				return cached, nil
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := b.remoteFetcher(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetch external $ref %q: %w", rawURL, err)
	}
	if len(raw) > maxBundleFileSize {
		return nil, fmt.Errorf("external $ref %q exceeds max size (%d bytes)", rawURL, maxBundleFileSize)
	}
	if cachePath != "" {
		if err := os.MkdirAll(b.cacheDir, 0o755); err != nil {
			return nil, fmt.Errorf("create ref cache dir %q: %w", b.cacheDir, err)
		}
		if err := writeFileAtomic(cachePath, raw, 0o600); err != nil {
			return nil, fmt.Errorf("write ref cache %q: %w", cachePath, err)
		}
	}
	return raw, nil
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
		base := filepath.Base(loc.filePath)
		if loc.isRemote {
			if u, err := url.Parse(loc.uri); err == nil {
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
