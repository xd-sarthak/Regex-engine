package parser

import (
	"fmt"
	"strconv"

	"regex/ast"
	"regex/lexer"
)

type Parser struct {
	tokens       []lexer.Token
	pos          int
	groupCounter int
}

func New(tokens []lexer.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

/*
 * Token helpers
 */

func (p *Parser) current() lexer.Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return p.tokens[len(p.tokens)-1]
}

func (p *Parser) peek(offset int) lexer.Token {
	i := p.pos + offset
	if i < len(p.tokens) {
		return p.tokens[i]
	}
	return p.tokens[len(p.tokens)-1]
}

func (p *Parser) advance() lexer.Token {
	tok := p.current()
	if tok.Type != lexer.TOKEN_EOF {
		p.pos++
	}
	return tok
}

func (p *Parser) expect(t lexer.TokenType) lexer.Token {
	tok := p.current()
	if tok.Type != t {
		panic(fmt.Sprintf(
			"expected %v, got %v at position %d",
			t, tok.Type, tok.Position,
		))
	}
	return p.advance()
}

/*
 * Entry point
 */

func (p *Parser) Parse() ast.Node {
	node := p.parseAlternation()

	if p.current().Type != lexer.TOKEN_EOF {
		tok := p.current()
		panic(fmt.Sprintf(
			"unexpected token %v at position %d",
			tok.Type, tok.Position,
		))
	}

	return node
}

/*
 * alternation → concat ('|' concat)*
 */

func (p *Parser) parseAlternation() ast.Node {
	nodes := []ast.Node{p.parseConcat()}

	for p.current().Type == lexer.TOKEN_PIPE {
		p.advance()
		nodes = append(nodes, p.parseConcat())
	}

	if len(nodes) == 1 {
		return nodes[0]
	}

	return &ast.AlternationNode{Alternatives: nodes}
}

/*
 * concat → quantified+
 */

func (p *Parser) parseConcat() ast.Node {
	var nodes []ast.Node

	for {
		tok := p.current()
		if tok.Type == lexer.TOKEN_PIPE ||
			tok.Type == lexer.TOKEN_RPAREN ||
			tok.Type == lexer.TOKEN_EOF {
			break
		}

		nodes = append(nodes, p.parseQuantified())
	}

	if len(nodes) == 0 {
		return &ast.ConcatNode{Children: nil}
	}
	if len(nodes) == 1 {
		return nodes[0]
	}

	return &ast.ConcatNode{Children: nodes}
}

/*
 * quantified → atom quantifier?
 */

func (p *Parser) parseQuantified() ast.Node {
	atom := p.parseAtom()
	tok := p.current()

	switch tok.Type {

	case lexer.TOKEN_STAR:
		p.advance()
		return &ast.QuantifierNode{
			Child:  atom,
			Min:    0,
			Max:    nil,
			Greedy: true,
		}

	case lexer.TOKEN_PLUS:
		p.advance()
		return &ast.QuantifierNode{
			Child:  atom,
			Min:    1,
			Max:    nil,
			Greedy: true,
		}

	case lexer.TOKEN_QUESTION:
		p.advance()
		max := 1
		return &ast.QuantifierNode{
			Child:  atom,
			Min:    0,
			Max:    &max,
			Greedy: true,
		}

	case lexer.TOKEN_LBRACE:
		return p.parseRangeQuantifier(atom)
	}

	return atom
}

/*
 * {n}, {n,}, {n,m}
 */

