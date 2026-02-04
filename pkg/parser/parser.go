package parser

import (
	"fmt"

	"github.com/wilberton/vort/pkg/ast"
	"github.com/wilberton/vort/pkg/lexer"
)

type Parser struct {
	l         *lexer.Lexer
	filename  string
	curToken  lexer.Token
	peekToken lexer.Token
	Errors    []string

	prefixParseFns map[lexer.TokenType]prefixParseFn
	infixParseFns  map[lexer.TokenType]infixParseFn
}

type prefixParseFn func() ast.Node
type infixParseFn func(ast.Node) ast.Node

func New(l *lexer.Lexer, filename string) *Parser {
	p := &Parser{
		l:              l,
		filename:       filename,
		prefixParseFns: make(map[lexer.TokenType]prefixParseFn),
		infixParseFns:  make(map[lexer.TokenType]infixParseFn),
	}
	
	p.registerPrefix(lexer.TokenIdentifier, p.parseIdentifier)
	p.registerPrefix(lexer.TokenNumber, p.parseNumberLiteral)
	p.registerPrefix(lexer.TokenString, p.parseStringLiteral)
	p.registerPrefix(lexer.TokenBoolean, p.parseBooleanLiteral)
	p.registerPrefix(lexer.TokenPunctuation, p.parsePunctuation)
	p.registerPrefix(lexer.TokenKeyword, p.parseKeywordLiteral)
	p.registerPrefix(lexer.TokenOperator, p.parsePrefixExpression)
	
	p.registerInfix(lexer.TokenOperator, p.parseInfixExpression)
	
	// Read two tokens, so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) registerPrefix(tokenType lexer.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType lexer.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
	if p.peekToken.Type == lexer.TokenIllegal {
		p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] %s", p.peekToken.Line, p.peekToken.Col, p.peekToken.Value))
	}
}

func (p *Parser) tokenBase() ast.BaseNode {
	return ast.BaseNode{File: p.filename, Line: p.curToken.Line, Col: p.curToken.Col}
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		BaseNode: p.tokenBase(),
		Body:     []ast.Node{},
	}

	for p.curToken.Type != lexer.TokenEOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Body = append(program.Body, stmt)
		}
		p.nextToken()
	}

	return program
}

