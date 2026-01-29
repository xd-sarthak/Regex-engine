package main

import (
	"fmt"
	"os"

	"regex/lexer"
	"regex/matcher"
	"regex/parser"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: regex <pattern> <text> [text ...]\n")
		os.Exit(1)
	}
	pattern := os.Args[1]
	texts := os.Args[2:]

	l := lexer.New(pattern)
	tokens, err := l.Tokenize()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lexer: %v\n", err)
		os.Exit(1)
	}

	p := parser.New(tokens)
	ast := p.Parse()
	m := matcher.New(ast, nil)

	for _, text := range texts {
		if match := m.Match(text, 0); match != nil {
			fmt.Printf("Match: %q -> %q\n", text, match.Text)
		} else if search := m.Search(text); search != nil {
			fmt.Printf("Search: %q -> %q [%d:%d]\n", text, search.Text, search.Start, search.End)
		} else {
			fmt.Printf("No match: %q\n", text)
		}
	}
}
