# Regex

A regex engine in Go: lexer, parser, and matcher with a small CLI to try patterns against text.

## Requirements

- Go 1.25+

## Build and run

```bash
go build -o regex ./cmd/regex
./regex "<pattern>" "<text>" [text ...]
```

Or run without building:

```bash
go run ./cmd/regex "<pattern>" "<text>" [text ...]
```

## CLI usage

```text
usage: regex <pattern> <text> [text ...]
```

- **pattern**: Regex pattern (see supported syntax).
- **text**: One or more strings to match/search. For each string the program tries a full match from the start; if that fails, it runs a search (first occurrence anywhere) and prints the result or "No match".

**Examples**

```bash
go run ./cmd/regex "a*b" "aaab" "b" "xaaab"
go run ./cmd/regex "a|bc" "a" "bc" "xbc"
go run ./cmd/regex "(ab)+" "ab" "abab"
go run ./cmd/regex "\\d+" "123" "x99"
```

## Architecture

```mermaid
flowchart LR
  subgraph pipeline [Pipeline]
    L[Lexer]
    P[Parser]
    M[Matcher]
  end
  Pattern[pattern string] --> L
  L --> Tokens[tokens]
  Tokens --> P
  P --> AST[AST]
  AST --> M
  Text[text string] --> M
  M --> Result[Match or nil]
```

1. **Lexer** (`lexer/`): Turns the pattern string into a token stream (chars, quantifiers, groups, escapes, etc.).
2. **Parser** (`parser/`): Builds an AST from tokens (alternation, concatenation, quantified atoms, groups).
3. **Matcher** (`matcher/`): Runs the AST against input text; supports full match from a position and search (first match in the string).

## Project layout

| Path | Role |
|------|------|
| `lexer/` | Tokenizes the pattern (CHAR, STAR, PLUS, PIPE, LPAREN, escapes, etc.). |
| `parser/` | Recursive descent parser: alternation, concat, quantified atom, groups. |
| `ast/` | AST node types (Char, Dot, Quantifier, Concat, Alternation, Group, Anchor, etc.). |
| `matcher/` | Match engine: `Match(text, start)` and `Search(text)`; captures, anchors, lookarounds. |
| `cmd/regex/` | CLI: compile pattern, then for each argument run Match then Search and print result. |

## Supported syntax (end-to-end)

These work through the full pipeline (lex → parse → match):

| Feature | Example |
|--------|---------|
| Literals | `abc` |
| Dot | `.` (any char except newline by default) |
| Quantifiers | `*` `+` `?` `{n}` `{n,}` `{n,m}` |
| Alternation | `a\|b` `foo\|bar` |
| Groups | `(ab)` capturing, `(?:ab)` non-capturing |
| Predefined classes | `\d` `\D` `\w` `\W` `\s` `\S` |
| Escapes | `\n` `\t` `\r` `\+` etc. |

**Match vs Search**

- `Match(text, start)`: match from index `start`; returns a single match or nil.
- `Search(text)`: find first occurrence anywhere; returns match or nil.

The CLI uses both: it reports a full match from the start when possible, otherwise the first search match.

## API (library use)

```go
import (
    "regex/lexer"
    "regex/matcher"
    "regex/parser"
)

l := lexer.New(`a*b`)
tokens, err := l.Tokenize()
if err != nil { ... }

p := parser.New(tokens)
root := p.Parse()

m := matcher.New(root, nil)
if match := m.Match("aaab", 0); match != nil {
    // match.Text, match.Start, match.End, match.Groups
}
if match := m.Search("xaaab"); match != nil {
    // first occurrence
}
```

Matcher flags (e.g. `ignorecase`, `multiline`, `dotall`) can be passed as `map[string]bool` to `matcher.New`.

## Tests

```bash
go test ./...
```

- `lexer/`: tokenization.
- `parser/`: AST shape for star, plus, groups, alternation.
- `matcher/`: literal, quantifiers, alternation, groups, anchors, search (backreference tests are currently removed).

## Limitations and notes

- **Anchors and character classes**: The lexer emits `^` `$` and `[ ]`; the matcher has anchor and character-class nodes. The parser does not yet accept these tokens in atoms, so patterns like `^abc$` or `[a-z]` will panic at parse time.
- **Backreferences**: Lexer and AST support `\1`, etc.; matcher has backref logic; backreference tests are disabled for now.
- **Lookarounds**: AST and matcher have lookahead/lookbehind nodes; the parser does not yet accept the corresponding group tokens in the main pipeline.
- Errors from the parser are currently panics; the CLI does not recover them (lexer errors are returned and printed).
