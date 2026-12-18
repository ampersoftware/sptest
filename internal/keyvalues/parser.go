package keyvalues

import (
	"fmt"
	"strings"
)

const utf8BOM = "\xef\xbb\xbf"

func newParser(text string) *parser {
	return &parser{text: strings.TrimPrefix(text, utf8BOM), line: 1}
}

// parser reads KeyValues text into a tree.
type parser struct {
	text string
	pos  int
	line int
}

// parse returns a section holding every top-level node of the text.
func (p *parser) parse() (*Node, error) {
	root := NewSection("")
	if err := p.parseChildren(root, false); err != nil {
		return nil, err
	}
	return root, nil
}

// parseChildren reads nodes into parent until the closing brace (or the end of
// the text, at the top level).
func (p *parser) parseChildren(parent *Node, nested bool) error {
	for {
		token, quoted, err := p.next()
		if err != nil {
			return err
		}
		switch {
		case token == "" && !quoted:
			if nested {
				return p.syntaxError("missing closing brace")
			}
			return nil
		case token == "}" && !quoted:
			if !nested {
				return p.syntaxError("unexpected closing brace")
			}
			return nil
		case token == "{" && !quoted:
			return p.syntaxError("section without a name")
		case !quoted && (token == "#include" || token == "#base"):
			if _, _, err = p.next(); err != nil {
				return err
			}
			continue
		}

		key := token
		value, valueQuoted, err := p.next()
		if err != nil {
			return err
		}
		if p.isConditional(value, valueQuoted) {
			if value, valueQuoted, err = p.next(); err != nil {
				return err
			}
		}
		switch {
		case value == "{" && !valueQuoted:
			section := parent.Add(NewSection(key))
			if err = p.parseChildren(section, true); err != nil {
				return err
			}
		case (value == "" || value == "}") && !valueQuoted:
			return p.syntaxError(fmt.Sprintf("key %q has no value", key))
		default:
			parent.Add(NewKey(key, value))
		}
		p.skipConditional()
	}
}

// isConditional reports whether a token is a platform conditional such as
// [$WIN32]. Conditionals are ignored: every branch is kept.
func (p *parser) isConditional(token string, quoted bool) bool {
	return !quoted && strings.HasPrefix(token, "[") && strings.HasSuffix(token, "]")
}

// skipConditional consumes a conditional that follows a value, if any.
func (p *parser) skipConditional() {
	saved, savedLine := p.pos, p.line
	token, quoted, err := p.next()
	if err != nil || !p.isConditional(token, quoted) {
		p.pos, p.line = saved, savedLine
	}
}

// next returns the next token. It returns "" with quoted=false at the end of
// the text.
func (p *parser) next() (string, bool, error) {
	p.skipSpaceAndComments()
	if p.pos >= len(p.text) {
		return "", false, nil
	}
	switch c := p.text[p.pos]; c {
	case '{', '}':
		p.pos++
		return string(c), false, nil
	case '"':
		return p.quoted()
	}
	start := p.pos
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '{' || c == '}' || c == '"' {
			break
		}
		if c == '/' && p.pos+1 < len(p.text) && p.text[p.pos+1] == '/' {
			break
		}
		p.pos++
	}
	return p.text[start:p.pos], false, nil
}

func (p *parser) quoted() (string, bool, error) {
	p.pos++ // opening quote
	var b strings.Builder
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		switch {
		case c == '"':
			p.pos++
			return b.String(), true, nil
		case c == '\\' && p.pos+1 < len(p.text):
			p.pos++
			switch escaped := p.text[p.pos]; escaped {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '\\', '"':
				b.WriteByte(escaped)
			default:
				b.WriteByte('\\')
				b.WriteByte(escaped)
			}
		default:
			if c == '\n' {
				p.line++
			}
			b.WriteByte(c)
		}
		p.pos++
	}
	return "", true, p.syntaxError("unterminated string")
}

func (p *parser) skipSpaceAndComments() {
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		switch {
		case c == '\n':
			p.line++
			p.pos++
		case c == ' ' || c == '\t' || c == '\r':
			p.pos++
		case c == '/' && p.pos+1 < len(p.text) && p.text[p.pos+1] == '/':
			for p.pos < len(p.text) && p.text[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *parser) syntaxError(message string) error {
	return fmt.Errorf("%w: line %d: %s", ErrSyntax, p.line, message)
}
