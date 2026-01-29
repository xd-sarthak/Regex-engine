package lexer

import "testing"

func collectTypes(tokens []Token) []TokenType {
	types := make([]TokenType, len(tokens))
	for i, tok := range tokens {
		types[i] = tok.Type
	}
	return types
}


func TestLexerSimpleStar(t *testing.T) {
	l := New("a*b")

	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := collectTypes(tokens)

	want := []TokenType{
		TOKEN_CHAR,
		TOKEN_STAR,
		TOKEN_CHAR,
		TOKEN_EOF,
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d tokens, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: expected %v, got %v", i, want[i], got[i])
		}
	}
}

func TestLexerNonCapturingGroupPlus(t *testing.T) {
	l := New("(?:ab)+")

	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := collectTypes(tokens)

	want := []TokenType{
		TOKEN_NON_CAPTURING,
		TOKEN_CHAR,
		TOKEN_CHAR,
		TOKEN_RPAREN,
		TOKEN_PLUS,
		TOKEN_EOF,
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d tokens, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: expected %v, got %v", i, want[i], got[i])
		}
	}
}

func TestLexerDigitRangePattern(t *testing.T) {
	l := New("\\d{3}-\\d{4}")

	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := collectTypes(tokens)

	want := []TokenType{
		TOKEN_DIGIT,
		TOKEN_LBRACE,
		TOKEN_CHAR,
		TOKEN_RBRACE,
		TOKEN_DASH,
		TOKEN_DIGIT,
		TOKEN_LBRACE,
		TOKEN_CHAR,
		TOKEN_RBRACE,
		TOKEN_EOF,
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d tokens, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: expected %v, got %v", i, want[i], got[i])
		}
	}
}
