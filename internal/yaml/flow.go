package yaml

import (
	"fmt"
	"strings"
)

func (p *yamlParser) parseFlowFromLines(first string, startLine int) (*yamlNode, error) {
	var b strings.Builder
	b.WriteString(first)
	for !flowBalanced(b.String()) && p.pos < len(p.lines) {
		ln := p.lines[p.pos]
		p.pos++
		if ln.indent < 0 {
			continue
		}
		b.WriteByte(' ')
		b.WriteString(ln.text)
	}
	fp := &flowParser{src: b.String(), line: startLine, anchors: p.anchors}
	node, err := fp.parseValue()
	if err != nil {
		return nil, err
	}
	fp.skipWS()
	if fp.pos < len(fp.src) {
		return nil, fmt.Errorf("yaml line %d: unexpected trailing token %q in flow collection", startLine, fp.src[fp.pos:])
	}
	return node, nil
}

func flowBalanced(s string) bool {
	depth := 0
	inS, inD := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inS {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
				} else {
					inS = false
				}
			}
			continue
		}
		if inD {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inD = false
			}
			continue
		}
		switch c {
		case '\'':
			inS = true
		case '"':
			inD = true
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		}
	}
	return !inS && !inD && depth <= 0
}

type flowParser struct {
	src     string
	pos     int
	line    int
	anchors map[string]*yamlNode
	depth   int
}

func (f *flowParser) skipWS() {
	for f.pos < len(f.src) && (f.src[f.pos] == ' ' || f.src[f.pos] == '\t' || f.src[f.pos] == '\n') {
		f.pos++
	}
}

func (f *flowParser) parseValue() (*yamlNode, error) {
	f.depth++
	if f.depth > 128 {
		return nil, fmt.Errorf("yaml line %d: maximum nesting depth exceeded", f.line)
	}
	defer func() { f.depth-- }()

	f.skipWS()
	if f.pos >= len(f.src) {
		return nil, fmt.Errorf("yaml line %d: unexpected end of flow expression", f.line)
	}
	anchor := ""
	if f.src[f.pos] == '&' {
		f.pos++
		start := f.pos
		for f.pos < len(f.src) && !strings.ContainsRune(" \t,[]{}", rune(f.src[f.pos])) {
			f.pos++
		}
		anchor = f.src[start:f.pos]
		if anchor == "" {
			return nil, fmt.Errorf("yaml line %d: empty anchor name", f.line)
		}
		f.skipWS()
		if f.pos >= len(f.src) {
			return nil, fmt.Errorf("yaml line %d: expected value after anchor &%s", f.line, anchor)
		}
	}

	var node *yamlNode
	var err error
	switch f.src[f.pos] {
	case '[':
		node, err = f.parseSeq()
	case '{':
		node, err = f.parseMap()
	case '"':
		s, n, qErr := parseDoubleQuoted(f.src[f.pos:], f.line)
		if qErr != nil {
			return nil, qErr
		}
		f.pos += n
		node = &yamlNode{Kind: yamlString, Str: s}
	case '\'':
		s, n, qErr := parseSingleQuoted(f.src[f.pos:], f.line)
		if qErr != nil {
			return nil, qErr
		}
		f.pos += n
		node = &yamlNode{Kind: yamlString, Str: s}
	case '*':
		f.pos++
		start := f.pos
		for f.pos < len(f.src) && !strings.ContainsRune(" \t,[]{}:", rune(f.src[f.pos])) {
			f.pos++
		}
		alias := f.src[start:f.pos]
		target, ok := f.anchors[alias]
		if !ok {
			return nil, fmt.Errorf("yaml line %d: undefined alias \"*%s\"", f.line, alias)
		}
		node = target
	default:
		start := f.pos
		for f.pos < len(f.src) {
			c := f.src[f.pos]
			if c == ',' || c == ']' || c == '}' {
				break
			}
			if c == ':' && (f.pos+1 >= len(f.src) || strings.ContainsRune(" \t,]}", rune(f.src[f.pos+1]))) {
				break
			}
			f.pos++
		}
		node, err = parsePlainScalar(f.src[start:f.pos], f.line)
	}
	if err != nil {
		return nil, err
	}
	if anchor != "" {
		f.anchors[anchor] = node
	}
	return node, nil
}

func (f *flowParser) parseSeq() (*yamlNode, error) {
	f.pos++ // skip '['
	seq := &yamlNode{Kind: yamlSeq}
	for {
		f.skipWS()
		if f.pos >= len(f.src) {
			return nil, fmt.Errorf("yaml line %d: unterminated flow sequence '['", f.line)
		}
		if f.src[f.pos] == ']' {
			f.pos++
			return seq, nil
		}
		v, err := f.parseValue()
		if err != nil {
			return nil, err
		}
		seq.Seq = append(seq.Seq, v)
		f.skipWS()
		if f.pos >= len(f.src) {
			return nil, fmt.Errorf("yaml line %d: unterminated flow sequence '['", f.line)
		}
		if f.src[f.pos] == ',' {
			f.pos++
			continue
		}
		if f.src[f.pos] == ']' {
			f.pos++
			return seq, nil
		}
		return nil, fmt.Errorf("yaml line %d: expected ',' or ']' in flow sequence", f.line)
	}
}

