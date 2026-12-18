package markdown

import (
	"strconv"
	"strings"
)

// normalize splits src into lines with Unix line endings and leading tabs
// expanded to 4-column tab stops, so indentation can be counted in spaces.
func normalize(src []byte) []string {
	s := strings.TrimPrefix(string(src), "\ufeff")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = expandLeadingTabs(l)
	}
	return lines
}

// expandLeadingTabs expands tabs in the line's prefix of indentation and
// container markers ("\t-\tfoo"), leaving tabs in content untouched.
func expandLeadingTabs(l string) string {
	end := 0
	for end < len(l) && strings.IndexByte(" \t>-*+.)0123456789", l[end]) >= 0 {
		end++
	}
	if !strings.Contains(l[:end], "\t") {
		return l
	}
	var b strings.Builder
	col, i := 0, 0
	for ; i < end; i++ {
		if l[i] == '\t' {
			n := 4 - col%4
			b.WriteString(strings.Repeat(" ", n))
			col += n
		} else {
			b.WriteByte(l[i])
			col++
		}
	}
	b.WriteString(l[i:])
	return b.String()
}

func indent(l string) int {
	n := 0
	for n < len(l) && l[n] == ' ' {
		n++
	}
	return n
}

func isBlank(l string) bool { return strings.TrimSpace(l) == "" }

// parseBlocks parses lines (with container markers already stripped)
// into block nodes. Containers recurse on their de-indented content.
func parseBlocks(lines []string) []*Node {
	var out []*Node
	for i := 0; i < len(lines); {
		line := lines[i]
		if isBlank(line) {
			i++
			continue
		}
		ind := indent(line)
		if ind >= 4 {
			n, next := indentedCode(lines, i)
			out, i = append(out, n), next
			continue
		}
		rest := line[ind:]
		if ch, n, info, ok := fenceOpen(rest); ok {
			node, next := fencedCode(lines, i, ind, ch, n, info)
			out, i = append(out, node), next
			continue
		}
		if lvl, text, ok := atxHeading(rest); ok {
			out, i = append(out, &Node{Kind: Heading, Level: lvl, raw: text}), i+1
			continue
		}
		if isHR(rest) {
			out, i = append(out, &Node{Kind: HR}), i+1
			continue
		}
		if rest[0] == '>' {
			n, next := blockquote(lines, i)
			out, i = append(out, n), next
			continue
		}
		if m, ok := listMarker(line); ok {
			n, next := list(lines, i, m)
			out, i = append(out, n), next
			continue
		}
		n, next := paragraph(lines, i)
		out, i = append(out, n), next
	}
	return out
}

// ---- leaf blocks ----

func fenceOpen(s string) (ch byte, n int, info string, ok bool) {
	if len(s) < 3 || (s[0] != '`' && s[0] != '~') {
		return
	}
	ch = s[0]
	for n < len(s) && s[n] == ch {
		n++
	}
	if n < 3 {
		return
	}
	info = strings.TrimSpace(s[n:])
	if ch == '`' && strings.ContainsRune(info, '`') {
		return
	}
	return ch, n, info, true
}

func isFenceClose(l string, ch byte, n int) bool {
	ind := indent(l)
	if ind >= 4 {
		return false
	}
	s := strings.TrimRight(l[ind:], " ")
	return len(s) >= n && strings.Trim(s, string(ch)) == ""
}

func fencedCode(lines []string, i, ind int, ch byte, n int, info string) (*Node, int) {
	var body []string
	j := i + 1
	for ; j < len(lines); j++ {
		l := lines[j]
		if isFenceClose(l, ch, n) {
			j++
			break
		}
		strip := min(ind, indent(l))
		body = append(body, l[strip:])
	}
	lang, _, _ := strings.Cut(info, " ")
	lit := strings.Join(body, "\n")
	if len(body) > 0 {
		lit += "\n"
	}
	return &Node{Kind: CodeBlock, Info: unescape(lang), Literal: lit}, j
}

