package yaml

import (
	"fmt"
	"strings"
)

type yamlLine struct {
	num    int    // 1-based line number
	raw    string // raw line without \r\n
	indent int    // leading space count (-1 for blank/comment-only lines)
	text   string // trimmed content with trailing # comments stripped
}

func scanYAMLLines(src string) []yamlLine {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.TrimSuffix(src, "\n")
	rawLines := strings.Split(src, "\n")
	out := make([]yamlLine, len(rawLines))
	for i, raw := range rawLines {
		num := i + 1
		spaces := 0
		for spaces < len(raw) && raw[spaces] == ' ' {
			spaces++
		}
		rest := raw[spaces:]
		if strings.TrimSpace(rest) == "" || strings.HasPrefix(strings.TrimSpace(rest), "#") {
			out[i] = yamlLine{num: num, raw: raw, indent: -1}
			continue
		}
		out[i] = yamlLine{
			num:    num,
			raw:    raw,
			indent: spaces,
			text:   strings.TrimRight(stripLineComment(rest), " \t"),
		}
	}
	return out
}

func canOpenQuote(s string, i int) bool {
	if i == 0 {
		return true
	}
	switch s[i-1] {
	case ' ', '\t', '[', '{', ',', ':':
		return true
	default:
		return false
	}
}

func stripLineComment(s string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inSingle {
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
				} else {
					inSingle = false
				}
			}
			continue
		}
		if inDouble {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			if canOpenQuote(s, i) {
				inSingle = true
			}
		case '"':
			if canOpenQuote(s, i) {
				inDouble = true
			}
		case '#':
			if i == 0 || s[i-1] == ' ' || s[i-1] == '\t' {
				return s[:i]
			}
		}
	}
	return s
}

func (p *yamlParser) checkNoTabIndent(ln yamlLine) error {
	if ln.indent >= 0 && ln.indent < len(ln.raw) && ln.raw[ln.indent] == '\t' {
		return fmt.Errorf("yaml line %d: tabs are not allowed for indentation", ln.num)
	}
	return nil
}

func (p *yamlParser) skipIgnorable() {
	for p.pos < len(p.lines) && p.lines[p.pos].indent < 0 {
		p.pos++
	}
}

func isDocStart(ln yamlLine) bool {
	return ln.indent == 0 && (ln.text == "---" || strings.HasPrefix(ln.text, "--- "))
}

func isDocEnd(ln yamlLine) bool {
	return ln.indent == 0 && (ln.text == "..." || strings.HasPrefix(ln.text, "... "))
}

func isSeqItem(text string) bool {
	return text == "-" || (len(text) >= 2 && text[0] == '-' && (text[1] == ' ' || text[1] == '\t'))
}

func (p *yamlParser) collectPlainContinuations(first string, parentIndent int) string {
	parts := []string{first}
	blankCount := 0
	for p.pos < len(p.lines) {
		ln := p.lines[p.pos]
		if ln.indent < 0 {
			if strings.HasPrefix(strings.TrimSpace(ln.raw), "#") {
				break
			}
			blankCount++
			p.pos++
			continue
		}
		if ln.indent <= parentIndent || isDocStart(ln) || isDocEnd(ln) {
			break
		}
		if _, _, isKV := splitMappingKV(ln.text); isKV {
			break
		}
		if blankCount > 0 {
			parts = append(parts, strings.Repeat("\n", blankCount)+ln.text)
			blankCount = 0
		} else {
			parts = append(parts, " "+ln.text)
		}
		p.pos++
	}
	return strings.Join(parts, "")
}

func (p *yamlParser) parseBlockScalarBody(parentIndent int, style, chomp byte, explicitIndent int) *yamlNode {
	contentIndent := -1
	if explicitIndent > 0 {
		contentIndent = parentIndent + explicitIndent
	}
	var collected []string
	for p.pos < len(p.lines) {
		raw := p.lines[p.pos].raw
		spaces := 0
		for spaces < len(raw) && raw[spaces] == ' ' {
			spaces++
		}
		if spaces == len(raw) {
			collected = append(collected, "")
			p.pos++
			continue
		}
		if contentIndent < 0 {
			if spaces <= parentIndent {
				break
			}
			contentIndent = spaces
		}
		if spaces < contentIndent {
			break
		}
		collected = append(collected, raw[contentIndent:])
		p.pos++
	}
	return &yamlNode{Kind: yamlString, Str: foldBlockScalar(style, chomp, collected)}
}
