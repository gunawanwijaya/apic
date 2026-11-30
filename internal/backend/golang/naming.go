package golang

import (
	"fmt"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

var initialisms = map[string]string{
	"id": "ID", "ids": "IDs",
	"url": "URL", "urls": "URLs",
	"uri": "URI", "uris": "URIs",
	"api": "API", "apis": "APIs",
	"http": "HTTP", "https": "HTTPS",
	"ip": "IP", "ips": "IPs",
	"json": "JSON", "html": "HTML", "xml": "XML",
	"rgb": "RGB", "mime": "MIME",
	"uuid": "UUID", "uuids": "UUIDs",
	"sql": "SQL", "ssh": "SSH", "tls": "TLS",
	"tcp": "TCP", "udp": "UDP", "dns": "DNS",
	"ttl": "TTL", "rpc": "RPC", "sse": "SSE",
}

var predeclaredGoIdents = map[string]bool{
	"any": true, "bool": true, "byte": true, "comparable": true,
	"complex64": true, "complex128": true, "error": true,
	"float32": true, "float64": true, "int": true, "int8": true,
	"int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true,
	"uint32": true, "uint64": true, "uintptr": true,
	"true": true, "false": true, "iota": true, "nil": true,
}

func isValidSchemaGoIdent(name string) bool {
	return token.IsIdentifier(name) && !predeclaredGoIdents[name]
}

func splitIdentWords(s string) []string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	runes := []rune(s)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 && unicode.IsUpper(r) {
			prev := cur[len(cur)-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if !unicode.IsUpper(prev) || nextIsLower {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return words
}

func formatIdentWords(words []string) string {
	var b strings.Builder
	for _, w := range words {
		if up, ok := initialisms[strings.ToLower(w)]; ok {
			b.WriteString(up)
			continue
		}
		runes := []rune(w)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	out := b.String()
	if unicode.IsDigit(rune(out[0])) {
		return "F" + out
	}
	return out
}

func toExportedIdent(raw string) string {
	words := splitIdentWords(raw)
	if len(words) == 0 {
		return "Field"
	}
	return formatIdentWords(words)
}

func toExportedMethod(opID string) string {
	words := splitIdentWords(opID)
	if len(words) == 0 {
		return "Call"
	}
	return formatIdentWords(words)
}

func uniqueFieldName(base string, seen map[string]int) string {
	seen[base]++
	if seen[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s%d", base, seen[base])
}

func cleanDoc(desc string) string {
	return strings.TrimSpace(strings.ReplaceAll(desc, "\n", " "))
}

func orderedKeys(s *openapi.Schema) []string {
	if len(s.PropertyOrder) > 0 {
		out := make([]string, 0, len(s.PropertyOrder))
		seen := make(map[string]bool, len(s.PropertyOrder))
		for _, k := range s.PropertyOrder {
			if _, ok := s.Properties[k]; ok && !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
		for k := range s.Properties {
			if !seen[k] {
				out = append(out, k)
			}
		}
		return out
	}
	return sortedKeys(s.Properties)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}

func refName(ref string) string {
	return strings.TrimPrefix(ref, "#/components/schemas/")
}

func jsonPrefixCondition(kind string) string {
	switch kind {
	case "file":
		return ""
	case "object":
		return "trimmed[0] == '{'"
	case "array":
		return "trimmed[0] == '['"
	case "boolean":
		return "trimmed[0] == 't' || trimmed[0] == 'f'"
	case "string":
		return "trimmed[0] == '\"'"
	default:
		return "(trimmed[0] == '-' || (trimmed[0] >= '0' && trimmed[0] <= '9'))"
	}
}

func goStringSliceLiteral(items []string) string {
	if len(items) == 0 {
		return "nil"
	}
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = strconv.Quote(s)
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}
