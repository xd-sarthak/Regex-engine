package matcher

import (
	"strings"

	"regex/ast"
)

/*
 * Match result
 */

type Match struct {
	Start  int
	End    int
	Text   string
	Groups map[int]*string // group_number -> captured text
}

func (m *Match) Group(n int) *string {
	if n == 0 {
		return &m.Text
	}
	return m.Groups[n]
}

/*
 * Matcher
 */

type Matcher struct {
	ast ast.Node

	// flags
	ignoreCase bool
	multiline  bool
	dotall     bool

	// runtime state
	text     string
	length   int
	captures map[int]*string

	// predefined classes
	digitChars      map[byte]struct{}
	wordChars       map[byte]struct{}
	whitespaceChars map[byte]struct{}
}

func New(root ast.Node, flags map[string]bool) *Matcher {
	m := &Matcher{
		ast:        root,
		captures:   make(map[int]*string),
		ignoreCase: flags["ignorecase"],
		multiline:  flags["multiline"],
		dotall:     flags["dotall"],
	}

	m.initCharClasses()
	return m
}

func (m *Matcher) initCharClasses() {
	m.digitChars = make(map[byte]struct{})
	for c := byte('0'); c <= '9'; c++ {
		m.digitChars[c] = struct{}{}
	}

	m.wordChars = make(map[byte]struct{})
	for c := byte('a'); c <= 'z'; c++ {
		m.wordChars[c] = struct{}{}
	}
	for c := byte('A'); c <= 'Z'; c++ {
		m.wordChars[c] = struct{}{}
	}
	for c := byte('0'); c <= '9'; c++ {
		m.wordChars[c] = struct{}{}
	}
	m.wordChars['_'] = struct{}{}

	m.whitespaceChars = map[byte]struct{}{
		' ':  {},
		'\t': {},
		'\n': {},
		'\r': {},
		'\f': {},
		'\v': {},
	}
}

/*
 * Public API
 */

func (m *Matcher) Match(text string, start int) *Match {
	m.text = text
	m.length = len(text)
	m.captures = make(map[int]*string)

	end := m.matchNode(m.ast, start)
	if end == nil {
		return nil
	}

	return &Match{
		Start:  start,
		End:    *end,
		Text:   text[start:*end],
		Groups: m.cloneCaptures(),
	}
}

func (m *Matcher) Search(text string) *Match {
	m.text = text
	m.length = len(text)

	for i := 0; i <= len(text); i++ {
		m.captures = make(map[int]*string)
		end := m.matchNode(m.ast, i)
		if end != nil {
			return &Match{
				Start:  i,
				End:    *end,
				Text:   text[i:*end],
				Groups: m.cloneCaptures(),
			}
		}
	}
	return nil
}

/*
 * Core dispatcher
 */

func (m *Matcher) matchNode(node ast.Node, pos int) *int {
	switch n := node.(type) {

	case *ast.CharNode:
		return m.matchChar(n, pos)

	case *ast.DotNode:
		return m.matchDot(pos)

	case *ast.CharClassNode:
		return m.matchCharClass(n, pos)

	case *ast.PredefinedClassNode:
		return m.matchPredefinedClass(n, pos)

	case *ast.ConcatNode:
		return m.matchConcat(n, pos)

	case *ast.AlternationNode:
		return m.matchAlternation(n, pos)

	case *ast.GroupNode:
		return m.matchGroup(n, pos)

	case *ast.NonCapturingGroupNode:
		return m.matchNode(n.Child, pos)

	case *ast.BackreferenceNode:
		return m.matchBackref(n, pos)

	case *ast.AnchorNode:
		return m.matchAnchor(n, pos)

	case *ast.LookaheadNode:
		return m.matchLookahead(n, pos)

	case *ast.LookbehindNode:
		return m.matchLookbehind(n, pos)
	}

	return nil
}

/*
 * Leaf matchers
 */

func (m *Matcher) matchChar(n *ast.CharNode, pos int) *int {
	if pos >= m.length {
		return nil
	}

	tc := m.text[pos]
	pc := n.Char

	if m.ignoreCase {
		tc = byte(strings.ToLower(string(tc))[0])
		pc = byte(strings.ToLower(string(pc))[0])
	}

	if tc == pc {
		next := pos + 1
		return &next
	}
	return nil
}

func (m *Matcher) matchDot(pos int) *int {
	if pos >= m.length {
		return nil
	}
	if !m.dotall && m.text[pos] == '\n' {
		return nil
	}
	next := pos + 1
	return &next
}

/*
 * Character classes
 */

func (m *Matcher) matchCharClass(n *ast.CharClassNode, pos int) *int {
	if pos >= m.length {
		return nil
	}

	c := m.text[pos]
	_, ok := n.Chars[c]

	if ok != n.Negated {
		next := pos + 1
		return &next
	}
	return nil
}

