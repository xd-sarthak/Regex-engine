package parser

import (
	"testing"
	"regex/ast"
	"regex/lexer"
)

func parseRegex(t *testing.T, pattern string) ast.Node {
	l := lexer.New(pattern)
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}

	p := New(tokens)
	return p.Parse()
}

func TestParseStar(t *testing.T) {
	root := parseRegex(t, "a*b")

	concat, ok := root.(*ast.ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode, got %T", root)
	}

	if len(concat.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(concat.Children))
	}

	q, ok := concat.Children[0].(*ast.QuantifierNode)
	if !ok {
		t.Fatalf("expected QuantifierNode, got %T", concat.Children[0])
	}

	charA, ok := q.Child.(*ast.CharNode)
	if !ok || charA.Char != 'a' {
		t.Fatalf("expected CharNode('a')")
	}

	charB, ok := concat.Children[1].(*ast.CharNode)
	if !ok || charB.Char != 'b' {
		t.Fatalf("expected CharNode('b')")
	}
}


func TestParseGroupPlus(t *testing.T) {
	root := parseRegex(t, "(ab)+")

	q, ok := root.(*ast.QuantifierNode)
	if !ok {
		t.Fatalf("expected QuantifierNode, got %T", root)
	}

	group, ok := q.Child.(*ast.GroupNode)
	if !ok {
		t.Fatalf("expected GroupNode, got %T", q.Child)
	}

	concat, ok := group.Child.(*ast.ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode, got %T", group.Child)
	}

	if len(concat.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(concat.Children))
	}
}


func TestParseAlternation(t *testing.T) {
	root := parseRegex(t, "a|bc")

	alt, ok := root.(*ast.AlternationNode)
	if !ok {
		t.Fatalf("expected AlternationNode, got %T", root)
	}

	if len(alt.Alternatives) != 2 {
		t.Fatalf("expected 2 alternatives")
	}

	_, ok = alt.Alternatives[0].(*ast.CharNode)
	if !ok {
		t.Fatalf("expected CharNode as first alternative")
	}

	concat, ok := alt.Alternatives[1].(*ast.ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode as second alternative")
	}

	if len(concat.Children) != 2 {
		t.Fatalf("expected concat of length 2")
	}
}
