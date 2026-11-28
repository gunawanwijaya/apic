package yaml

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

type yamlKind uint8

const (
	yamlNull yamlKind = iota
	yamlBool
	yamlInt
	yamlFloat
	yamlString
	yamlSeq
	yamlMap
)

type yamlKV struct {
	Key string
	Val *yamlNode
}

type yamlNode struct {
	Kind  yamlKind
	Bool  bool
	Int   int64
	Float string // canonical JSON number literal
	Str   string
	Seq   []*yamlNode
	Map   []yamlKV
}

func (n *yamlNode) mapKeyString() (string, error) {
	if n == nil {
		return "null", nil
	}
	switch n.Kind {
	case yamlString:
		return n.Str, nil
	case yamlInt:
		return strconv.FormatInt(n.Int, 10), nil
	case yamlFloat:
		return n.Float, nil
	case yamlBool:
		return strconv.FormatBool(n.Bool), nil
	case yamlNull:
		return "null", nil
	default:
		return "", fmt.Errorf("non-scalar mapping keys are not supported")
	}
}

func emitYAMLNodeJSON(buf *bytes.Buffer, n *yamlNode, depth int) error {
	if depth > 256 {
		return fmt.Errorf("yaml: maximum nesting depth exceeded")
	}
	if n == nil {
		buf.WriteString("null")
		return nil
	}
	switch n.Kind {
	case yamlNull:
		buf.WriteString("null")
	case yamlBool:
		if n.Bool {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case yamlInt:
		buf.WriteString(strconv.FormatInt(n.Int, 10))
	case yamlFloat:
		buf.WriteString(n.Float)
	case yamlString:
		raw, err := json.Marshal(n.Str)
		if err != nil {
			return err
		}
		buf.Write(raw)
	case yamlSeq:
		buf.WriteByte('[')
		for i, elem := range n.Seq {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := emitYAMLNodeJSON(buf, elem, depth+1); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case yamlMap:
		buf.WriteByte('{')
		for i, kv := range n.Map {
			if i > 0 {
				buf.WriteByte(',')
			}
			keyRaw, err := json.Marshal(kv.Key)
			if err != nil {
				return err
			}
			buf.Write(keyRaw)
			buf.WriteByte(':')
			if err := emitYAMLNodeJSON(buf, kv.Val, depth+1); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("yaml: internal invalid node kind %d", n.Kind)
	}
	return nil
}

// parsePlainScalar implements YAML 1.2 Core Schema typing (no YAML 1.1 yes/no/on/off traps).
func parsePlainScalar(raw string, line int) (*yamlNode, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" || s == "Null" || s == "NULL" || s == "~" {
		return &yamlNode{Kind: yamlNull}, nil
	}
	if strings.HasPrefix(s, "!") {
		tok := s
		if sp := strings.IndexAny(s, " \t"); sp >= 0 {
			tok = s[:sp]
		}
		return nil, fmt.Errorf("yaml line %d: unsupported YAML tag %q", line, tok)
	}
	switch s {
	case "true", "True", "TRUE":
		return &yamlNode{Kind: yamlBool, Bool: true}, nil
	case "false", "False", "FALSE":
		return &yamlNode{Kind: yamlBool, Bool: false}, nil
	case ".inf", ".Inf", ".INF", "+.inf", "+.Inf", "+.INF", "-.inf", "-.Inf", "-.INF", ".nan", ".NaN", ".NAN":
		return nil, fmt.Errorf("yaml line %d: non-finite float %q cannot be represented in JSON", line, s)
	}

	if iv, ok := parseYAMLInt(s); ok {
		return &yamlNode{Kind: yamlInt, Int: iv}, nil
	}
	if flt, ok := parseYAMLFloat(s); ok {
		return &yamlNode{Kind: yamlFloat, Float: flt}, nil
	}
	return &yamlNode{Kind: yamlString, Str: s}, nil
}

func parseYAMLInt(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		if len(s) <= 2 {
			return 0, false
		}
		v, err := strconv.ParseInt(s[2:], 16, 64)
		return v, err == nil
	}
	if strings.HasPrefix(s, "0o") || strings.HasPrefix(s, "0O") {
		if len(s) <= 2 {
			return 0, false
		}
		v, err := strconv.ParseInt(s[2:], 8, 64)
		return v, err == nil
	}
	body := s
	if body[0] == '+' || body[0] == '-' {
		body = body[1:]
	}
	if body == "" {
		return 0, false
	}
	// Preserve leading-zero strings like "0123" as strings (except "0").
	if len(body) > 1 && body[0] == '0' {
		return 0, false
	}
	for i := 0; i < len(body); i++ {
		if body[i] < '0' || body[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

func parseYAMLFloat(s string) (string, bool) {
	if s == "" || (!strings.ContainsAny(s, ".eE")) {
		return "", false
	}
	body := s
	neg := false
	switch body[0] {
	case '+':
		body = body[1:]
	case '-':
		neg = true
		body = body[1:]
	}
	if body == "" || strings.HasPrefix(body, ".") || strings.HasSuffix(body, ".") {
		if body == "" || (body[0] != '.' && (body[0] < '0' || body[0] > '9')) {
			return "", false
		}
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if (c < '0' || c > '9') && c != '.' && c != 'e' && c != 'E' && c != '+' && c != '-' {
			return "", false
		}
	}
	fv, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return "", false
	}
	// Normalize valid YAML floats like "+1.5" or ".5" into strict JSON numbers.
	norm := strconv.FormatFloat(fv, 'g', -1, 64)
	if norm == "NaN" || strings.Contains(norm, "Inf") {
		return "", false
	}
	if neg && fv == 0 {
		return "-0", true
	}
	return norm, true
}

func parseDoubleQuoted(s string, line int) (string, int, error) {
	if len(s) == 0 || s[0] != '"' {
		return "", 0, fmt.Errorf("yaml line %d: expected '\"'", line)
	}
	var out strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			return out.String(), i + 1, nil
		}
		if c != '\\' {
			out.WriteByte(c)
			continue
		}
		i++
		if i >= len(s) {
			return "", 0, fmt.Errorf("yaml line %d: unterminated escape sequence in double-quoted string", line)
		}
		switch s[i] {
		case '"':
			out.WriteByte('"')
		case '\\':
			out.WriteByte('\\')
		case '/':
			out.WriteByte('/')
		case '0':
			out.WriteByte(0)
		case 'a':
			out.WriteByte('\a')
		case 'b':
			out.WriteByte('\b')
		case 't', '\t':
			out.WriteByte('\t')
		case 'n':
			out.WriteByte('\n')
		case 'v':
			out.WriteByte('\v')
		case 'f':
			out.WriteByte('\f')
		case 'r':
			out.WriteByte('\r')
		case 'e':
			out.WriteByte(0x1b)
		case ' ':
			out.WriteByte(' ')
		case 'x':
			r, next, err := parseHexRune(s, i+1, 2, line)
			if err != nil {
				return "", 0, err
			}
			out.WriteRune(r)
			i = next - 1
		case 'u':
			r, next, err := parseHexRune(s, i+1, 4, line)
			if err != nil {
				return "", 0, err
			}
			out.WriteRune(r)
			i = next - 1
		case 'U':
			r, next, err := parseHexRune(s, i+1, 8, line)
			if err != nil {
				return "", 0, err
			}
			out.WriteRune(r)
			i = next - 1
		default:
			return "", 0, fmt.Errorf("yaml line %d: invalid escape '\\%c' in double-quoted string", line, s[i])
		}
	}
	return "", 0, fmt.Errorf("yaml line %d: unterminated double-quoted string", line)
}

func parseHexRune(s string, start, width, line int) (rune, int, error) {
	if start+width > len(s) {
		return 0, 0, fmt.Errorf("yaml line %d: truncated hex escape", line)
	}
	v, err := strconv.ParseUint(s[start:start+width], 16, 32)
	if err != nil || v > utf8.MaxRune {
		return 0, 0, fmt.Errorf("yaml line %d: invalid unicode escape %q", line, s[start:start+width])
	}
	r := rune(v)
	if !utf8.ValidRune(r) {
		return 0, 0, fmt.Errorf("yaml line %d: invalid unicode escape %q", line, s[start:start+width])
	}
	return r, start + width, nil
}

func parseSingleQuoted(s string, line int) (string, int, error) {
	if len(s) == 0 || s[0] != '\'' {
		return "", 0, fmt.Errorf("yaml line %d: expected \"'\"", line)
	}
	var out strings.Builder
	for i := 1; i < len(s); i++ {
		if s[i] == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				out.WriteByte('\'')
				i++
				continue
			}
			return out.String(), i + 1, nil
		}
		out.WriteByte(s[i])
	}
	return "", 0, fmt.Errorf("yaml line %d: unterminated single-quoted string", line)
}