func indentedCode(lines []string, i int) (*Node, int) {
	var body []string
	j := i
	for ; j < len(lines); j++ {
		l := lines[j]
		if isBlank(l) {
			body = append(body, "")
			continue
		}
		if indent(l) < 4 {
			break
		}
		body = append(body, l[4:])
	}
	for len(body) > 0 && body[len(body)-1] == "" {
		body = body[:len(body)-1]
	}
	return &Node{Kind: CodeBlock, Literal: strings.Join(body, "\n") + "\n"}, j
}

func atxHeading(s string) (level int, text string, ok bool) {
	for level < len(s) && s[level] == '#' {
		level++
	}
	if level == 0 || level > 6 || (level < len(s) && s[level] != ' ') {
		return 0, "", false
	}
	text = strings.TrimSpace(s[level:])
	// Strip an optional closing sequence of #s preceded by a space.
	if t := strings.TrimRight(text, "#"); t == "" {
		text = ""
	} else if t != text && strings.HasSuffix(t, " ") {
		text = strings.TrimSpace(t)
	}
	return level, text, true
}

func isHR(s string) bool {
	s = strings.TrimRight(s, " ")
	if s == "" || (s[0] != '*' && s[0] != '-' && s[0] != '_') {
		return false
	}
	count := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case s[0]:
			count++
		case ' ':
		default:
			return false
		}
	}
	return count >= 3
}

// setextLevel reports 1 for "===" and 2 for "---" underlines, else 0.
func setextLevel(l string) int {
	if indent(l) >= 4 {
		return 0
	}
	s := strings.TrimSpace(l)
	switch {
	case s == "":
		return 0
	case strings.Trim(s, "=") == "":
		return 1
	case strings.Trim(s, "-") == "":
		return 2
	}
	return 0
}

// startsBlock reports whether l starts a block that ends a paragraph
// or prevents a lazy continuation line.
func startsBlock(l string, inParagraph bool) bool {
	ind := indent(l)
	if ind >= 4 {
		return false
	}
	s := l[ind:]
	if _, _, _, ok := fenceOpen(s); ok {
		return true
	}
	if _, _, ok := atxHeading(s); ok {
		return true
	}
	if isHR(s) || strings.HasPrefix(s, ">") {
		return true
	}
	if m, ok := listMarker(l); ok {
		// Only non-empty items, and ordered lists starting at 1, interrupt a paragraph.
		return !inParagraph || (!m.empty && (!m.ordered || m.start == 1))
	}
	return false
}

func paragraph(lines []string, i int) (*Node, int) {
	var raw []string
	j := i
	for ; j < len(lines); j++ {
		l := lines[j]
		if isBlank(l) {
			break
		}
		if j > i {
			if lvl := setextLevel(l); lvl > 0 {
				text := strings.TrimSpace(strings.Join(raw, "\n"))
				return &Node{Kind: Heading, Level: lvl, raw: text}, j + 1
			}
			if startsBlock(l, true) {
				break
			}
		}
		raw = append(raw, strings.TrimLeft(l, " "))
	}
	return &Node{Kind: Paragraph, raw: strings.TrimRight(strings.Join(raw, "\n"), " ")}, j
}

// ---- container blocks ----

// lazyTracker follows fenced code inside container content, so lines after
// an open paragraph can be accepted as lazy continuations.
type lazyTracker struct {
	fenceCh byte
	fenceN  int
	last    string
}

func (t *lazyTracker) add(l string) {
	t.last = l
	ind := indent(l)
	if ind >= 4 {
		return
	}
	if t.fenceN > 0 {
		if isFenceClose(l, t.fenceCh, t.fenceN) {
			t.fenceN = 0
		}
		return
	}
	if ch, n, _, ok := fenceOpen(l[ind:]); ok {
		t.fenceCh, t.fenceN = ch, n
	}
}

// lazy reports whether l can continue a paragraph inside the container.
func (t *lazyTracker) lazy(l string) bool {
	if t.fenceN > 0 || isBlank(t.last) || indent(t.last) >= 4 || startsBlock(t.last, false) && !isQuoteOrList(t.last) {
		return false
	}
	return !startsBlock(l, true)
}

