package markdown

import (
	"html"
	"strings"
	"unicode"
	"unicode/utf8"
)

// inl is an element of the doubly linked list of inline nodes built while
// parsing; emphasis processing splices runs of it into Emph/Strong nodes.
type inl struct {
	node       *Node
	prev, next *inl
}

// delim is a run of * or _ that may open or close emphasis.
type delim struct {
	el          *inl
	ch          byte
	n, orig     int
	open, close bool
}

type inlineParser struct {
	s          string
	pos        int
	head, tail *inl
	delims     []*delim
	text       strings.Builder
}

func parseInlines(s string) []*Node {
	p := &inlineParser{s: s}
	p.parse()
	p.processEmphasis()
	var out []*Node
	for e := p.head; e != nil; e = e.next {
		if e.node.Kind == Text && e.node.Literal == "" {
			continue
		}
		out = append(out, e.node)
	}
	return out
}

func (p *inlineParser) push(n *Node) *inl {
	e := &inl{node: n, prev: p.tail}
	if p.tail == nil {
		p.head = e
	} else {
		p.tail.next = e
	}
	p.tail = e
	return e
}

func (p *inlineParser) flush() {
	if p.text.Len() > 0 {
		p.push(&Node{Kind: Text, Literal: p.text.String()})
		p.text.Reset()
	}
}

func (p *inlineParser) unlink(e *inl) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		p.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		p.tail = e.prev
	}
}

func (p *inlineParser) parse() {
	s := p.s
	for p.pos < len(s) {
		c := s[p.pos]
		switch c {
		case '\\':
			if p.pos+1 < len(s) && isASCIIPunct(s[p.pos+1]) {
				p.text.WriteByte(s[p.pos+1])
				p.pos += 2
				continue
			}
			if p.pos+1 < len(s) && s[p.pos+1] == '\n' {
				p.flush()
				p.push(&Node{Kind: Break})
				p.pos += 2
				p.skipSpaces()
				continue
			}
		case '`':
			p.codeSpan()
			continue
		case '!':
			if p.pos+1 < len(s) && s[p.pos+1] == '[' && p.link(true) {
				continue
			}
		case '[':
			if p.link(false) {
				continue
			}
		case '<':
			if p.autolink() {
				continue
			}
		case '*', '_':
			p.delimRun()
			continue
		case '&':
			if p.entity() {
				continue
			}
		case '\n':
			t := p.text.String()
			trimmed := strings.TrimRight(t, " ")
			p.text.Reset()
			p.text.WriteString(trimmed)
			p.flush()
			if len(t)-len(trimmed) >= 2 {
				p.push(&Node{Kind: Break})
			} else {
				p.push(&Node{Kind: Text, Literal: "\n"})
			}
			p.pos++
			p.skipSpaces()
			continue
		}
		p.text.WriteByte(c)
		p.pos++
	}
	p.flush()
}

func (p *inlineParser) skipSpaces() {
	for p.pos < len(p.s) && p.s[p.pos] == ' ' {
		p.pos++
	}
}

// codeSpan parses a backtick run and its matching closing run.
func (p *inlineParser) codeSpan() {
	s, start := p.s, p.pos
	n := runLen(s, start, '`')
	if end, close := findCloseTicks(s, start+n, n); end >= 0 {
		content := strings.ReplaceAll(s[start+n:end], "\n", " ")
		if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' &&
			strings.Trim(content, " ") != "" {
			content = content[1 : len(content)-1]
		}
		p.flush()
		p.push(&Node{Kind: Code, Literal: content})
		p.pos = close
		return
	}
	p.text.WriteString(s[start : start+n])
	p.pos = start + n
}

func runLen(s string, i int, ch byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == ch {
		n++
	}
	return n
}

// findCloseTicks finds a run of exactly n backticks at or after i and
// returns its start and end, or -1.
func findCloseTicks(s string, i, n int) (start, end int) {
	for i < len(s) {
		if s[i] != '`' {
			i++
			continue
		}
		k := runLen(s, i, '`')
		if k == n {
			return i, i + k
		}
		i += k
	}
	return -1, -1
}

