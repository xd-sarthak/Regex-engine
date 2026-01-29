package lexer

import "fmt"

type Lexer struct {
	pattern string
	pos     int
	length  int
}

func New(pattern string) *Lexer {
	return &Lexer{
		pattern: pattern,
		pos:     0,
		length:  len(pattern),
	}
}

func (l *Lexer) currentChar() byte {
	if l.pos >= l.length {
		return 0
	}

	return l.pattern[l.pos]
}

func (l *Lexer) advance() byte {
	ch := l.currentChar()
	l.pos++
	return ch
}

func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token

	for l.pos < l.length {
		start := l.pos
		ch := l.currentChar()

		switch ch {
		case '\\':
			tok, err := l.handleEscape()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)

		case '*':
			tokens = append(tokens, Token{TOKEN_STAR, "*", start})
			l.advance()

		case '+':
			tokens = append(tokens, Token{TOKEN_PLUS, "+", start})
			l.advance()

		case '?':
			tokens = append(tokens, Token{TOKEN_QUESTION, "?", start})
			l.advance()

		case '{':
			tokens = append(tokens, Token{TOKEN_LBRACE, "{", start})
			l.advance()

		case '}':
			tokens = append(tokens, Token{TOKEN_RBRACE, "}", start})
			l.advance()

		case ',':
			tokens = append(tokens, Token{TOKEN_COMMA, ",", start})
			l.advance()

		case '|':
			tokens = append(tokens, Token{TOKEN_PIPE, "|", start})
			l.advance()

		case '(':
			tok, err := l.handleGroupStart()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)

		case ')':
			tokens = append(tokens, Token{TOKEN_RPAREN, ")", start})
			l.advance()

		case '[':
			tokens = append(tokens, Token{TOKEN_LBRACKET, "[", start})
			l.advance()

		case ']':
			tokens = append(tokens, Token{TOKEN_RBRACKET, "]", start})
			l.advance()

		case '^':
			tokens = append(tokens, Token{TOKEN_CARET, "^", start})
			l.advance()

		case '$':
			tokens = append(tokens, Token{TOKEN_DOLLAR, "$", start})
			l.advance()

		case '.':
			tokens = append(tokens, Token{TOKEN_DOT, ".", start})
			l.advance()

		case '-':
			tokens = append(tokens, Token{TOKEN_DASH, "-", start})
			l.advance()

		default:
			tokens = append(tokens, Token{TOKEN_CHAR, string(ch), start})
			l.advance()
		}
	}

	tokens = append(tokens, Token{TOKEN_EOF, "", l.pos})
	return tokens, nil
}


// handles the escape character \
func (l *Lexer) handleEscape() (Token, error) {
	start := l.pos
	l.advance() // consume '\'

	if l.pos >= l.length {
		return Token{}, fmt.Errorf("pattern ends with backslash at %d", start)
	}

	ch := l.currentChar()

	switch ch {
	case 'd':
		l.advance()
		return Token{TOKEN_DIGIT, `\d`, start}, nil
	case 'D':
		l.advance()
		return Token{TOKEN_NON_DIGIT, `\D`, start}, nil
	case 'w':
		l.advance()
		return Token{TOKEN_WORD, `\w`, start}, nil
	case 'W':
		l.advance()
		return Token{TOKEN_NON_WORD, `\W`, start}, nil
	case 's':
		l.advance()
		return Token{TOKEN_WHITESPACE, `\s`, start}, nil
	case 'S':
		l.advance()
		return Token{TOKEN_NON_WHITESPACE, `\S`, start}, nil
	case 'b':
		l.advance()
		return Token{TOKEN_WORD_BOUNDARY, `\b`, start}, nil
	case 'B':
		l.advance()
		return Token{TOKEN_NON_WORD_BOUNDARY, `\B`, start}, nil
	case 'n':
		l.advance()
		return Token{TOKEN_CHAR, "\n", start}, nil
	case 't':
		l.advance()
		return Token{TOKEN_CHAR, "\t", start}, nil
	case 'r':
		l.advance()
		return Token{TOKEN_CHAR, "\r", start}, nil
	default:
		if ch >= '0' && ch <= '9' {
			num := ""
			for l.pos < l.length && l.currentChar() >= '0' && l.currentChar() <= '9' {
				num += string(l.advance())
			}
			return Token{TOKEN_BACKREF, num, start}, nil
		}

		l.advance()
		return Token{TOKEN_CHAR, string(ch), start}, nil
	}
	
}

func (l *Lexer) handleGroupStart() (Token, error) {
	start := l.pos
	l.advance() // '('

	if l.pos < l.length && l.currentChar() == '?' {
		l.advance()

		if l.pos >= l.length {
			return Token{}, fmt.Errorf("invalid group at %d", start)
		}

		switch l.currentChar() {
		case ':':
			l.advance()
			return Token{TOKEN_NON_CAPTURING, "(?:", start}, nil
		case '=':
			l.advance()
			return Token{TOKEN_LOOKAHEAD_POS, "(?=", start}, nil
		case '!':
			l.advance()
			return Token{TOKEN_LOOKAHEAD_NEG, "(?!", start}, nil
		case '<':
			l.advance()
			if l.pos >= l.length {
				return Token{}, fmt.Errorf("invalid lookbehind at %d", start)
			}
			switch l.currentChar() {
			case '=':
				l.advance()
				return Token{TOKEN_LOOKBEHIND_POS, "(?<=", start}, nil
			case '!':
				l.advance()
				return Token{TOKEN_LOOKBEHIND_NEG, "(?<!", start}, nil
			}
		}

		return Token{}, fmt.Errorf("unknown group modifier at %d", start)
	}

	return Token{TOKEN_LPAREN, "(", start}, nil
}
