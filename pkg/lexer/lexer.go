package lexer

import (
	"unicode"
)

type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdentifier
	TokenNumber
	TokenString
	TokenOperator
	TokenPunctuation
	TokenKeyword
	TokenBoolean
	TokenIllegal
)

func (t TokenType) String() string {
	switch t {
	case TokenEOF:
		return "EOF"
	case TokenIdentifier:
		return "Identifier"
	case TokenNumber:
		return "Number"
	case TokenString:
		return "String"
	case TokenOperator:
		return "Operator"
	case TokenPunctuation:
		return "Punctuation"
	case TokenKeyword:
		return "Keyword"
	case TokenBoolean:
		return "Boolean"
	case TokenIllegal:
		return "Illegal"
	default:
		return "Unknown"
	}
}

type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

type Lexer struct {
	input []rune
	pos   int
	line  int
	col   int
}

type LexerState struct {
	pos  int
	line int
	col  int
}

func New(input string) *Lexer {
	return &Lexer{
		input: []rune(input),
		line:  1,
		col:   1,
	}
}

func (l *Lexer) SaveState() LexerState {
	return LexerState{pos: l.pos, line: l.line, col: l.col}
}

func (l *Lexer) RestoreState(state LexerState) {
	l.pos = state.pos
	l.line = state.line
	l.col = state.col
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF, Line: l.line, Col: l.col}
	}

	char := l.input[l.pos]

	if unicode.IsLetter(char) || char == '_' {
		return l.readIdentifier()
	}

	if unicode.IsDigit(char) {
		return l.readNumber()
	}

	if char == '"' || char == '\'' {
		return l.readString(char)
	}

	// Helper to check for comments
	if char == '/' && l.pos + 1 < len(l.input) {
		peek := l.input[l.pos+1]
		if peek == '/' || peek == '*' {
			l.skipComment()
			return l.NextToken()
		}
	}

	// Basic operators and punctuation
	char = l.input[l.pos]
	l.pos++
	l.col++

	// Look ahead for 3-char operators
	if l.pos + 1 < len(l.input) {
		threeChar := string(char) + string(l.input[l.pos]) + string(l.input[l.pos+1])
		if threeChar == "===" || threeChar == "!==" || threeChar == ">>>" {
			l.pos += 2
			l.col += 2
			return Token{Type: TokenOperator, Value: threeChar, Line: l.line, Col: l.col - 3}
		}
	}

	// Look ahead for 2-char operators
	if l.pos < len(l.input) {
		nextChar := l.input[l.pos]
		combined := string(char) + string(nextChar)
		if combined == "==" || combined == "!=" || combined == ">=" || combined == "<=" || combined == "=>" || combined == "&&" || combined == "||" || combined == "<<" || combined == ">>" || combined == "++" || combined == "--" || combined == "+=" || combined == "-=" || combined == "*=" || combined == "/=" || combined == "%=" || combined == "&=" || combined == "|=" || combined == "^=" {
			l.pos++
			l.col++
			return Token{Type: TokenOperator, Value: combined, Line: l.line, Col: l.col - 2}
		}
	}

	// Check for single char operators
	if char == '+' || char == '-' || char == '/' || char == '*' || char == '<' || char == '>' || char == '=' || char == '!' || char == '%' || char == '&' || char == '|' || char == '^' {
		return Token{Type: TokenOperator, Value: string(char), Line: l.line, Col: l.col - 1}
	}

	return Token{Type: TokenPunctuation, Value: string(char), Line: l.line, Col: l.col - 1}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(l.input[l.pos]) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func (l *Lexer) readIdentifier() Token {
	start := l.pos
	startCol := l.col
	for l.pos < len(l.input) && (unicode.IsLetter(l.input[l.pos]) || unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '_') {
		l.pos++
		l.col++
	}
	val := string(l.input[start:l.pos])
	
	// Check if keyword (very basic for now)
	if val == "let" || val == "const" || val == "var" || val == "interface" || val == "string" || val == "number" || val == "function" || val == "return" || val == "throw" || val == "new" || val == "class" || val == "this" || val == "null" || val == "undefined" || val == "switch" || val == "case" || val == "default" || val == "break" {
		return Token{Type: TokenKeyword, Value: val, Line: l.line, Col: startCol}
	}
	if val == "true" || val == "false" {
		return Token{Type: TokenBoolean, Value: val, Line: l.line, Col: startCol}
	}
	
	return Token{Type: TokenIdentifier, Value: val, Line: l.line, Col: startCol}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	startCol := l.col
	for l.pos < len(l.input) && (unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '.') {
		l.pos++
		l.col++
	}
	return Token{Type: TokenNumber, Value: string(l.input[start:l.pos]), Line: l.line, Col: startCol}
}

func (l *Lexer) readString(quote rune) Token {
	start := l.pos
	startCol := l.col
	startLine := l.line
	l.pos++ // skip leading quote
	l.col++
	for l.pos < len(l.input) && l.input[l.pos] != quote {
		if l.input[l.pos] == '\n' {
			l.pos++
			l.line++
			l.col = 1
			continue
		}
		l.pos++
		l.col++
	}
	if l.pos < len(l.input) {
		l.pos++ // skip closing quote
		l.col++
	} else {
		errLine := l.line
		if l.col == 1 && l.line > startLine {
			errLine = l.line - 1
		}
		return Token{Type: TokenIllegal, Value: "Unterminated string literal", Line: errLine, Col: l.col}
	}
	val := string(l.input[start:l.pos])
	return Token{Type: TokenString, Value: val, Line: startLine, Col: startCol}
}