func (p *Parser) parseStatement() ast.Node {
	switch p.curToken.Value {
	case "let", "const", "var":
		return p.parseVariableDeclaration()
	case "interface":
		return p.parseInterfaceDeclaration()
	case "function":
		return p.parseFunctionDeclaration()
	case "return":
		return p.parseReturnStatement()
	case "throw":
		return p.parseThrowStatement()
	case "if":
		return p.parseIfStatement()
	case "for":
		return p.parseForStatement()
	case "while":
		return p.parseWhileStatement()
	case "class":
		return p.parseClassDeclaration()
	case "switch":
		return p.parseSwitchStatement()
	case "break":
		return p.parseBreakStatement()
	case "{":
		return p.parseBlockStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseExpressionStatement() ast.Node {
	expr := p.parseExpression(LOWEST)
	if expr == nil {
		return nil
	}
	stmt := &ast.ExpressionStatement{
		BaseNode:   p.nodeBase(expr),
		Expression: expr,
	}
	if p.peekToken.Value == ";" {
		p.nextToken()
	}
	return stmt
}

func (p *Parser) parseVariableDeclaration() ast.Node {
	decl := &ast.VariableDeclaration{
		BaseNode: p.tokenBase(),
		Kind:     p.curToken.Value,
	}

	if !p.expectPeek(lexer.TokenIdentifier) {
		return nil
	}

	decl.Identifier = &ast.Identifier{
		BaseNode: p.tokenBase(),
		Name:     p.curToken.Value,
	}

	if p.peekToken.Value == ":" {
		p.nextToken() // move to :
		if p.peekToken.Type != lexer.TokenKeyword && p.peekToken.Type != lexer.TokenIdentifier {
			p.expectPeek(lexer.TokenKeyword) // trigger error reporting
			return nil
		}
		p.nextToken()
		typeName := p.curToken.Value
		isArray := false
		if p.peekToken.Value == "[" {
			p.nextToken()
			if p.expectPeekValue(lexer.TokenPunctuation, "]") {
				isArray = true
			}
		}
		decl.Type = &ast.TypeAnnotation{
			BaseNode: p.tokenBase(),
			TypeName: typeName,
			IsArray:  isArray,
		}
	}

	if p.peekToken.Value == "=" {
		p.nextToken() // move to =
		p.nextToken() // move to init expression
		decl.Init = p.parseExpression(LOWEST)
	}

	return decl
}

func (p *Parser) parseFunctionDeclaration() ast.Node {
	base := p.tokenBase()
	if !p.expectPeek(lexer.TokenIdentifier) {
		return nil
	}

	name := &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
	
	decl := &ast.FunctionDeclaration{
		BaseNode:   base,
		Name:       name,
		Parameters: []*ast.Parameter{},
	}

	p.parseFunctionBody(decl)
	return decl
}

func (p *Parser) parseFunctionExpression() ast.Node {
	base := p.tokenBase()
	
	// Optional name for recursion/debugging but usually anonymous in expressions
	var name *ast.Identifier
	if p.peekToken.Type == lexer.TokenIdentifier {
		p.nextToken()
		name = &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
	}

	decl := &ast.FunctionDeclaration{
		BaseNode:   base,
		Name:       name,
		Parameters: []*ast.Parameter{},
	}

	p.parseFunctionBody(decl)
	return decl
}

func (p *Parser) parseFunctionBody(decl *ast.FunctionDeclaration) {
	if !p.expectPeekValue(lexer.TokenPunctuation, "(") {
		return
	}

	for p.peekToken.Value != ")" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		param := p.parseParameter()
		if param != nil {
			decl.Parameters = append(decl.Parameters, param)
		}
		if p.peekToken.Value == "," {
			p.nextToken()
		} else if p.peekToken.Value != ")" {
			// Error: expected comma or closing paren
			p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] Expected ',' or ')', got %s", p.peekToken.Line, p.peekToken.Col, p.peekToken.Value))
			return
		}
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return
	}

	if p.peekToken.Value == ":" {
		p.nextToken()
		if p.peekToken.Type != lexer.TokenKeyword && p.peekToken.Type != lexer.TokenIdentifier {
			p.expectPeek(lexer.TokenKeyword) // trigger error
			return
		}
		p.nextToken()
		decl.ReturnType = &ast.TypeAnnotation{BaseNode: p.tokenBase(), TypeName: p.curToken.Value}
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, "{") {
		return
	}

	for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		stmt := p.parseStatement()
		if stmt != nil {
			decl.Body = append(decl.Body, stmt)
		}
	}

	p.expectPeekValue(lexer.TokenPunctuation, "}") // consume }
}

func (p *Parser) parseParameter() *ast.Parameter {
	if p.curToken.Type != lexer.TokenIdentifier {
		return nil
	}
	param := &ast.Parameter{
		BaseNode: p.tokenBase(),
		Name:     &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value},
	}
	if p.peekToken.Value == ":" {
		p.nextToken()
		if p.peekToken.Type != lexer.TokenKeyword && p.peekToken.Type != lexer.TokenIdentifier {
			p.expectPeek(lexer.TokenKeyword)
			return nil
		}
		p.nextToken()
		typeName := p.curToken.Value
		isArray := false
		if p.peekToken.Value == "[" {
			p.nextToken()
			if p.expectPeekValue(lexer.TokenPunctuation, "]") {
				isArray = true
			}
		}
		param.Type = &ast.TypeAnnotation{BaseNode: p.tokenBase(), TypeName: typeName, IsArray: isArray}
	}
	if p.peekToken.Value == "=" {
		p.nextToken()
		p.nextToken()
		param.DefaultValue = p.parseExpression(LOWEST)
	}
	return param
}

