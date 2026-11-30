package yaml

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type yamlParser struct {
	lines   []yamlLine
	pos     int
	anchors map[string]*yamlNode
	depth   int
}

// ToJSON converts a YAML 1.2 (Core Schema) document into order-preserving JSON.
// Valid JSON inputs bypass the YAML parser via a zero-overhead fast-path.
func ToJSON(raw []byte) ([]byte, error) {
	trimmed := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	wsTrimmed := bytes.TrimSpace(trimmed)
	if len(wsTrimmed) == 0 {
		return nil, fmt.Errorf("yaml: empty document")
	}
	if (wsTrimmed[0] == '{' || wsTrimmed[0] == '[') && json.Valid(wsTrimmed) {
		return wsTrimmed, nil
	}

	p := &yamlParser{
		lines:   scanYAMLLines(string(trimmed)),
		anchors: make(map[string]*yamlNode),
	}

	p.skipIgnorable()
	for p.pos < len(p.lines) && strings.HasPrefix(p.lines[p.pos].text, "%") {
		txt := p.lines[p.pos].text
		if !strings.HasPrefix(txt, "%YAML") {
			return nil, fmt.Errorf("yaml line %d: unsupported YAML directive %q", p.lines[p.pos].num, txt)
		}
		p.pos++
		p.skipIgnorable()
	}
	if p.pos < len(p.lines) && isDocStart(p.lines[p.pos]) {
		rest := strings.TrimSpace(strings.TrimPrefix(p.lines[p.pos].text, "---"))
		if rest == "" {
			p.pos++
			p.skipIgnorable()
		} else {
			p.lines[p.pos].text = rest
		}
	}
	if p.pos >= len(p.lines) || isDocEnd(p.lines[p.pos]) {
		return nil, fmt.Errorf("yaml: empty document")
	}

	root, err := p.parseBlockNode(p.lines[p.pos].indent)
	if err != nil {
		return nil, err
	}

	p.skipIgnorable()
	if p.pos < len(p.lines) && isDocEnd(p.lines[p.pos]) {
		p.pos++
		p.skipIgnorable()
	}
	if p.pos < len(p.lines) {
		if isDocStart(p.lines[p.pos]) {
			return nil, fmt.Errorf("yaml line %d: multiple YAML documents are not supported", p.lines[p.pos].num)
		}
		return nil, fmt.Errorf("yaml line %d: unexpected trailing content %q", p.lines[p.pos].num, p.lines[p.pos].text)
	}

	var out bytes.Buffer
	if err := emitYAMLNodeJSON(&out, root, 0); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (p *yamlParser) parseBlockNode(minIndent int) (*yamlNode, error) {
	p.depth++
	if p.depth > 128 {
		return nil, fmt.Errorf("yaml: maximum nesting depth exceeded")
	}
	defer func() { p.depth-- }()

	p.skipIgnorable()
	if p.pos >= len(p.lines) {
		return &yamlNode{Kind: yamlNull}, nil
	}
	ln := p.lines[p.pos]
	if err := p.checkNoTabIndent(ln); err != nil {
		return nil, err
	}
	if ln.indent < minIndent {
		return &yamlNode{Kind: yamlNull}, nil
	}
	if strings.HasPrefix(ln.text, "?") && (len(ln.text) == 1 || ln.text[1] == ' ' || ln.text[1] == '\t') {
		return nil, fmt.Errorf("yaml line %d: explicit complex mapping keys ('?') are not supported", ln.num)
	}
	if isSeqItem(ln.text) {
		return p.parseBlockSeq(ln.indent)
	}
	if _, _, ok := splitMappingKV(ln.text); ok {
		return p.parseBlockMap(ln.indent)
	}
	if ln.text[0] == '{' || ln.text[0] == '[' {
		p.pos++
		return p.parseFlowFromLines(ln.text, ln.num)
	}
	if style, chomp, expIndent, isBlk, err := parseBlockScalarHeader(ln.text, ln.num); isBlk {
		if err != nil {
			return nil, err
		}
		p.pos++
		return p.parseBlockScalarBody(ln.indent, style, chomp, expIndent), nil
	}
	return p.parseInlineValue(ln.text, ln.indent, ln.num, true)
}

func (p *yamlParser) parseBlockSeq(seqIndent int) (*yamlNode, error) {
	seq := &yamlNode{Kind: yamlSeq}
	for {
		p.skipIgnorable()
		if p.pos >= len(p.lines) {
			break
		}
		ln := p.lines[p.pos]
		if err := p.checkNoTabIndent(ln); err != nil {
			return nil, err
		}
		if isDocStart(ln) || isDocEnd(ln) || ln.indent < seqIndent {
			break
		}
		if ln.indent > seqIndent {
			return nil, fmt.Errorf("yaml line %d: unexpected indentation %d in sequence (expected %d)", ln.num, ln.indent, seqIndent)
		}
		if !isSeqItem(ln.text) {
			break
		}

		item, err := p.parseSeqItem(ln, seqIndent)
		if err != nil {
			return nil, err
		}
		seq.Seq = append(seq.Seq, item)
	}
	return seq, nil
}

func (p *yamlParser) parseSeqItem(ln yamlLine, seqIndent int) (*yamlNode, error) {
	afterDash := ln.text[1:]
	sp := 0
	for sp < len(afterDash) && afterDash[sp] == ' ' {
		sp++
	}
	if sp < len(afterDash) && afterDash[sp] == '\t' {
		return nil, fmt.Errorf("yaml line %d: tabs are not allowed after '-'", ln.num)
	}
	rest := strings.TrimSpace(afterDash)
	p.pos++

	if rest == "" {
		p.skipIgnorable()
		if p.pos >= len(p.lines) || p.lines[p.pos].indent <= seqIndent || isDocStart(p.lines[p.pos]) || isDocEnd(p.lines[p.pos]) {
			return &yamlNode{Kind: yamlNull}, nil
		}
		return p.parseBlockNode(seqIndent + 1)
	}

	itemCol := seqIndent + 1 + sp
	anchor, valRest, err := extractAnchorPrefix(rest, ln.num)
	if err != nil {
		return nil, err
	}
	if valRest == "" {
		node, err := p.parseNestedAfterKey(seqIndent, true)
		if err != nil {
			return nil, err
		}
		if anchor != "" {
			p.anchors[anchor] = node
		}
		return node, nil
	}

	var node *yamlNode
	if isSeqItem(valRest) {
		synth := yamlLine{num: ln.num, raw: ln.raw, indent: itemCol, text: valRest}
		first, err := p.parseSeqItem(synth, itemCol)
		if err != nil {
			return nil, err
		}
		restSeq, err := p.parseBlockSeq(itemCol)
		if err != nil {
			return nil, err
		}
		node = &yamlNode{Kind: yamlSeq, Seq: append([]*yamlNode{first}, restSeq.Seq...)}
	} else if kRaw, vRaw, ok := splitMappingKV(valRest); ok {
		node, err = p.parseCompactMap(kRaw, vRaw, ln.num, itemCol)
		if err != nil {
			return nil, err
		}
	} else {
		node, err = p.parseInlineValue(valRest, seqIndent, ln.num, false)
		if err != nil {
			return nil, err
		}
	}
	if anchor != "" {
		p.anchors[anchor] = node
	}
	return node, nil
}

func (p *yamlParser) parseCompactMap(firstK, firstV string, firstLine, mapIndent int) (*yamlNode, error) {
	m := &yamlNode{Kind: yamlMap}
	if err := p.addMapEntry(m, firstK, firstV, firstLine, mapIndent); err != nil {
		return nil, err
	}
	if err := p.parseBlockMapEntries(m, mapIndent); err != nil {
		return nil, err
	}
	return m, nil
}

func (p *yamlParser) parseBlockMap(mapIndent int) (*yamlNode, error) {
	m := &yamlNode{Kind: yamlMap}
	if err := p.parseBlockMapEntries(m, mapIndent); err != nil {
		return nil, err
	}
	return m, nil
}

func (p *yamlParser) parseBlockMapEntries(m *yamlNode, mapIndent int) error {
	for {
		p.skipIgnorable()
		if p.pos >= len(p.lines) {
			break
		}
		ln := p.lines[p.pos]
		if err := p.checkNoTabIndent(ln); err != nil {
			return err
		}
		if isDocStart(ln) || isDocEnd(ln) || ln.indent < mapIndent {
			break
		}
		if ln.indent > mapIndent {
			return fmt.Errorf("yaml line %d: unexpected indentation %d in mapping (expected %d)", ln.num, ln.indent, mapIndent)
		}
		if strings.HasPrefix(ln.text, "?") && (len(ln.text) == 1 || ln.text[1] == ' ' || ln.text[1] == '\t') {
			return fmt.Errorf("yaml line %d: explicit complex mapping keys ('?') are not supported", ln.num)
		}
		if isSeqItem(ln.text) {
			break
		}
		kRaw, vRaw, ok := splitMappingKV(ln.text)
		if !ok {
			return fmt.Errorf("yaml line %d: expected mapping key: value, got %q", ln.num, ln.text)
		}
		p.pos++
		if err := p.addMapEntry(m, kRaw, vRaw, ln.num, mapIndent); err != nil {
			return err
		}
	}
	return nil
}

func (p *yamlParser) addMapEntry(m *yamlNode, kRaw, vRaw string, lineNum, mapIndent int) error {
	keyStr, isMerge, err := parseMappingKey(kRaw, lineNum)
	if err != nil {
		return err
	}
	anchor, valRest, err := extractAnchorPrefix(vRaw, lineNum)
	if err != nil {
		return err
	}

	var val *yamlNode
	if valRest == "" {
		val, err = p.parseNestedAfterKey(mapIndent, false)
		if err != nil {
			return err
		}
	} else {
		val, err = p.parseInlineValue(valRest, mapIndent, lineNum, false)
		if err != nil {
			return err
		}
	}
	if anchor != "" {
		p.anchors[anchor] = val
	}

	if isMerge {
		return applyYAMLMerge(m, val, lineNum)
	}
	setMapKey(m, keyStr, val)
	return nil
}

func (p *yamlParser) parseNestedAfterKey(parentIndent int, strictSeq bool) (*yamlNode, error) {
	p.skipIgnorable()
	if p.pos >= len(p.lines) {
		return &yamlNode{Kind: yamlNull}, nil
	}
	next := p.lines[p.pos]
	if isDocStart(next) || isDocEnd(next) {
		return &yamlNode{Kind: yamlNull}, nil
	}
	if err := p.checkNoTabIndent(next); err != nil {
		return nil, err
	}
	if !strictSeq && next.indent == parentIndent && isSeqItem(next.text) {
		return p.parseBlockSeq(parentIndent)
	}
	if next.indent <= parentIndent {
		return &yamlNode{Kind: yamlNull}, nil
	}
	return p.parseBlockNode(parentIndent + 1)
}

func (p *yamlParser) parseInlineValue(valStr string, parentIndent, lineNum int, consumeCurrent bool) (*yamlNode, error) {
	if consumeCurrent {
		p.pos++
	}
	anchor, rest, err := extractAnchorPrefix(valStr, lineNum)
	if err != nil {
		return nil, err
	}
	if rest == "" {
		node, err := p.parseNestedAfterKey(parentIndent, false)
		if err != nil {
			return nil, err
		}
		if anchor != "" {
			p.anchors[anchor] = node
		}
		return node, nil
	}

	var node *yamlNode
	switch {
	case strings.HasPrefix(rest, "*"):
		alias := strings.TrimSpace(rest[1:])
		if alias == "" || strings.ContainsAny(alias, " \t,[]{}") {
			return nil, fmt.Errorf("yaml line %d: invalid alias %q", lineNum, rest)
		}
		target, ok := p.anchors[alias]
		if !ok {
			return nil, fmt.Errorf("yaml line %d: undefined alias \"*%s\"", lineNum, alias)
		}
		node = target
	case rest[0] == '{' || rest[0] == '[':
		node, err = p.parseFlowFromLines(rest, lineNum)
	case rest[0] == '"':
		s, qErr := p.parseQuotedFromLines(rest, '"', lineNum)
		if qErr != nil {
			return nil, qErr
		}
		node = &yamlNode{Kind: yamlString, Str: s}
	case rest[0] == '\'':
		s, qErr := p.parseQuotedFromLines(rest, '\'', lineNum)
		if qErr != nil {
			return nil, qErr
		}
		node = &yamlNode{Kind: yamlString, Str: s}
	default:
		if style, chomp, expIndent, isBlk, bErr := parseBlockScalarHeader(rest, lineNum); isBlk {
			if bErr != nil {
				return nil, bErr
			}
			node = p.parseBlockScalarBody(parentIndent, style, chomp, expIndent)
		} else {
			full := p.collectPlainContinuations(rest, parentIndent)
			node, err = parsePlainScalar(full, lineNum)
		}
	}
	if err != nil {
		return nil, err
	}
	if anchor != "" {
		p.anchors[anchor] = node
	}
	return node, nil
}

func (p *yamlParser) parseQuotedFromLines(first string, quote byte, lineNum int) (string, error) {
	findClose := findDoubleQuotedClose
	parseFn := parseDoubleQuoted
	untermErr := "unterminated double-quoted string"
	if quote == '\'' {
		findClose = findSingleQuotedClose
		parseFn = parseSingleQuoted
		untermErr = "unterminated single-quoted string"
	}

	buf := first
	end := findClose(buf)
	for end < 0 && p.pos < len(p.lines) {
		ln := p.lines[p.pos]
		if isDocStart(ln) || isDocEnd(ln) {
			break
		}
		p.pos++
		buf += "\n" + ln.raw
		end = findClose(buf)
	}
	if end < 0 {
		return "", fmt.Errorf("yaml line %d: %s", lineNum, untermErr)
	}
	trailing := strings.TrimSpace(stripLineComment(buf[end:]))
	if trailing != "" {
		return "", fmt.Errorf("yaml line %d: unexpected trailing content %q after quoted string", lineNum, trailing)
	}
	s, _, err := parseFn(buf[:end], lineNum)
	return s, err
}