func (f *flowParser) parseMap() (*yamlNode, error) {
	f.pos++ // skip '{'
	m := &yamlNode{Kind: yamlMap}
	for {
		f.skipWS()
		if f.pos >= len(f.src) {
			return nil, fmt.Errorf("yaml line %d: unterminated flow mapping '{'", f.line)
		}
		if f.src[f.pos] == '}' {
			f.pos++
			return m, nil
		}
		wasQuoted := f.src[f.pos] == '"' || f.src[f.pos] == '\''
		kNode, err := f.parseValue()
		if err != nil {
			return nil, err
		}
		kStr, err := kNode.mapKeyString()
		if err != nil {
			return nil, fmt.Errorf("yaml line %d: %w", f.line, err)
		}
		f.skipWS()
		if f.pos >= len(f.src) || f.src[f.pos] != ':' {
			return nil, fmt.Errorf("yaml line %d: expected ':' after flow mapping key %q", f.line, kStr)
		}
		f.pos++ // skip ':'
		f.skipWS()
		var val *yamlNode
		if f.pos < len(f.src) && (f.src[f.pos] == ',' || f.src[f.pos] == '}') {
			val = &yamlNode{Kind: yamlNull}
		} else {
			val, err = f.parseValue()
			if err != nil {
				return nil, err
			}
		}
		if !wasQuoted && kStr == "<<" {
			if err := applyYAMLMerge(m, val, f.line); err != nil {
				return nil, err
			}
		} else {
			setMapKey(m, kStr, val)
		}
		f.skipWS()
		if f.pos >= len(f.src) {
			return nil, fmt.Errorf("yaml line %d: unterminated flow mapping '{'", f.line)
		}
		if f.src[f.pos] == ',' {
			f.pos++
			continue
		}
		if f.src[f.pos] == '}' {
			f.pos++
			return m, nil
		}
		return nil, fmt.Errorf("yaml line %d: expected ',' or '}' in flow mapping", f.line)
	}
}

func splitMappingKV(s string) (key, val string, ok bool) {
	inS, inD := false, false
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inS {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
				} else {
					inS = false
				}
			}
			continue
		}
		if inD {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inD = false
			}
			continue
		}
		switch c {
		case '\'':
			if canOpenQuote(s, i) {
				inS = true
			}
		case '"':
			if canOpenQuote(s, i) {
				inD = true
			}
		case '[', '{':
			depth++
		case ']', '}':
			if depth > 0 {
				depth--
			}
		case ':':
			if depth == 0 && (i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t') {
				k := strings.TrimSpace(s[:i])
				if k == "" {
					return "", "", false
				}
				return k, strings.TrimSpace(s[i+1:]), true
			}
		}
	}
	return "", "", false
}

func parseMappingKey(raw string, lineNum int) (key string, isMerge bool, err error) {
	k := strings.TrimSpace(raw)
	if k == "" {
		return "", false, fmt.Errorf("yaml line %d: empty mapping key", lineNum)
	}
	if k[0] == '"' {
		s, n, err := parseDoubleQuoted(k, lineNum)
		if err != nil {
			return "", false, err
		}
		if strings.TrimSpace(k[n:]) != "" {
			return "", false, fmt.Errorf("yaml line %d: invalid quoted mapping key %q", lineNum, k)
		}
		return s, false, nil
	}
	if k[0] == '\'' {
		s, n, err := parseSingleQuoted(k, lineNum)
		if err != nil {
			return "", false, err
		}
		if strings.TrimSpace(k[n:]) != "" {
			return "", false, fmt.Errorf("yaml line %d: invalid quoted mapping key %q", lineNum, k)
		}
		return s, false, nil
	}
	if strings.HasPrefix(k, "!") {
		return "", false, fmt.Errorf("yaml line %d: unsupported YAML tag in key %q", lineNum, k)
	}
	if k == "<<" {
		return "<<", true, nil
	}
	return k, false, nil
}

func extractAnchorPrefix(s string, lineNum int) (anchor, rest string, err error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "&") {
		return "", s, nil
	}
	sp := strings.IndexAny(s, " \t")
	if sp < 0 {
		name := s[1:]
		if name == "" {
			return "", "", fmt.Errorf("yaml line %d: empty anchor name", lineNum)
		}
		return name, "", nil
	}
	name := s[1:sp]
	if name == "" {
		return "", "", fmt.Errorf("yaml line %d: empty anchor name", lineNum)
	}
	return name, strings.TrimSpace(s[sp+1:]), nil
}

func setMapKey(m *yamlNode, key string, val *yamlNode) {
	for i := range m.Map {
		if m.Map[i].Key == key {
			m.Map[i].Val = val
			return
		}
	}
	m.Map = append(m.Map, yamlKV{Key: key, Val: val})
}

func applyYAMLMerge(dst, src *yamlNode, lineNum int) error {
	mergeOne := func(m *yamlNode) {
		for _, kv := range m.Map {
			exists := false
			for _, existing := range dst.Map {
				if existing.Key == kv.Key {
					exists = true
					break
				}
			}
			if !exists {
				dst.Map = append(dst.Map, kv)
			}
		}
	}
	if src == nil {
		return fmt.Errorf("yaml line %d: merge key '<<' expects a mapping", lineNum)
	}
	if src.Kind == yamlMap {
		mergeOne(src)
		return nil
	}
	if src.Kind == yamlSeq {
		for _, elem := range src.Seq {
			if elem == nil || elem.Kind != yamlMap {
				return fmt.Errorf("yaml line %d: merge key '<<' sequence elements must be mappings", lineNum)
			}
			mergeOne(elem)
		}
		return nil
	}
	return fmt.Errorf("yaml line %d: merge key '<<' expects a mapping or sequence of mappings", lineNum)
}