func (p *Parser) parseReturnStatement() ast.Node {
	stmt := &ast.ReturnStatement{BaseNode: p.tokenBase()}
	if p.peekToken.Value != ";" && p.peekToken.Type != lexer.TokenEOF && p.peekToken.Value != "}" {
		p.nextToken()
		stmt.Argument = p.parseExpression(LOWEST)
	}
	return stmt
}

func (p *Parser) parseInterfaceDeclaration() ast.Node {
	base := p.tokenBase()
	if !p.expectPeek(lexer.TokenIdentifier) {
		return nil
	}

	decl := &ast.InterfaceDeclaration{
		BaseNode: base,
		Name:     p.curToken.Value,
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, "{") {
		return nil
	}

	for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		prop := p.parsePropertySignature()
		if prop != nil {
			decl.Body = append(decl.Body, prop)
		}
	}

	p.expectPeekValue(lexer.TokenPunctuation, "}") // consume }

	return decl
}

func (p *Parser) parsePropertySignature() *ast.PropertySignature {
	if p.curToken.Type != lexer.TokenIdentifier {
		return nil
	}

	prop := &ast.PropertySignature{
		BaseNode: p.tokenBase(),
		Key:      &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value},
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, ":") {
		return nil
	}

	if !p.expectPeek(lexer.TokenKeyword) {
		return nil
	}

	typeName := p.curToken.Value
	isArray := false
	if p.peekToken.Value == "[" {
		p.nextToken()
		if p.expectPeekValue(lexer.TokenPunctuation, "]") {
			isArray = true
		}
	}
	prop.Type = &ast.TypeAnnotation{
		BaseNode: p.tokenBase(),
		TypeName: typeName,
		IsArray:  isArray,
	}

	return prop
}

func (p *Parser) parseExpression(precedence int) ast.Node {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		// handle specific keyword prefixes
		return nil
	}
	leftExp := prefix()

	for p.peekToken.Type != lexer.TokenEOF && precedence < p.peekPrecedence() {
		var infix infixParseFn
		
		// Prioritize specific operator/punctuation values
		if p.peekToken.Value == "(" {
			infix = p.parseCallExpression
		} else if p.peekToken.Value == "[" {
			infix = p.parseIndexExpression
		} else if p.peekToken.Value == "." {
			infix = p.parseMemberExpression
		} else if p.isAssignmentOperator(p.peekToken.Value) {
			infix = p.parseAssignmentExpression
		} else {
			infix = p.infixParseFns[p.peekToken.Type]
		}
		
		if infix == nil {
			return leftExp
		}
		
		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

// TODO: Need to register parse functions in New()
// Simplified approach: explicit switch in parseExpression (no map setup needed for this size)
// Let's retry parseExpression with explicit switch to avoid huge struct changes yet


func (p *Parser) parseArrayLiteral() ast.Node {
	base := p.tokenBase()
	elements := []ast.Node{}
	// Current token is [
	if p.peekToken.Value != "]" {
		p.nextToken() // move to first element
		elem := p.parseExpression(LOWEST)
		if elem != nil {
			elements = append(elements, elem)
		}
		for p.peekToken.Value == "," {
			p.nextToken()
			p.nextToken()
			elem = p.parseExpression(LOWEST)
			if elem != nil {
				elements = append(elements, elem)
			}
		}
	}
	p.expectPeekValue(lexer.TokenPunctuation, "]") // consume ]
	return &ast.ArrayExpression{BaseNode: base, Elements: elements}
}

func (p *Parser) parseObjectLiteral() ast.Node {
	// Current token is {
	obj := &ast.ObjectLiteral{BaseNode: p.tokenBase(), Properties: []*ast.ObjectProperty{}}

	if p.peekToken.Value == "}" {
		p.nextToken()
		return obj
	}

	for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken() // move to key
		prop := &ast.ObjectProperty{BaseNode: p.tokenBase()}
		
		// Key can be Identifier or Literal (string)
		if p.curToken.Type == lexer.TokenIdentifier {
			prop.Key = &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
		} else if p.curToken.Type == lexer.TokenString {
			prop.Key = &ast.Literal{BaseNode: p.tokenBase(), Value: p.curToken.Value, Raw: p.curToken.Value}
		} else {
			p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] Expected identifier or string as object key, got %s (value: %s)", p.curToken.Line, p.curToken.Col, p.curToken.Type, p.curToken.Value))
			// Skip to next property or end of object to avoid infinite loop
			for p.peekToken.Value != "," && p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
				p.nextToken()
			}
			if p.peekToken.Value == "," {
				p.nextToken()
			}
			continue
		}

		// Method shorthand: key() { ... }
		if p.peekToken.Value == "(" {
			// It's a method
			decl := &ast.FunctionDeclaration{
				BaseNode:   p.tokenBase(),
				Name:       prop.Key.(*ast.Identifier),
				Parameters: []*ast.Parameter{},
			}
			p.parseFunctionBody(decl)
			prop.Value = decl
		} else {
			if !p.expectPeekValue(lexer.TokenPunctuation, ":") {
				// Skip to next property
				for p.peekToken.Value != "," && p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
					p.nextToken()
				}
				if p.peekToken.Value == "," {
					p.nextToken()
				}
				continue
			}

			p.nextToken() // move to value
			prop.Value = p.parseExpression(LOWEST)
		}
		
		obj.Properties = append(obj.Properties, prop)

		if p.peekToken.Value == "," {
			p.nextToken()
		}
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, "}") {
		return nil
	}

	return obj
}