func parseBlockScalarHeader(s string, line int) (style byte, chomp byte, explicitIndent int, ok bool, err error) {
	if len(s) == 0 || (s[0] != '|' && s[0] != '>') {
		return 0, 0, 0, false, nil
	}
	style = s[0]
	chomp = 'c' // clip default
	rest := s[1:]
	for i := 0; i < len(rest); i++ {
		c := rest[i]
		if c == ' ' || c == '\t' {
			rem := strings.TrimSpace(rest[i:])
			if rem != "" && !strings.HasPrefix(rem, "#") {
				return 0, 0, 0, true, fmt.Errorf("yaml line %d: unexpected trailing content %q in block scalar header", line, rem)
			}
			break
		}
		if c == '#' {
			break
		}
		if c == '-' || c == '+' {
			if chomp != 'c' {
				return 0, 0, 0, true, fmt.Errorf("yaml line %d: duplicate chomping indicator in block scalar header", line)
			}
			chomp = c
			continue
		}
		if c >= '1' && c <= '9' {
			if explicitIndent != 0 {
				return 0, 0, 0, true, fmt.Errorf("yaml line %d: duplicate indentation indicator in block scalar header", line)
			}
			explicitIndent = int(c - '0')
			continue
		}
		return 0, 0, 0, true, fmt.Errorf("yaml line %d: invalid block scalar header %q", line, s)
	}
	return style, chomp, explicitIndent, true, nil
}