// link parses [text](dest "title") or ![alt](src "title") at p.pos.
func (p *inlineParser) link(image bool) bool {
	s := p.s
	open := p.pos
	if image {
		open++
	}
	end := matchBracket(s, open)
	if end < 0 || end+1 >= len(s) || s[end+1] != '(' {
		return false
	}
	dest, title, after, ok := parseDestination(s, end+2)
	if !ok {
		return false
	}
	n := &Node{Kind: Link, Dest: dest, Title: title, Children: parseInlines(s[open+1 : end])}
	if image {
		n.Kind = Image
	}
	p.flush()
	p.push(n)
	p.pos = after
	return true
}

// matchBracket returns the index of the ']' matching the '[' at i, or -1.
func matchBracket(s string, i int) int {
	depth := 0
	for i < len(s) {
		switch s[i] {
		case '\\':
			i += 2
			continue
		case '`':
			n := runLen(s, i, '`')
			if _, end := findCloseTicks(s, i+n, n); end >= 0 {
				i = end
			} else {
				i += n
			}
			continue
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

// parseDestination parses `dest "title")` starting just after '('.
func parseDestination(s string, i int) (dest, title string, after int, ok bool) {
	i = skipWS(s, i)
	if i < len(s) && s[i] == '<' {
		j := i + 1
		for j < len(s) && s[j] != '>' && s[j] != '\n' && s[j] != '<' {
			if s[j] == '\\' {
				j++
			}
			j++
		}
		if j >= len(s) || s[j] != '>' {
			return "", "", 0, false
		}
		dest, i = s[i+1:j], j+1
	} else {
		j, depth := i, 0
	loop:
		for j < len(s) {
			switch c := s[j]; {
			case c == '\\' && j+1 < len(s):
				j += 2
				continue
			case c == '(':
				depth++
			case c == ')':
				if depth == 0 {
					break loop
				}
				depth--
			case c <= ' ':
				break loop
			}
			j++
		}
		dest, i = s[i:j], j
	}
	k := skipWS(s, i)
	if k > i && k < len(s) && (s[k] == '"' || s[k] == '\'' || s[k] == '(') {
		closeCh := s[k]
		if closeCh == '(' {
			closeCh = ')'
		}
		j := k + 1
		for j < len(s) && s[j] != closeCh {
			if s[j] == '\\' {
				j++
			}
			j++
		}
		if j >= len(s) {
			return "", "", 0, false
		}
		title, k = s[k+1:j], skipWS(s, j+1)
	}
	if k >= len(s) || s[k] != ')' {
		return "", "", 0, false
	}
	return unescape(dest), unescape(title), k + 1, true
}

func skipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\n') {
		i++
	}
	return i
}

// autolink parses <scheme:...> and <user@host> at p.pos.
func (p *inlineParser) autolink() bool {
	s := p.s
	end := strings.IndexByte(s[p.pos:], '>')
	if end < 0 {
		return false
	}
	inner := s[p.pos+1 : p.pos+end]
	if inner == "" || strings.ContainsAny(inner, " <\n") {
		return false
	}
	dest := inner
	if scheme, _, ok := strings.Cut(inner, ":"); ok && isScheme(scheme) {
		// URI autolink
	} else if at := strings.IndexByte(inner, '@'); at > 0 && at < len(inner)-1 && !strings.ContainsAny(inner, "\\:") {
		dest = "mailto:" + inner
	} else {
		return false
	}
	p.flush()
	p.push(&Node{Kind: Link, Dest: dest, Children: []*Node{{Kind: Text, Literal: inner}}})
	p.pos += end + 1
	return true
}

func isScheme(s string) bool {
	if len(s) < 2 || len(s) > 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		alpha := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !alpha && (i == 0 || !(c >= '0' && c <= '9' || c == '+' || c == '.' || c == '-')) {
			return false
		}
	}
	return true
}