func (m *Matcher) matchPredefinedClass(n *ast.PredefinedClassNode, pos int) *int {
	if pos >= m.length {
		return nil
	}

	c := m.text[pos]
	matched := false

	switch n.Class {
	case ast.ClassDigit:
		_, matched = m.digitChars[c]
	case ast.ClassNonDigit:
		_, matched = m.digitChars[c]
		matched = !matched
	case ast.ClassWord:
		_, matched = m.wordChars[c]
	case ast.ClassNonWord:
		_, matched = m.wordChars[c]
		matched = !matched
	case ast.ClassWhitespace:
		_, matched = m.whitespaceChars[c]
	case ast.ClassNonWhitespace:
		_, matched = m.whitespaceChars[c]
		matched = !matched
	}

	if matched {
		next := pos + 1
		return &next
	}
	return nil
}

/*
 * Structural matchers
 */

func (m *Matcher) matchConcat(n *ast.ConcatNode, pos int) *int {
	return m.matchConcatRecursive(n.Children, 0, pos)
}

func (m *Matcher) matchConcatRecursive(children []ast.Node, idx int, pos int) *int {
	if idx >= len(children) {
		return &pos
	}

	child := children[idx]

	if q, ok := child.(*ast.QuantifierNode); ok {
		return m.matchQuantifiedConcat(q, children, idx, pos)
	}

	next := m.matchNode(child, pos)
	if next == nil {
		return nil
	}
	return m.matchConcatRecursive(children, idx+1, *next)
}

func (m *Matcher) matchQuantifiedConcat(
	q *ast.QuantifierNode,
	children []ast.Node,
	idx int,
	pos int,
) *int {

	positions := []int{pos}
	current := pos
	count := 0

	for q.Max == nil || count < *q.Max {
		next := m.matchNode(q.Child, current)
		if next == nil || *next == current {
			break
		}
		current = *next
		count++
		positions = append(positions, current)
	}

	start := q.Min
	if start >= len(positions) {
		return nil
	}

	if q.Greedy {
		for i := len(positions) - 1; i >= start; i-- {
			if res := m.matchConcatRecursive(children, idx+1, positions[i]); res != nil {
				return res
			}
		}
	} else {
		for i := start; i < len(positions); i++ {
			if res := m.matchConcatRecursive(children, idx+1, positions[i]); res != nil {
				return res
			}
		}
	}
	return nil
}

func (m *Matcher) matchAlternation(n *ast.AlternationNode, pos int) *int {
	for _, alt := range n.Alternatives {
		if res := m.matchNode(alt, pos); res != nil {
			return res
		}
	}
	return nil
}

/*
 * Groups and backreferences
 */

func (m *Matcher) matchGroup(n *ast.GroupNode, pos int) *int {
	old := m.captures[n.GroupNumber]

	end := m.matchNode(n.Child, pos)
	if end != nil {
		text := m.text[pos:*end]
		m.captures[n.GroupNumber] = &text
		return end
	}

	if old != nil {
		m.captures[n.GroupNumber] = old
	} else {
		delete(m.captures, n.GroupNumber)
	}
	return nil
}

func (m *Matcher) matchBackref(n *ast.BackreferenceNode, pos int) *int {
	cap := m.captures[n.GroupNumber]
	if cap == nil {
		return nil
	}

	end := pos + len(*cap)
	if end > m.length {
		return nil
	}

	if m.text[pos:end] == *cap {
		return &end
	}
	return nil
}

/*
 * Anchors and lookarounds
 */

func (m *Matcher) matchAnchor(n *ast.AnchorNode, pos int) *int {
	switch n.Type {

	case ast.AnchorStart:
		if pos == 0 || (m.multiline && pos > 0 && m.text[pos-1] == '\n') {
			return &pos
		}

	case ast.AnchorEnd:
		if pos == m.length || (m.multiline && pos < m.length && m.text[pos] == '\n') {
			return &pos
		}

	case ast.AnchorWordBoundary:
		before := pos > 0 && m.isWord(m.text[pos-1])
		after := pos < m.length && m.isWord(m.text[pos])
		if before != after {
			return &pos
		}

	case ast.AnchorNonWordBoundary:
		before := pos > 0 && m.isWord(m.text[pos-1])
		after := pos < m.length && m.isWord(m.text[pos])
		if before == after {
			return &pos
		}
	}
	return nil
}

func (m *Matcher) matchLookahead(n *ast.LookaheadNode, pos int) *int {
	ok := m.matchNode(n.Child, pos) != nil
	if ok == n.Positive {
		return &pos
	}
	return nil
}

func (m *Matcher) matchLookbehind(n *ast.LookbehindNode, pos int) *int {
	for i := pos; i >= 0; i-- {
		if end := m.matchNode(n.Child, i); end != nil && *end == pos {
			if n.Positive {
				return &pos
			}
			return nil
		}
	}
	if !n.Positive {
		return &pos
	}
	return nil
}

/*
 * Helpers
 */

func (m *Matcher) isWord(c byte) bool {
	_, ok := m.wordChars[c]
	return ok
}

func (m *Matcher) cloneCaptures() map[int]*string {
	out := make(map[int]*string)
	for k, v := range m.captures {
		if v != nil {
			s := *v
			out[k] = &s
		}
	}
	return out
}