func foldBlockScalar(style, chomp byte, lines []string) string {
	trailing := 0
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		trailing++
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		if chomp == '+' {
			return strings.Repeat("\n", trailing)
		}
		return ""
	}

	var out strings.Builder
	if style == '|' {
		for i, ln := range lines {
			if i > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(ln)
		}
	} else {
		// Folded style ('>')
		for i, ln := range lines {
			if i == 0 {
				out.WriteString(ln)
				continue
			}
			prev := lines[i-1]
			prevMore := len(prev) > 0 && (prev[0] == ' ' || prev[0] == '\t')
			currMore := len(ln) > 0 && (ln[0] == ' ' || ln[0] == '\t')
			switch {
			case ln == "":
				out.WriteByte('\n')
			case prev == "":
				if i >= 2 && lines[i-2] != "" && !currMore && lines[i-2][0] != ' ' && lines[i-2][0] != '\t' {
					// Single blank line already emitted one '\n'
				} else {
					out.WriteByte('\n')
				}
				out.WriteString(ln)
			case prevMore || currMore:
				out.WriteByte('\n')
				out.WriteString(ln)
			default:
				out.WriteByte(' ')
				out.WriteString(ln)
			}
		}
	}

	switch chomp {
	case '-':
		// strip all trailing newlines
	case '+':
		out.WriteByte('\n')
		for range trailing {
			out.WriteByte('\n')
		}
	default:
		out.WriteByte('\n')
	}
	return out.String()
}