func isQuoteOrList(l string) bool {
	if strings.HasPrefix(strings.TrimLeft(l, " "), ">") {
		return true
	}
	m, ok := listMarker(l)
	return ok && !m.empty
}

func blockquote(lines []string, i int) (*Node, int) {
	var inner []string
	var t lazyTracker
	j := i
	for ; j < len(lines); j++ {
		l := lines[j]
		ind := indent(l)
		if ind < 4 && strings.HasPrefix(l[ind:], ">") {
			s := l[ind+1:]
			s = strings.TrimPrefix(s, " ")
			inner = append(inner, s)
			t.add(s)
			continue
		}
		if isBlank(l) || !t.lazy(l) {
			break
		}
		s := strings.TrimLeft(l, " ")
		inner = append(inner, s)
		t.add(s)
	}
	return &Node{Kind: Quote, Children: parseBlocks(inner)}, j
}

type marker struct {
	ordered bool
	char    byte // bullet character, or '.' / ')' for ordered lists
	start   int
	width   int // column where item content starts
	empty   bool
}

func listMarker(line string) (marker, bool) {
	var m marker
	ind := indent(line)
	if ind >= 4 {
		return m, false
	}
	s := line[ind:]
	n := 0
	switch {
	case s == "":
		return m, false
	case s[0] == '-' || s[0] == '*' || s[0] == '+':
		m.char, n = s[0], 1
	default:
		for n < len(s) && n < 10 && s[n] >= '0' && s[n] <= '9' {
			n++
		}
		if n == 0 || n > 9 || n >= len(s) || (s[n] != '.' && s[n] != ')') {
			return m, false
		}
		m.ordered, m.char = true, s[n]
		m.start, _ = strconv.Atoi(s[:n])
		n++
	}
	after := s[n:]
	if isBlank(after) {
		m.empty, m.width = true, ind+n+1
		return m, true
	}
	if after[0] != ' ' {
		return m, false
	}
	sp := indent(after)
	if sp > 4 { // content is an indented code block
		sp = 1
	}
	m.width = ind + n + sp
	return m, true
}

func sameList(a, b marker) bool { return a.ordered == b.ordered && a.char == b.char }

func list(lines []string, i int, first marker) (*Node, int) {
	lst := &Node{Kind: List, Ordered: first.ordered, Start: first.start, Tight: true}
	j := i
	for j < len(lines) {
		m, ok := listMarker(lines[j])
		if !ok || !sameList(m, first) || isHR(strings.TrimLeft(lines[j], " ")) {
			break
		}
		var body []string
		if !m.empty {
			body = append(body, lines[j][m.width:])
		} else {
			body = append(body, "")
		}
		var t lazyTracker
		t.add(body[0])
		k := j + 1
		for ; k < len(lines); k++ {
			l := lines[k]
			if isBlank(l) {
				// An item may start with at most one blank line.
				if m.empty && len(body) == 1 {
					break
				}
				body = append(body, "")
				t.add("")
				continue
			}
			if indent(l) >= m.width {
				body = append(body, l[m.width:])
				t.add(l[m.width:])
				continue
			}
			if _, isItem := listMarker(l); isItem || !t.lazy(l) {
				break
			}
			body = append(body, strings.TrimLeft(l, " "))
			t.add(strings.TrimLeft(l, " "))
		}
		trailing := 0
		for len(body) > 0 && isBlank(body[len(body)-1]) {
			body, trailing = body[:len(body)-1], trailing+1
		}
		item := &Node{Kind: ListItem, Children: parseBlocks(body)}
		lst.Children = append(lst.Children, item)
		if len(item.Children) > 1 && hasBlankBetweenBlocks(body) {
			lst.Tight = false
		}
		j = k
		if trailing > 0 && j < len(lines) {
			if next, ok := listMarker(lines[j]); ok && sameList(next, first) {
				lst.Tight = false
			}
		}
	}
	return lst, j
}

// hasBlankBetweenBlocks reports a blank line outside fenced code.
func hasBlankBetweenBlocks(body []string) bool {
	var t lazyTracker
	for _, l := range body {
		if isBlank(l) && t.fenceN == 0 {
			return true
		}
		t.add(l)
	}
	return false
}
