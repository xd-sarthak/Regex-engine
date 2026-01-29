package lexer

type TokenType int

//all the types of tokens that are supported by the lexer
const (
	// Basic
	TOKEN_CHAR TokenType = iota //represents a single character like a, b, c, etc.
	TOKEN_STAR // * represents zero or more of the preceding token eg. a* matches a, aa, aaa, etc.
	TOKEN_PLUS // + represents one or more of the preceding token eg. a+ matches a, aa, aaa, etc. but not an empty string.
	TOKEN_QUESTION // ? Zero or one of the preceding token eg. colou?r matches color, colour 


	// Range quantifiers

	// {n} represents exactly n occurrences of the preceding token eg. a{3} matches aaa
	// {n,} represents at least n occurrences of the preceding token eg. a{3,} matches aaa, aaaa, aaaaa, etc.
	// {n,m} represents at least n and at most m occurrences of the preceding token eg. a{3,5} matches aaa, aaaa, aaaaa.

	//eg -> a\d{1,3} matches a1, a12, a123 but not a1234 or ab12
	// a\d{1,} matches a1, a12, a123, a1234, a12345, etc. but not a
	// a\d{1} matches a1 but not a12 or a123
	TOKEN_LBRACE
	TOKEN_RBRACE
	TOKEN_COMMA

	// Alternation
	TOKEN_PIPE //basically works like or

	// Grouping
	// () represents a group of tokens eg. (a|b) matches a or b or (ha)+ matches ha, haha, hahaha, etc.
	TOKEN_LPAREN
	TOKEN_RPAREN

	// Character classes
	// [abc] matches a, b, c
	//eg -> gr[ae]y matches grey, gray
	TOKEN_LBRACKET
	TOKEN_RBRACKET

	//when used at the beginning of a character class, it negates the character class eg. [^abc] matches any character except a, b, c 
	TOKEN_CARET
	// - represents a range of characters eg. [a-z] matches all lowercase letters
	TOKEN_DASH

	// Special chars

	// . represents any character except a newline eg. a.b matches a1b, a2b, a3b, etc. but not a\nb
	TOKEN_DOT
	// $ represents the end of the string eg. a$ matches a but not ab
	TOKEN_DOLLAR
	// \ represents an escape character eg. \d matches a digit, \w matches a word, \s matches a whitespace character
	// it removes the special meaning of the character following it. eg to match + we use \+ otherwise it would be treated as a quantifier.
	TOKEN_BACKSLASH

	// Escape sequences

	// \d matches a digit eg. \d{3} matches 123, 456, 789	
	TOKEN_DIGIT
	// \D matches a non-digit eg. equivalent to [^0-9]
	TOKEN_NON_DIGIT
	// \w matches a word character eg. \w{3} matches abc, 123, _abc  equivalent to [a-zA-Z0-9_]
	TOKEN_WORD
	// \W matches a non-word character eg. \W{3} matches abc, 123, _abc
	TOKEN_NON_WORD
	// \s matches a whitespace character. equivalent to [ \t\n\r\f\v]
	TOKEN_WHITESPACE
	// \S matches a non-whitespace character eg. equivalent to [^ \t\n\r\f\v]
	TOKEN_NON_WHITESPACE
	// \b represents a word boundary eg. \bword\b matches word but not word1 or word2
	TOKEN_WORD_BOUNDARY
	// \B represents a non-word boundary eg. \Bword\B matches word but not word1 or word2
	TOKEN_NON_WORD_BOUNDARY
	// matches the exact text of the previous group eg. (\d{3})\1 matches 123123
	TOKEN_BACKREF // eg \1

	// Lookarounds / groups

	// (?= -> Password(?=.*[0-9]) checks if the password contains at least one digit. Example: "Password123" matches, "Password abc" does not but "Password abc 123" does. Asserts that the pattern inside (?=...) must follow the current position, but isn't part of the match.
	TOKEN_LOOKAHEAD_POS
	// (?! -> Password(?!.*[0-9]) checks if the password does not contain any digits. Example: "Password123" does not match, "Password abc" matches but "Password abc 123" does not. Asserts that the pattern inside (?!...) must not follow the current position, but isn't part of the match.
	TOKEN_LOOKAHEAD_NEG
	// (?<= -> (?<=9\d{2}) matches any number starting with 9 and followed by two digits. Example: "912" matches, "812" does not. Asserts that the pattern inside (?<=...) must precede the current position, but isn't part of the match.
	TOKEN_LOOKBEHIND_POS
	// (?<! -> (?<!9\d{2}) matches any number that does not start with 9 and followed by two digits. Example: "812" matches, "912" does not. Asserts that the pattern inside (?<!...) must not precede the current position, but isn't part of the match.
	TOKEN_LOOKBEHIND_NEG
	// (?: -> (?:abc) matches abc but does not capture it for backreferences. Example: "abc" matches, "abc123" matches but "abc123" does not.
	TOKEN_NON_CAPTURING

	TOKEN_EOF
)

type Token struct {
	Type     TokenType
	Value    string
	Position int
}