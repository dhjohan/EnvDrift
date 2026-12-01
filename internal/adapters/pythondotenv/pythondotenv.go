package pythondotenv

import (
	"strings"
	"unicode/utf8"

	"github.com/envdrift/envdrift/internal/core"
)

type Adapter struct{}

func New() Adapter {
	return Adapter{}
}

func (Adapter) ID() string {
	return "python-dotenv"
}

func (Adapter) Run(data []byte, baseEnv map[string]string) core.ProfileResult {
	if !utf8.Valid(data) {
		return core.ProfileResult{
			Profile:    "python-dotenv",
			Accepted:   false,
			Diagnostic: "UnicodeDecodeError: input is not valid UTF-8",
			Values:     map[string]core.Value{},
		}
	}
	src := strings.TrimPrefix(string(data), "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	bindings := parseBindings([]rune(src))
	resolved := resolveVariables(bindings, baseEnv)
	values := make(map[string]core.Value, len(resolved))
	for k, v := range resolved {
		if v == nil {
			values[k] = core.Value{State: core.StateNull}
			continue
		}
		state := core.StateString
		if *v == "" {
			state = core.StateEmpty
		}
		values[k] = core.Value{State: state, Value: *v}
	}
	return core.ProfileResult{
		Profile:  "python-dotenv",
		Accepted: true,
		Values:   values,
	}
}

type binding struct {
	key   string
	value *string
}

func isPythonWS(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\f', '\v', 0x1c, 0x1d, 0x1e, 0x1f, 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

func isNonNewlineWS(r rune) bool {
	return isPythonWS(r) && r != '\n' && r != '\r'
}

func hasPrefix(s []rune, i int, prefix string) bool {
	for j, r := range prefix {
		if i+j >= len(s) || s[i+j] != r {
			return false
		}
	}
	return true
}

func skipMultilineWS(s []rune, i int) int {
	for i < len(s) && isPythonWS(s[i]) {
		i++
	}
	return i
}

func skipNonNewlineWS(s []rune, i int) int {
	for i < len(s) && isNonNewlineWS(s[i]) {
		i++
	}
	return i
}

func parseBindings(s []rune) []binding {
	var out []binding
	pos := 0
	for pos < len(s) {
		pos = skipMultilineWS(s, pos)
		if pos >= len(s) {
			break
		}
		if hasPrefix(s, pos, "export") && pos+6 < len(s) && isNonNewlineWS(s[pos+6]) {
			pos = skipNonNewlineWS(s, pos+6)
		}
		if pos >= len(s) {
			break
		}
		key, value, next := parseBinding(s, pos)
		if key != "" {
			out = append(out, binding{key: key, value: value})
		}
		pos = next
	}
	return out
}

func parseBinding(s []rune, pos int) (string, *string, int) {
	if s[pos] == '#' {
		next, _ := consumeCommentAndEOL(s, pos)
		return "", nil, next
	}
	var err error
	var key string
	if s[pos] == '\'' {
		key, pos, err = parseSingleQuotedKey(s, pos)
	} else {
		key, pos, err = parseUnquotedKey(s, pos)
	}
	if err != nil {
		return "", nil, skipRestOfLine(s, pos)
	}
	pos = skipNonNewlineWS(s, pos)
	if pos < len(s) && s[pos] == '=' {
		eqEnd := pos + 1
		for eqEnd < len(s) && isNonNewlineWS(s[eqEnd]) {
			eqEnd++
		}
		eqLen := eqEnd - pos
		pos = eqEnd
		var value *string
		if eqLen > 1 && pos < len(s) && s[pos] == '#' {
			empty := ""
			value = &empty
		} else {
			value, pos, err = parseValue(s, pos)
			if err != nil {
				return "", nil, skipRestOfLine(s, pos)
			}
		}
		next, ok := consumeCommentAndEOL(s, pos)
		if !ok {
			return "", nil, next
		}
		return key, value, next
	}
	next, ok := consumeCommentAndEOL(s, pos)
	if !ok {
		return "", nil, next
	}
	return key, nil, next
}

func consumeCommentAndEOL(s []rune, pos int) (int, bool) {
	pos = skipNonNewlineWS(s, pos)
	if pos < len(s) && s[pos] == '#' {
		for pos < len(s) && s[pos] != '\r' && s[pos] != '\n' {
			pos++
		}
	}
	pos = skipNonNewlineWS(s, pos)
	if pos >= len(s) {
		return len(s), true
	}
	if s[pos] == '\r' && pos+1 < len(s) && s[pos+1] == '\n' {
		return pos + 2, true
	}
	if s[pos] == '\n' || s[pos] == '\r' {
		return pos + 1, true
	}
	return skipRestOfLine(s, pos), false
}

func skipRestOfLine(s []rune, pos int) int {
	for pos < len(s) && s[pos] != '\r' && s[pos] != '\n' {
		pos++
	}
	if pos >= len(s) {
		return len(s)
	}
	if s[pos] == '\r' && pos+1 < len(s) && s[pos+1] == '\n' {
		return pos + 2
	}
	return pos + 1
}

func parseSingleQuotedKey(s []rune, pos int) (string, int, error) {
	i := pos + 1
	start := i
	for i < len(s) && s[i] != '\'' {
		i++
	}
	if i >= len(s) || i == start {
		return "", pos, errParse
	}
	return string(s[start:i]), i + 1, nil
}

func parseUnquotedKey(s []rune, pos int) (string, int, error) {
	i := pos
	for i < len(s) && s[i] != '=' && s[i] != '#' && !isPythonWS(s[i]) {
		i++
	}
	if i == pos {
		return "", pos, errParse
	}
	return string(s[pos:i]), i, nil
}

func parseValue(s []rune, pos int) (*string, int, error) {
	if pos >= len(s) || s[pos] == '\n' || s[pos] == '\r' {
		empty := ""
		return &empty, pos, nil
	}
	if s[pos] == '\'' {
		return parseQuoted(s, pos, '\'')
	}
	if s[pos] == '"' {
		return parseQuoted(s, pos, '"')
	}
	return parseUnquotedValue(s, pos)
}

func parseQuoted(s []rune, pos int, quote rune) (*string, int, error) {
	i := pos + 1
	var content []rune
	for {
		if i >= len(s) {
			return nil, pos, errParse
		}
		c := s[i]
		if c == '\\' {
			if i+1 >= len(s) {
				return nil, pos, errParse
			}
			content = append(content, c, s[i+1])
			i += 2
			continue
		}
		if c == quote {
			v := decodeEscapes(string(content), quote)
			return &v, i + 1, nil
		}
		content = append(content, c)
		i++
	}
}

func decodeEscapes(content string, quote rune) string {
	var b strings.Builder
	runes := []rune(content)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c != '\\' || i+1 >= len(runes) {
			b.WriteRune(c)
			continue
		}
		next := runes[i+1]
		if quote == '\'' {
			if next == '\\' || next == '\'' {
				b.WriteRune(next)
				i++
				continue
			}
			b.WriteRune(c)
			continue
		}
		switch next {
		case '\\', '\'', '"':
			b.WriteRune(next)
			i++
		case 'a':
			b.WriteRune('\a')
			i++
		case 'b':
			b.WriteRune('\b')
			i++
		case 'f':
			b.WriteRune('\f')
			i++
		case 'n':
			b.WriteRune('\n')
			i++
		case 'r':
			b.WriteRune('\r')
			i++
		case 't':
			b.WriteRune('\t')
			i++
		case 'v':
			b.WriteRune('\v')
			i++
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

func parseUnquotedValue(s []rune, pos int) (*string, int, error) {
	start := pos
	for pos < len(s) && s[pos] != '\r' && s[pos] != '\n' {
		pos++
	}
	part := s[start:pos]
	cut := len(part)
	for i := 0; i < len(part); i++ {
		if part[i] == '#' && i > 0 && isPythonWS(part[i-1]) {
			j := i - 1
			for j > 0 && isPythonWS(part[j-1]) {
				j--
			}
			cut = j
			break
		}
	}
	part = part[:cut]
	end := len(part)
	for end > 0 && isPythonWS(part[end-1]) {
		end--
	}
	v := string(part[:end])
	return &v, pos, nil
}

func resolveVariables(bindings []binding, baseEnv map[string]string) map[string]*string {
	newValues := map[string]*string{}
	for _, b := range bindings {
		if b.value == nil {
			newValues[b.key] = nil
			continue
		}
		result := interpolate(*b.value, baseEnv, newValues)
		newValues[b.key] = &result
	}
	return newValues
}

func interpolate(value string, baseEnv map[string]string, newValues map[string]*string) string {
	var b strings.Builder
	runes := []rune(value)
	i := 0
	for i < len(runes) {
		if runes[i] == '$' && i+1 < len(runes) && runes[i+1] == '{' {
			name, def, hasDef, end, ok := parseVariable(runes, i)
			if ok {
				b.WriteString(resolveVariable(name, def, hasDef, baseEnv, newValues))
				i = end
				continue
			}
		}
		b.WriteRune(runes[i])
		i++
	}
	return b.String()
}

func parseVariable(s []rune, i int) (name string, def string, hasDef bool, end int, ok bool) {
	j := i + 2
	start := j
	for j < len(s) && s[j] != '}' && s[j] != ':' {
		j++
	}
	if j >= len(s) {
		return "", "", false, 0, false
	}
	name = string(s[start:j])
	if s[j] == '}' {
		return name, "", false, j + 1, true
	}
	if j+1 < len(s) && s[j+1] == '-' {
		k := j + 2
		defStart := k
		for k < len(s) && s[k] != '}' {
			k++
		}
		if k >= len(s) {
			return "", "", false, 0, false
		}
		return name, string(s[defStart:k]), true, k + 1, true
	}
	return "", "", false, 0, false
}

func resolveVariable(name, def string, hasDef bool, baseEnv map[string]string, newValues map[string]*string) string {
	if v, ok := newValues[name]; ok {
		if v == nil {
			return ""
		}
		return *v
	}
	if v, ok := baseEnv[name]; ok {
		return v
	}
	if hasDef {
		return def
	}
	return ""
}

type parseError struct{}

func (parseError) Error() string { return "parse error" }

var errParse = parseError{}
