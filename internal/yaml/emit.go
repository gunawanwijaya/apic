package yaml

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FromJSON converts a JSON document (or YAML input via ToJSON) into a deterministic,
// key-order-preserving YAML 1.2 (Core Schema) document.
func FromJSON(raw []byte) ([]byte, error) {
	trimmed := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	ws := bytes.TrimSpace(trimmed)
	if len(ws) == 0 {
		return nil, fmt.Errorf("yaml: empty input")
	}
	if !json.Valid(ws) {
		var err error
		ws, err = ToJSON(trimmed)
		if err != nil {
			return nil, err
		}
	}

	root, err := decodeOrderedJSON(ws)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.Grow(len(ws) + len(ws)/8)
	if err := emitBlockNode(&buf, root, 0, true, 0); err != nil {
		return nil, err
	}
	if buf.Len() == 0 || buf.Bytes()[buf.Len()-1] != '\n' {
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

func decodeOrderedJSON(ws []byte) (*yamlNode, error) {
	dec := json.NewDecoder(bytes.NewReader(ws))
	dec.UseNumber()
	node, err := readJSONValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if tok, extraErr := dec.Token(); extraErr != io.EOF {
		return nil, fmt.Errorf("yaml: unexpected trailing JSON token %v", tok)
	}
	return node, nil
}

func readJSONValue(dec *json.Decoder, depth int) (*yamlNode, error) {
	if depth > 256 {
		return nil, fmt.Errorf("yaml: maximum nesting depth exceeded")
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case nil:
		return &yamlNode{Kind: yamlNull}, nil
	case bool:
		return &yamlNode{Kind: yamlBool, Bool: v}, nil
	case json.Number:
		s := v.String()
		if s != "-0" && !strings.ContainsAny(s, ".eE") {
			if iv, iErr := strconv.ParseInt(s, 10, 64); iErr == nil {
				return &yamlNode{Kind: yamlInt, Int: iv}, nil
			}
		}
		return &yamlNode{Kind: yamlFloat, Float: s}, nil
	case string:
		return &yamlNode{Kind: yamlString, Str: v}, nil
	case json.Delim:
		switch v {
		case '[':
			seq := &yamlNode{Kind: yamlSeq}
			for dec.More() {
				elem, eErr := readJSONValue(dec, depth+1)
				if eErr != nil {
					return nil, eErr
				}
				seq.Seq = append(seq.Seq, elem)
			}
			if _, cErr := dec.Token(); cErr != nil {
				return nil, cErr
			}
			return seq, nil
		case '{':
			m := &yamlNode{Kind: yamlMap}
			for dec.More() {
				kTok, kErr := dec.Token()
				if kErr != nil {
					return nil, kErr
				}
				kStr, _ := kTok.(string)
				val, vErr := readJSONValue(dec, depth+1)
				if vErr != nil {
					return nil, vErr
				}
				setMapKey(m, kStr, val)
			}
			if _, cErr := dec.Token(); cErr != nil {
				return nil, cErr
			}
			return m, nil
		}
	}
	return nil, fmt.Errorf("yaml: unsupported JSON token %T", tok)
}

func emitBlockNode(buf *bytes.Buffer, n *yamlNode, indent int, atLineStart bool, depth int) error {
	if depth > 256 {
		return fmt.Errorf("yaml: maximum nesting depth exceeded")
	}
	if n == nil {
		n = &yamlNode{Kind: yamlNull}
	}
	switch n.Kind {
	case yamlNull, yamlBool, yamlInt, yamlFloat, yamlString:
		if atLineStart && indent > 0 {
			writeSpaces(buf, indent)
		}
		emitScalarValue(buf, n, indent)
		buf.WriteByte('\n')
		return nil

	case yamlSeq:
		if len(n.Seq) == 0 {
			if atLineStart && indent > 0 {
				writeSpaces(buf, indent)
			}
			buf.WriteString("[]\n")
			return nil
		}
		for i, item := range n.Seq {
			if i > 0 || atLineStart {
				writeSpaces(buf, indent)
			}
			if item == nil {
				item = &yamlNode{Kind: yamlNull}
			}
			switch {
			case item.Kind == yamlSeq && len(item.Seq) > 0:
				buf.WriteString("-\n")
				if err := emitBlockNode(buf, item, indent+2, true, depth+1); err != nil {
					return err
				}
			case item.Kind == yamlMap && len(item.Map) > 0:
				buf.WriteString("- ")
				if err := emitMapEntries(buf, item.Map, indent+2, false, depth+1); err != nil {
					return err
				}
			default:
				buf.WriteString("- ")
				if err := emitBlockNode(buf, item, indent+2, false, depth+1); err != nil {
					return err
				}
			}
		}
		return nil

	case yamlMap:
		if len(n.Map) == 0 {
			if atLineStart && indent > 0 {
				writeSpaces(buf, indent)
			}
			buf.WriteString("{}\n")
			return nil
		}
		return emitMapEntries(buf, n.Map, indent, atLineStart, depth+1)
	default:
		return fmt.Errorf("yaml: invalid node kind %d", n.Kind)
	}
}

func emitMapEntries(buf *bytes.Buffer, entries []yamlKV, indent int, firstAtLineStart bool, depth int) error {
	for i, kv := range entries {
		if i > 0 || firstAtLineStart {
			writeSpaces(buf, indent)
		}
		buf.WriteString(formatYAMLKey(kv.Key))
		val := kv.Val
		if val == nil {
			val = &yamlNode{Kind: yamlNull}
		}
		switch {
		case val.Kind == yamlMap && len(val.Map) > 0:
			buf.WriteString(":\n")
			if err := emitMapEntries(buf, val.Map, indent+2, true, depth+1); err != nil {
				return err
			}
		case val.Kind == yamlSeq && len(val.Seq) > 0:
			buf.WriteString(":\n")
			if err := emitBlockNode(buf, val, indent+2, true, depth+1); err != nil {
				return err
			}
		default:
			buf.WriteString(": ")
			if err := emitBlockNode(buf, val, indent, false, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func emitScalarValue(buf *bytes.Buffer, n *yamlNode, indent int) {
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
		f := n.Float
		if !strings.ContainsAny(f, ".eE") {
			f += ".0"
		}
		buf.WriteString(f)
	case yamlString:
		if canUseLiteralBlock(n.Str) {
			writeLiteralBlock(buf, n.Str, indent+2)
			return
		}
		if needsYAMLQuoting(n.Str, false) {
			writeDoubleQuoted(buf, n.Str)
			return
		}
		buf.WriteString(n.Str)
	}
}

func canUseLiteralBlock(s string) bool {
	if !strings.Contains(s, "\n") || !utf8.ValidString(s) {
		return false
	}
	if s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || strings.HasSuffix(s, "\n\n") {
		return false
	}
	for _, r := range s {
		if r == '\n' {
			continue
		}
		if r == '\r' || r == '\t' || unicode.IsControl(r) {
			return false
		}
	}
	// Avoid lines with trailing spaces before newline (fragile in editors/git).
	for line := range strings.SplitSeq(strings.TrimSuffix(s, "\n"), "\n") {
		if strings.HasSuffix(line, " ") {
			return false
		}
	}
	return true
}

func writeLiteralBlock(buf *bytes.Buffer, s string, contentIndent int) {
	hasTrailingNL := strings.HasSuffix(s, "\n")
	if hasTrailingNL {
		buf.WriteString("|\n")
		s = s[:len(s)-1]
	} else {
		buf.WriteString("|-\n")
	}
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			buf.WriteByte('\n')
		}
		if line != "" {
			writeSpaces(buf, contentIndent)
			buf.WriteString(line)
		}
	}
}

func formatYAMLKey(k string) string {
	if k == "<<" || needsYAMLQuoting(k, true) {
		var b bytes.Buffer
		writeDoubleQuoted(&b, k)
		return b.String()
	}
	return k
}

func needsYAMLQuoting(s string, isKey bool) bool {
	if s == "" || !utf8.ValidString(s) {
		return true
	}
	if s[0] == ' ' || s[len(s)-1] == ' ' || strings.ContainsAny(s, "\t\r\n'\"") {
		return true
	}
	switch s[0] {
	case '-', '?', ':', ',', '[', ']', '{', '}', '#', '&', '*', '!', '|', '>', '%', '@', '`', '~':
		return true
	}
	if s == "---" || s == "..." || strings.HasPrefix(s, "--- ") || strings.HasPrefix(s, "... ") {
		return true
	}
	// Quote YAML 1.1 boolean aliases too so external YAML 1.1 parsers (PyYAML, go-yaml v2) stay lossless.
	switch strings.ToLower(s) {
	case "y", "n", "yes", "no", "on", "off":
		return true
	}
	for i, r := range s {
		if unicode.IsControl(r) || r == '\uFEFF' || r == '\u0085' || r == '\u2028' || r == '\u2029' {
			return true
		}
		if isKey && (r == ':' || r == '#' || r == '[' || r == ']' || r == '{' || r == '}' || r == ',') {
			return true
		}
		if r == '#' && i > 0 && s[i-1] == ' ' {
			return true
		}
		if r == ':' && (i+1 == len(s) || s[i+1] == ' ') {
			return true
		}
	}
	// Guarantee round-trip string preservation against our own YAML 1.2 scalar parser.
	parsed, err := parsePlainScalar(s, 1)
	return err != nil || parsed.Kind != yamlString || parsed.Str != s
}

func writeDoubleQuoted(buf *bytes.Buffer, s string) {
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		case 0:
			buf.WriteString(`\0`)
		default:
			if r < 0x20 || r == 0x7f || r == '\u0085' || r == '\u2028' || r == '\u2029' || r == '\uFEFF' {
				if r <= 0xFFFF {
					fmt.Fprintf(buf, `\u%04x`, r)
				} else {
					fmt.Fprintf(buf, `\U%08x`, r)
				}
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

func writeSpaces(buf *bytes.Buffer, n int) {
	for range n {
		buf.WriteByte(' ')
	}
}