// entity decodes a named or numeric character reference at p.pos.
func (p *inlineParser) entity() bool {
	s := p.s
	end := strings.IndexByte(s[p.pos:], ';')
	if end < 2 || end > 33 {
		return false
	}
	ref := s[p.pos : p.pos+end+1]
	for _, c := range ref[1 : len(ref)-1] {
		if !(c == '#' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	dec := html.UnescapeString(ref)
	if dec == ref {
		return false
	}
	p.text.WriteString(dec)
	p.pos += end + 1
	return true
}

// unescape removes backslash escapes and decodes entities in link
// destinations, titles and code info strings.
func unescape(s string) string {
	if !strings.ContainsAny(s, "\\&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]) {
			i++
		}
		b.WriteByte(s[i])
	}
	return html.UnescapeString(b.String())
}

// delimRun pushes a run of * or _ as text and records it as a delimiter,
// using the CommonMark left/right-flanking rules.
func (p *inlineParser) delimRun() {
	s, start := p.s, p.pos
	ch := s[start]
	n := runLen(s, start, ch)
	p.pos += n

	before, after := ' ', ' '
	if start > 0 {
		before, _ = utf8.DecodeLastRuneInString(s[:start])
	}
	if p.pos < len(s) {
		after, _ = utf8.DecodeRuneInString(s[p.pos:])
	}
	left := !unicode.IsSpace(after) && (!isPunct(after) || unicode.IsSpace(before) || isPunct(before))
	right := !unicode.IsSpace(before) && (!isPunct(before) || unicode.IsSpace(after) || isPunct(after))
	open, close := left, right
	if ch == '_' {
		open = left && (!right || isPunct(before))
		close = right && (!left || isPunct(after))
	}

	p.flush()
	el := p.push(&Node{Kind: Text, Literal: s[start:p.pos]})
	if open || close {
		p.delims = append(p.delims, &delim{el: el, ch: ch, n: n, orig: n, open: open, close: close})
	}
}

// processEmphasis matches openers and closers and wraps the nodes between
// them in Emph or Strong nodes (CommonMark "process emphasis").
func (p *inlineParser) processEmphasis() {
	ds := p.delims
	for ci := 0; ci < len(ds); ci++ {
		closer := ds[ci]
		if !closer.close {
			continue
		}
		oi := ci - 1
		for ; oi >= 0; oi-- {
			o := ds[oi]
			if o.ch != closer.ch || !o.open {
				continue
			}
			if (o.close || closer.open) && (o.orig+closer.orig)%3 == 0 &&
				!(o.orig%3 == 0 && closer.orig%3 == 0) {
				continue
			}
			break
		}
		if oi < 0 {
			continue
		}
		opener := ds[oi]
		use, kind := 1, Emph
		if opener.n >= 2 && closer.n >= 2 {
			use, kind = 2, Strong
		}
		wrap := &Node{Kind: kind}
		for e := opener.el.next; e != closer.el; e = e.next {
			if e.node.Kind != Text || e.node.Literal != "" {
				wrap.Children = append(wrap.Children, e.node)
			}
		}
		el := &inl{node: wrap, prev: opener.el, next: closer.el}
		opener.el.next, closer.el.prev = el, el
		opener.n -= use
		closer.n -= use
		opener.el.node.Literal = opener.el.node.Literal[:opener.n]
		closer.el.node.Literal = closer.el.node.Literal[:closer.n]

		// Delimiters between opener and closer can no longer match.
		ds = append(ds[:oi+1], ds[ci:]...)
		ci = oi + 1
		if opener.n == 0 {
			p.unlink(opener.el)
			ds = append(ds[:oi], ds[oi+1:]...)
			ci = oi
		}
		if closer.n == 0 {
			p.unlink(closer.el)
			ds = append(ds[:ci], ds[ci+1:]...)
		}
		ci-- // re-examine this position: the same closer or the next one
	}
}

func isASCIIPunct(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' || c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

func isPunct(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
