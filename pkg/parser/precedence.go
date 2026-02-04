package parser

import (
	"github.com/wilberton/vort/pkg/lexer"
)

const (
	_ int = iota
	LOWEST
	ASSIGN      // =
	LOGICAL_OR  // ||
	LOGICAL_AND // &&
	BITWISE_OR  // |
	BITWISE_XOR // ^
	BITWISE_AND // &
	EQUALS      // ==
	LESSGREATER // > or <
	SHIFT       // <<, >>, >>>
	SUM         // +
	PRODUCT     // *
	PREFIX      // -X or !X
	POSTFIX     // X++, X--
	CALL        // myFunction(X)
	INDEX       // array[index]
	MEMBER      // obj.prop
)

var precedences = map[lexer.TokenType]int{
	lexer.TokenOperator: SUM, // Default, refined in lookup
    lexer.TokenPunctuation: LOWEST,
}

// Finer grained precedence lookup function needed
func (p *Parser) peekPrecedence() int {
    if p.peekToken.Type == lexer.TokenOperator {
        switch p.peekToken.Value {
        case "==", "!=", "===", "!==":
            return EQUALS
        case "||":
            return LOGICAL_OR
        case "&&":
            return LOGICAL_AND
		case "|":
			return BITWISE_OR
		case "^":
			return BITWISE_XOR
		case "&":
			return BITWISE_AND
        case "<", ">", "<=", ">=":
            return LESSGREATER
		case "<<", ">>", ">>>":
			return SHIFT
        case "+", "-":
            return SUM
        case "*", "/", "%":
            return PRODUCT
		case "++", "--":
			return POSTFIX
        }
    }
    if p.peekToken.Value == "(" {
        return CALL
    }
    if p.peekToken.Value == "[" {
        return INDEX
    }
    if p.peekToken.Value == "." {
        return MEMBER
    }
    if p.peekToken.Value == "." {
        return MEMBER
    }
    if p.peekToken.Value == "=" || p.peekToken.Value == "+=" || p.peekToken.Value == "-=" || p.peekToken.Value == "*=" || p.peekToken.Value == "/=" || p.peekToken.Value == "%=" || p.peekToken.Value == "&=" || p.peekToken.Value == "|=" || p.peekToken.Value == "^=" {
        return ASSIGN
    }
    return LOWEST
}

func (p *Parser) curPrecedence() int {
     if p.curToken.Type == lexer.TokenOperator {
        switch p.curToken.Value {
        case "==", "!=", "===", "!==":
            return EQUALS
        case "||":
            return LOGICAL_OR
        case "&&":
            return LOGICAL_AND
		case "|":
			return BITWISE_OR
		case "^":
			return BITWISE_XOR
		case "&":
			return BITWISE_AND
        case "<", ">", "<=", ">=":
            return LESSGREATER
		case "<<", ">>", ">>>":
			return SHIFT
        case "+", "-":
            return SUM
        case "*", "/", "%":
            return PRODUCT
		case "++", "--":
			return POSTFIX
        }
    }
    if p.curToken.Value == "(" {
        return CALL
    }
    if p.curToken.Value == "[" {
        return INDEX
    }
    if p.curToken.Value == "." {
        return MEMBER
    }
    if p.curToken.Value == "=" || p.curToken.Value == "+=" || p.curToken.Value == "-=" || p.curToken.Value == "*=" || p.curToken.Value == "/=" || p.curToken.Value == "%=" || p.curToken.Value == "&=" || p.curToken.Value == "|=" || p.curToken.Value == "^=" {
        return ASSIGN
    }
    return LOWEST
}
