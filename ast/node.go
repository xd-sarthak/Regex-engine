package ast

//abstract syntax tree
// Node is the base interface for all AST nodes.
// It is a marker interface implemented implicitly.
type Node interface {
	node()
}

/*
  Leaf nodes
 */

type CharNode struct {
	Char byte
}

func (*CharNode) node() {}

type DotNode struct{}

func (*DotNode) node() {}

/*
Predefined character classes: \d, \w, \s, etc.
 */

type PredefinedClassType int

const (
	ClassDigit PredefinedClassType = iota
	ClassNonDigit
	ClassWord
	ClassNonWord
	ClassWhitespace
	ClassNonWhitespace
)

type PredefinedClassNode struct {
	Class PredefinedClassType
}

func (*PredefinedClassNode) node() {}

/*
 Character class: [abc], [^abc]
 */

type CharClassNode struct {
	Chars   map[byte]struct{}
	Negated bool
}

func (*CharClassNode) node() {}

/*
 Quantifier: *, +, ?, {n}, {n,m}
 */

type QuantifierNode struct {
	Child  Node
	Min    int
	Max    *int // nil means unlimited
	Greedy bool
}

func (*QuantifierNode) node() {}

/*
 Structural nodes
 */

type ConcatNode struct {
	Children []Node
}

func (*ConcatNode) node() {}

type AlternationNode struct {
	Alternatives []Node
}

func (*AlternationNode) node() {}

/*
 Grouping
 */

type GroupNode struct {
	Child       Node
	GroupNumber int // 1-indexed
}

func (*GroupNode) node() {}

type NonCapturingGroupNode struct {
	Child Node
}

func (*NonCapturingGroupNode) node() {}

/*
 Backreference
 */

type BackreferenceNode struct {
	GroupNumber int
}

func (*BackreferenceNode) node() {}

/*
 Anchors: ^, $, \b, \B
 */

type AnchorType int

const (
	AnchorStart AnchorType = iota
	AnchorEnd
	AnchorWordBoundary
	AnchorNonWordBoundary
)

type AnchorNode struct {
	Type AnchorType
}

func (*AnchorNode) node() {}

/*
 Lookarounds
 */

type LookaheadNode struct {
	Child    Node
	Positive bool
}

func (*LookaheadNode) node() {}

type LookbehindNode struct {
	Child    Node
	Positive bool
}

func (*LookbehindNode) node() {}
