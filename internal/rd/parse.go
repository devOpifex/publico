// Package rd parses R documentation (.Rd) files and renders them as HTML.
//
// Rd is a LaTeX-like format with three lexical modes (see "Parsing Rd
// files" in R's documentation): LaTeX-like text, R-like code (\usage,
// \examples, \code) where quoted strings are opaque, and verbatim text
// (\preformatted, \url) where only escapes are processed.
package rd

import (
	"strings"
)

type mode int

const (
	latex mode = iota
	rlike
	verbatim
)

// node is a text run or a macro with an optional [option] and brace arguments.
type node struct {
	macro string // "" for text, "{}" for a bare brace group
	text  string
	opt   string
	args  [][]*node
}

// arity is the maximum number of brace arguments; default 1.
var arity = map[string]int{
	"R": 0, "dots": 0, "ldots": 0, "cr": 0, "tab": 0, "item": 2,
	"section": 2, "subsection": 2, "href": 2, "method": 2, "S3method": 2, "S4method": 2,
	"if": 2, "ifelse": 3, "enc": 2, "tabular": 2, "eqn": 2, "deqn": 2, "figure": 2,
	"newcommand": 2, "renewcommand": 2,
}

// Macros whose arguments may be separated by whitespace.
var spacedArgs = map[string]bool{"section": true, "subsection": true, "item": true}

// Macros that take a [option].
var hasOpt = map[string]bool{"link": true, "Sexpr": true}

// argMode returns the lexical mode of argument i of macro, given the
// mode of the surrounding text.
func argMode(macro string, i int, outer mode) mode {
	switch macro {
	case "usage", "examples", "code", "dontrun", "donttest", "dontshow", "testonly",
		"method", "S3method", "S4method":
		return rlike
	case "preformatted", "verb", "url", "alias", "keyword", "name", "eqn", "deqn",
		"Sexpr", "out", "newcommand", "renewcommand", "doi", "docType", "encoding", "email":
		return verbatim
	case "href", "figure":
		if i == 0 {
			return verbatim
		}
	}
	if outer == rlike && macro == "link" {
		return latex
	}
	return latex
}

type parser struct {
	s string
	i int
}

func parse(src string) []*node {
	p := &parser{s: strings.ReplaceAll(src, "\r\n", "\n")}
	return p.seq(latex, false)
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// seq parses until EOF or, if inGroup, the closing brace (consumed).
func (p *parser) seq(m mode, inGroup bool) []*node {
	var out []*node
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			out = append(out, &node{text: text.String()})
			text.Reset()
		}
	}
	s := p.s
	for p.i < len(s) {
		c := s[p.i]
		switch {
		case c == '%':
			for p.i < len(s) && s[p.i] != '\n' {
				p.i++
			}
			continue
		case c == '\\' && p.i+1 < len(s) && strings.IndexByte(`\{}%`, s[p.i+1]) >= 0:
			text.WriteByte(s[p.i+1])
			p.i += 2
			continue
		case c == '\\' && p.i+1 < len(s) && isLetter(s[p.i+1]) && m != verbatim:
			flush()
			out = append(out, p.macro(m))
			continue
		case c == '{':
			p.i++
			if m == latex {
				flush()
				out = append(out, &node{macro: "{}", args: [][]*node{p.seq(m, true)}})
			} else {
				text.WriteByte('{')
				flush()
				out = append(out, p.seq(m, true)...)
				text.WriteByte('}')
			}
			continue
		case c == '}':
			p.i++
			if inGroup {
				flush()
				return out
			}
			continue // unbalanced: drop
		case m == rlike && (c == '"' || c == '\'' || c == '`'):
			if end := p.stringEnd(c); end > 0 {
				text.WriteString(unescapeString(s[p.i:end]))
				p.i = end
				continue
			}
		case m == rlike && c == '#':
			// R comment to end of line: quotes are not strings and balanced
			// braces are literal; an unmatched } still closes the group.
			depth := 0
		comment:
			for p.i < len(s) && s[p.i] != '\n' && s[p.i] != '%' {
				switch c := s[p.i]; {
				case c == '\\' && p.i+1 < len(s) && strings.IndexByte(`\{}%`, s[p.i+1]) >= 0:
					text.WriteByte(s[p.i+1])
					p.i += 2
					continue
				case c == '\\' && p.i+1 < len(s) && isLetter(s[p.i+1]):
					break comment
				case c == '{':
					depth++
				case c == '}':
					if depth == 0 {
						break comment
					}
					depth--
				}
				text.WriteByte(s[p.i])
				p.i++
			}
			continue
		}
		text.WriteByte(c)
		p.i++
	}
	flush()
	return out
}

// stringEnd returns the index just past the R string starting at p.i,
// or -1 if it is not closed.
func (p *parser) stringEnd(q byte) int {
	s := p.s
	for j := p.i + 1; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case q:
			return j + 1
		}
	}
	return -1
}

// unescapeString processes Rd escapes inside an R string, keeping R's own
// escapes such as \n intact.
func unescapeString(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && strings.IndexByte(`%{}`, s[i+1]) >= 0 {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (p *parser) macro(outer mode) *node {
	s := p.s
	p.i++ // backslash
	start := p.i
	for p.i < len(s) && isLetter(s[p.i]) {
		p.i++
	}
	n := &node{macro: s[start:p.i]}
	if hasOpt[n.macro] && p.i < len(s) && s[p.i] == '[' {
		if end := strings.IndexByte(s[p.i:], ']'); end > 0 {
			n.opt = s[p.i+1 : p.i+end]
			p.i += end + 1
		}
	}
	max, ok := arity[n.macro]
	if !ok {
		max = 1
	}
	for len(n.args) < max {
		j := p.i
		if spacedArgs[n.macro] && len(n.args) > 0 {
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n') {
				j++
			}
		}
		if j >= len(s) || s[j] != '{' {
			break
		}
		p.i = j + 1
		n.args = append(n.args, p.seq(argMode(n.macro, len(n.args), outer), true))
	}
	return n
}

// plain returns the text of nodes with markup removed.
func plain(ns []*node) string {
	var b strings.Builder
	for _, n := range ns {
		switch n.macro {
		case "":
			b.WriteString(n.text)
		case "R":
			b.WriteString("R")
		case "dots", "ldots":
			b.WriteString("...")
		default:
			if len(n.args) > 0 {
				b.WriteString(plain(n.args[0]))
			}
		}
	}
	return b.String()
}
