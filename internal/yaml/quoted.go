package yaml

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

func findDoubleQuotedClose(s string) int {
	if len(s) == 0 || s[0] != '"' {
		return -1
	}
	for i := 1; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			return i + 1
		}
	}
	return -1
}

func findSingleQuotedClose(s string) int {
	if len(s) == 0 || s[0] != '\'' {
		return -1
	}
	for i := 1; i < len(s); i++ {
		if s[i] == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				i++
				continue
			}
			return i + 1
		}
	}
	return -1
}

func foldQuotedNewline(s string, i int, out []byte, trimFloor int) ([]byte, int) {
	for len(out) > trimFloor && (out[len(out)-1] == ' ' || out[len(out)-1] == '\t') {
		out = out[:len(out)-1]
	}
	nlCount := 1
	for i+1 < len(s) {
		nc := s[i+1]
		if nc == ' ' || nc == '\t' {
			i++
			continue
		}
		if nc == '\n' {
			nlCount++
			i++
			continue
		}
		break
	}
	if nlCount == 1 {
		out = append(out, ' ')
	} else {
		for range nlCount - 1 {
			out = append(out, '\n')
		}
	}
	return out, i
}

func parseDoubleQuoted(s string, line int) (string, int, error) {
	if len(s) == 0 || s[0] != '"' {
		return "", 0, fmt.Errorf("yaml line %d: expected '\"'", line)
	}
	var out []byte
	trimFloor := 0
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			return string(out), i + 1, nil
		}
		if c == '\n' {
			out, i = foldQuotedNewline(s, i, out, trimFloor)
			trimFloor = len(out)
			continue
		}
		if c != '\\' {
			out = append(out, c)
			if c != ' ' && c != '\t' {
				trimFloor = len(out)
			}
			continue
		}
		i++
		if i >= len(s) {
			return "", 0, fmt.Errorf("yaml line %d: unterminated escape sequence in double-quoted string", line)
		}
		switch s[i] {
		case '\n':
			for i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\t') {
				i++
			}
		case '"':
			out = append(out, '"')
		case '\\':
			out = append(out, '\\')
		case '/':
			out = append(out, '/')
		case '0':
			out = append(out, 0)
		case 'a':
			out = append(out, '\a')
		case 'b':
			out = append(out, '\b')
		case 't', '\t':
			out = append(out, '\t')
		case 'n':
			out = append(out, '\n')
		case 'v':
			out = append(out, '\v')
		case 'f':
			out = append(out, '\f')
		case 'r':
			out = append(out, '\r')
		case 'e':
			out = append(out, 0x1b)
		case ' ':
			out = append(out, ' ')
		case 'x':
			r, next, err := parseHexRune(s, i+1, 2, line)
			if err != nil {
				return "", 0, err
			}
			out = utf8.AppendRune(out, r)
			i = next - 1
		case 'u':
			r, next, err := parseHexRune(s, i+1, 4, line)
			if err != nil {
				return "", 0, err
			}
			out = utf8.AppendRune(out, r)
			i = next - 1
		case 'U':
			r, next, err := parseHexRune(s, i+1, 8, line)
			if err != nil {
				return "", 0, err
			}
			out = utf8.AppendRune(out, r)
			i = next - 1
		default:
			return "", 0, fmt.Errorf("yaml line %d: invalid escape '\\%c' in double-quoted string", line, s[i])
		}
		trimFloor = len(out)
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
	var out []byte
	trimFloor := 0
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				out = append(out, '\'')
				trimFloor = len(out)
				i++
				continue
			}
			return string(out), i + 1, nil
		}
		if c == '\n' {
			out, i = foldQuotedNewline(s, i, out, trimFloor)
			trimFloor = len(out)
			continue
		}
		out = append(out, c)
		if c != ' ' && c != '\t' {
			trimFloor = len(out)
		}
	}
	return "", 0, fmt.Errorf("yaml line %d: unterminated single-quoted string", line)
}
