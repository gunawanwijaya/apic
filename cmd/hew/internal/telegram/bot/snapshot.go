package bot

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// DefaultSeedURL is the canonical Telegram Bot API Markdown entrypoint.
const DefaultSeedURL = "https://core.telegram.org/bots/api.md"

const originMarkerPrefix = "<!-- hew:origin "
const originMarkerSuffix = " -->"

//go:embed snapshot/api@*.md
var snapshotFS embed.FS

// Version extracts the published Bot API version (e.g. "10.5") from the bundle's changelog.
func (b *Bundle) Version() string {
	if m := versionRe.FindStringSubmatch(b.Changelog); len(m) == 2 {
		return m[1]
	}
	return "0.0"
}

// LoadSnapshot loads an embedded single-file snapshot (e.g. api@10.5.md) and splits it in memory.
// If versionTag is empty, the highest semantic version (e.g. 10.5 > 9.2) is selected automatically.
func LoadSnapshot(versionTag string) (*Bundle, string, error) {
	entries, err := fs.ReadDir(snapshotFS, "snapshot")
	if err != nil {
		return nil, "", fmt.Errorf("read embedded snapshots: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "api@") && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil, "", fmt.Errorf("no embedded api@<version>.md snapshots found")
	}
	sort.Slice(names, func(i, j int) bool {
		return compareSnapshotNames(names[i], names[j]) < 0
	})

	chosen := names[len(names)-1]
	if versionTag != "" {
		want := versionTag
		if !strings.HasPrefix(want, "api@") {
			want = "api@" + want
		}
		if !strings.HasSuffix(want, ".md") {
			want += ".md"
		}
		found := false
		for _, n := range names {
			if n == want {
				chosen = n
				found = true
				break
			}
		}
		if !found {
			return nil, "", fmt.Errorf("snapshot %q not found (available: %v)", want, names)
		}
	}

	raw, err := snapshotFS.ReadFile(path.Join("snapshot", chosen))
	if err != nil {
		return nil, "", err
	}
	b, err := ParseSnapshotMarkdown(string(raw))
	if err != nil {
		return nil, "", fmt.Errorf("parse %s: %w", chosen, err)
	}
	return b, chosen, nil
}

func compareSnapshotNames(a, b string) int {
	va := strings.TrimSuffix(strings.TrimPrefix(a, "api@"), ".md")
	vb := strings.TrimSuffix(strings.TrimPrefix(b, "api@"), ".md")
	pa := strings.Split(va, ".")
	pb := strings.Split(vb, ".")
	for i := 0; i < max(len(pa), len(pb)); i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return strings.Compare(a, b)
}

// FormatSnapshotMarkdown serializes a Bundle into a deterministic single-file Markdown document
// preserving exact upstream origin paths via HTML comments for 1:1 diffability.
func FormatSnapshotMarkdown(b *Bundle) []byte {
	var buf bytes.Buffer
	writeSection := func(origin, body string) {
		if buf.Len() > 0 && !bytes.HasSuffix(buf.Bytes(), []byte("\n\n")) {
			if !bytes.HasSuffix(buf.Bytes(), []byte("\n")) {
				buf.WriteByte('\n')
			}
			buf.WriteByte('\n')
		}
		buf.WriteString(originMarkerPrefix)
		buf.WriteString(origin)
		buf.WriteString(originMarkerSuffix)
		buf.WriteByte('\n')
		buf.WriteString(strings.TrimRight(body, "\n"))
		buf.WriteByte('\n')
	}

	if strings.TrimSpace(b.Changelog) != "" {
		writeSection("/bots/api-changelog.md", b.Changelog)
	}

	writeSorted := func(kind string, m map[string]string) {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			writeSection(fmt.Sprintf("/bots/api/%s/%s.md", kind, k), m[k])
		}
	}
	writeSorted("types", b.Types)
	writeSorted("methods", b.Methods)
	return buf.Bytes()
}

// ParseSnapshotMarkdown splits a single-file Markdown document into an in-memory Bundle.
// Supports both hew origin markers and plain # Heading sections.
func ParseSnapshotMarkdown(src string) (*Bundle, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	b := &Bundle{
		Types:   make(map[string]string),
		Methods: make(map[string]string),
	}

	if strings.Contains(src, originMarkerPrefix) {
		var curOrigin string
		var curLines []string
		flush := func() {
			if curOrigin == "" {
				return
			}
			body := strings.TrimSpace(strings.Join(curLines, "\n")) + "\n"
			switch {
			case strings.HasSuffix(curOrigin, "api-changelog.md"):
				b.Changelog = body
			case strings.Contains(curOrigin, "/types/"):
				slug := strings.TrimSuffix(path.Base(curOrigin), ".md")
				b.Types[strings.ToLower(slug)] = body
			case strings.Contains(curOrigin, "/methods/"):
				slug := strings.TrimSuffix(path.Base(curOrigin), ".md")
				b.Methods[strings.ToLower(slug)] = body
			}
		}
		for line := range strings.SplitSeq(src, "\n") {
			trimmed := strings.TrimSpace(line)
			if rest, ok := strings.CutPrefix(trimmed, originMarkerPrefix); ok {
				if origin, ok2 := strings.CutSuffix(rest, originMarkerSuffix); ok2 {
					flush()
					curOrigin = strings.TrimSpace(origin)
					curLines = nil
					continue
				}
			}
			curLines = append(curLines, line)
		}
		flush()
		return b, nil
	}

	var curName string
	var curLines []string
	var preLines []string
	flushHeading := func() {
		if curName == "" {
			b.Changelog = strings.Join(preLines, "\n")
			return
		}
		body := strings.TrimSpace(strings.Join(curLines, "\n")) + "\n"
		slug := strings.ToLower(curName)
		if curName[0] >= 'A' && curName[0] <= 'Z' {
			b.Types[slug] = body
		} else if curName[0] >= 'a' && curName[0] <= 'z' {
			b.Methods[slug] = body
		}
	}
	for line := range strings.SplitSeq(src, "\n") {
		if m := headingRe.FindStringSubmatch(line); len(m) == 2 {
			flushHeading()
			curName = m[1]
			curLines = []string{line}
			continue
		}
		if curName == "" {
			preLines = append(preLines, line)
		} else {
			curLines = append(curLines, line)
		}
	}
	flushHeading()
	return b, nil
}