func (p *Parser) parseRangeQuantifier(atom ast.Node) ast.Node {
	p.expect(lexer.TOKEN_LBRACE)

	tok := p.current()
	if tok.Type != lexer.TOKEN_CHAR {
		panic("expected digit in quantifier")
	}

	min, err := strconv.Atoi(tok.Value)
	if err != nil {
		panic("invalid number in quantifier")
	}
	p.advance()

	var max *int = &min

	if p.current().Type == lexer.TOKEN_COMMA {
		p.advance()
		if p.current().Type == lexer.TOKEN_RBRACE {
			max = nil
		} else {
			v, err := strconv.Atoi(p.current().Value)
			if err != nil {
				panic("invalid number in quantifier")
			}
			max = &v
			p.advance()
		}
	}

	p.expect(lexer.TOKEN_RBRACE)

	return &ast.QuantifierNode{
		Child:  atom,
		Min:    min,
		Max:    max,
		Greedy: true,
	}
}

/*
 * atom
 */

func (p *Parser) parseAtom() ast.Node {
	tok := p.current()

	switch tok.Type {

	case lexer.TOKEN_CHAR:
		p.advance()
		return &ast.CharNode{Char: tok.Value[0]}

	case lexer.TOKEN_DOT:
		p.advance()
		return &ast.DotNode{}

	case lexer.TOKEN_DIGIT:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassDigit}

	case lexer.TOKEN_NON_DIGIT:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassNonDigit}

	case lexer.TOKEN_WORD:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassWord}

	case lexer.TOKEN_NON_WORD:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassNonWord}

	case lexer.TOKEN_WHITESPACE:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassWhitespace}

	case lexer.TOKEN_NON_WHITESPACE:
		p.advance()
		return &ast.PredefinedClassNode{Class: ast.ClassNonWhitespace}

	case lexer.TOKEN_LPAREN:
		return p.parseGroup()

	case lexer.TOKEN_NON_CAPTURING:
		return p.parseNonCapturingGroup()

	default:
		panic(fmt.Sprintf(
			"unexpected token %v at position %d",
			tok.Type, tok.Position,
		))
	}
}

/*
 * Groups
 */

func (p *Parser) parseGroup() ast.Node {
	p.expect(lexer.TOKEN_LPAREN)

	p.groupCounter++
	id := p.groupCounter

	child := p.parseAlternation()
	p.expect(lexer.TOKEN_RPAREN)

	return &ast.GroupNode{
		Child:       child,
		GroupNumber: id,
	}
}

func (p *Parser) parseNonCapturingGroup() ast.Node {
	p.advance()
	child := p.parseAlternation()
	p.expect(lexer.TOKEN_RPAREN)

	return &ast.NonCapturingGroupNode{Child: child}
}


/*


**Example**: `(a|b)+`
- See `(`, consume it
- groupCounter becomes 1
- **Recursively call** `parseAlternation()`:
  - Parses `a|b` → AlternationNode
- See `)`, consume it
- Return GroupNode wrapping AlternationNode
- Back in `parseQuantified()`, sees `+`, wraps in QuantifierNode

---

## Complete Flow Example: `a(b|c)*d`
```
Parse()
  └─ parseAlternation()
       └─ parseConcat()
            ├─ parseQuantified()
            │    └─ parseAtom() → CharNode('a')
            │
            ├─ parseQuantified()
            │    ├─ parseAtom()
            │    │    └─ parseGroup()
            │    │         ├─ expect '('
            │    │         ├─ parseAlternation()
            │    │         │    ├─ parseConcat()
            │    │         │    │    └─ parseQuantified()
            │    │         │    │         └─ parseAtom() → CharNode('b')
            │    │         │    └─ parseConcat()
            │    │         │         └─ parseQuantified()
            │    │         │              └─ parseAtom() → CharNode('c')
            │    │         └─ expect ')'
            │    │         → GroupNode wrapping AlternationNode
            │    └─ see '*', wrap in QuantifierNode
            │
            └─ parseQuantified()
                 └─ parseAtom() → CharNode('d')
```

**Resulting AST**:
```
ConcatNode
  ├─ CharNode('a')
  ├─ QuantifierNode(min=0, max=nil)
  │    └─ GroupNode(#1)
  │         └─ AlternationNode
  │              ├─ CharNode('b')
  │              └─ CharNode('c')
  └─ CharNode('d')
*/