func (p *Parser) parseArrowFunction() ast.Node {
	base := p.tokenBase()
	// Current token is (
	params := []*ast.Parameter{}
	for p.peekToken.Value != ")" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		param := p.parseParameter()
		if param != nil {
			params = append(params, param)
		}
		if p.peekToken.Value == "," {
			p.nextToken()
		}
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	var retType *ast.TypeAnnotation
	if p.peekToken.Value == ":" {
		p.nextToken()
		if p.peekToken.Type != lexer.TokenKeyword && p.peekToken.Type != lexer.TokenIdentifier {
			p.expectPeek(lexer.TokenKeyword)
			return nil
		}
		p.nextToken()
		typeName := p.curToken.Value
		isArray := false
		if p.peekToken.Value == "[" {
			p.nextToken()
			if p.expectPeekValue(lexer.TokenPunctuation, "]") {
				isArray = true
			}
		}
		retType = &ast.TypeAnnotation{BaseNode: p.tokenBase(), TypeName: typeName, IsArray: isArray}
	}

	if !p.expectPeekValue(lexer.TokenOperator, "=>") {
		return nil
	}

	if p.peekToken.Value == "{" {
		p.nextToken()
		body := []ast.Node{}
		for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
			p.nextToken()
			stmt := p.parseStatement()
			if stmt != nil {
				body = append(body, stmt)
			}
		}
		p.expectPeekValue(lexer.TokenPunctuation, "}") // consume }
		return &ast.ArrowFunction{
			BaseNode:   base,
			Parameters: params,
			ReturnType: retType,
			Body:       body,
		}
	} else {
		p.nextToken()
		expr := p.parseExpression(LOWEST)
		// For consistency, we wrap expression in a ReturnStatement
		return &ast.ArrowFunction{
			BaseNode:   base,
			Parameters: params,
			ReturnType: retType,
			Body:       []ast.Node{&ast.ReturnStatement{BaseNode: base, Argument: expr}},
		}
	}
}

// Helper to create BaseNode from Node
func (p *Parser) nodeBase(n ast.Node) ast.BaseNode {
	l, c := n.GetPos()
	return ast.BaseNode{File: n.GetFile(), Line: l, Col: c}
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] Expected next token to be %s, got %s", p.peekToken.Line, p.peekToken.Col, t, p.peekToken.Type))
	return false
}

func (p *Parser) expectPeekValue(t lexer.TokenType, value string) bool {
	if p.peekToken.Type == t && p.peekToken.Value == value {
		p.nextToken()
		return true
	}
	
	got := p.peekToken.Value
	if p.peekToken.Type == lexer.TokenEOF {
		got = "EOF"
	}
	
	p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] Expected '%s', got '%s'", p.peekToken.Line, p.peekToken.Col, value, got))
	return false
}
