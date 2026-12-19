package wsdl

import (
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func (sc *schemaCompiler) applyFacets(dst map[string]any, rest *xmlNode) {
	var enums []any
	isNum := dst["type"] == "integer" || dst["type"] == "number"
	for _, c := range rest.Children {
		if c.Name.Space != nsXSD {
			continue
		}
		val := c.attr("value")
		switch c.Name.Local {
		case "enumeration":
			enums = append(enums, parseFacetValue(val, isNum))
		case "minLength":
			if n, err := strconv.Atoi(val); err == nil {
				dst["minLength"] = n
			}
		case "maxLength":
			if n, err := strconv.Atoi(val); err == nil {
				dst["maxLength"] = n
			}
		case "length":
			if n, err := strconv.Atoi(val); err == nil {
				dst["minLength"] = n
				dst["maxLength"] = n
			}
		case "pattern":
			if val != "" {
				dst["pattern"] = val
			}
		case "minInclusive":
			if n, ok := parseNumber(val); ok {
				dst["minimum"] = n
			}
		case "maxInclusive":
			if n, ok := parseNumber(val); ok {
				dst["maximum"] = n
			}
		case "minExclusive":
			if n, ok := parseNumber(val); ok {
				dst["exclusiveMinimum"] = n
			}
		case "maxExclusive":
			if n, ok := parseNumber(val); ok {
				dst["exclusiveMaximum"] = n
			}
		case "totalDigits":
			if n, err := strconv.Atoi(val); err == nil {
				dst["x-xsd-totalDigits"] = n
			}
		case "fractionDigits":
			if n, err := strconv.Atoi(val); err == nil {
				dst["x-xsd-fractionDigits"] = n
			}
		}
	}
	if len(enums) > 0 {
		dst["enum"] = enums
	}
}

func mapXSDPrimitive(local string) map[string]any {
	switch local {
	case "boolean":
		return map[string]any{"type": "boolean"}
	case "int", "short", "byte":
		return map[string]any{"type": "integer", "format": "int32"}
	case "long":
		return map[string]any{"type": "integer", "format": "int64"}
	case "integer":
		return map[string]any{"type": "integer"}
	case "unsignedByte", "unsignedShort", "unsignedInt", "unsignedLong", "nonNegativeInteger":
		return map[string]any{"type": "integer", "minimum": 0}
	case "positiveInteger":
		return map[string]any{"type": "integer", "minimum": 1}
	case "negativeInteger":
		return map[string]any{"type": "integer", "maximum": -1}
	case "nonPositiveInteger":
		return map[string]any{"type": "integer", "maximum": 0}
	case "float":
		return map[string]any{"type": "number", "format": "float"}
	case "double":
		return map[string]any{"type": "number", "format": "double"}
	case "decimal":
		return map[string]any{"type": "number", "x-xsd-type": "decimal"}
	case "date":
		return map[string]any{"type": "string", "format": "date"}
	case "dateTime":
		return map[string]any{"type": "string", "format": "date-time"}
	case "time":
		return map[string]any{"type": "string", "format": "time"}
	case "base64Binary":
		return map[string]any{"type": "string", "format": "byte"}
	case "anyURI":
		return map[string]any{"type": "string", "format": "uri"}
	case "anyType":
		return map[string]any{"type": "object"}
	default:
		return map[string]any{"type": "string"}
	}
}

func makeNullable(s map[string]any) map[string]any {
	if _, hasRef := s["$ref"]; hasRef {
		return map[string]any{"oneOf": []any{s, map[string]any{"type": "null"}}}
	}
	if t, ok := s["type"].(string); ok && t != "" {
		cp := cloneMap(s)
		cp["type"] = []any{t, "null"}
		return cp
	}
	return map[string]any{"oneOf": []any{s, map[string]any{"type": "null"}}}
}

func parseFacetValue(raw string, isNum bool) any {
	if isNum {
		if n, ok := parseNumber(raw); ok {
			return n
		}
	}
	return raw
}

func parseNumber(raw string) (any, bool) {
	if i, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return i, true
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f, true
	}
	return nil, false
}

func sanitizeIdent(raw string) string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
	if len(parts) == 0 {
		return "Schema"
	}
	out := strings.Join(parts, "_")
	if unicode.IsDigit(rune(out[0])) {
		return "X" + out
	}
	return out
}

func nsShortTag(ns string) string {
	trimmed := strings.TrimRight(ns, "/")
	parts := strings.Split(trimmed, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		seg := strings.TrimSpace(parts[i])
		if seg == "" || strings.EqualFold(seg, "service") || strings.EqualFold(seg, "schema") || strings.Contains(seg, ".") {
			continue
		}
		return sanitizeIdent(seg)
	}
	return sanitizeIdent(path.Base(trimmed))
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func dedupStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
