package parser

import (
	"fmt"

	"github.com/wilberton/vort/pkg/ast"
	"github.com/wilberton/vort/pkg/lexer"
)

func (p *Parser) parseIdentifier() ast.Node {
	return &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
}

func (p *Parser) parseNumberLiteral() ast.Node {
	return &ast.Literal{BaseNode: p.tokenBase(), Value: p.curToken.Value, Raw: p.curToken.Value}
}

func (p *Parser) parseStringLiteral() ast.Node {
	return &ast.Literal{BaseNode: p.tokenBase(), Value: p.curToken.Value, Raw: p.curToken.Value}
}

func (p *Parser) parseBooleanLiteral() ast.Node {
	return &ast.Literal{BaseNode: p.tokenBase(), Value: p.curToken.Value, Raw: p.curToken.Value}
}

func (p *Parser) parsePrefixExpression() ast.Node {
	expression := &ast.PrefixExpression{
		BaseNode: p.tokenBase(),
		Operator: p.curToken.Value,
	}

	p.nextToken()

	expression.Right = p.parseExpression(PREFIX)

	return expression
}

func (p *Parser) parseInfixExpression(left ast.Node) ast.Node {
	if p.curToken.Value == "++" || p.curToken.Value == "--" {
		return &ast.PostfixExpression{
			BaseNode: p.tokenBase(),
			Operator: p.curToken.Value,
			Left:     left,
		}
	}

	expression := &ast.BinaryExpression{
		BaseNode: p.tokenBase(),
		Operator: p.curToken.Value,
		Left:     left,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)

	return expression
}

func (p *Parser) parseCallExpression(function ast.Node) ast.Node {
	exp := &ast.CallExpression{BaseNode: p.tokenBase(), Callee: function}
	exp.Arguments = p.parseCallArguments()
	return exp
}

func (p *Parser) parseCallArguments() []ast.Node {
	args := []ast.Node{}

	if p.peekToken.Value == ")" {
		p.nextToken()
		return args
	}

	p.nextToken()
	args = append(args, p.parseExpression(LOWEST))

	for p.peekToken.Value == "," {
		p.nextToken()
		p.nextToken()
		args = append(args, p.parseExpression(LOWEST))
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	return args
}

func (p *Parser) parseIndexExpression(left ast.Node) ast.Node {
	exp := &ast.MemberExpression{BaseNode: p.tokenBase(), Object: left, Computed: true}

	p.nextToken()
	exp.Property = p.parseExpression(LOWEST)

	if !p.expectPeekValue(lexer.TokenPunctuation, "]") {
		return nil
	}

	return exp
}

func (p *Parser) parseMemberExpression(left ast.Node) ast.Node {
    // .
	p.nextToken() // move to identifier
    
	exp := &ast.MemberExpression{
        BaseNode: p.nodeBase(left), // Use left's pos? Or dot?
        Object: left, 
        Computed: false,
    }
    
    // We expect an identifier next
    if p.curToken.Type != lexer.TokenIdentifier {
         p.Errors = append(p.Errors, fmt.Sprintf("Expected identifier after dot, got %s", p.curToken.Value))
         return nil
    }
    exp.Property = &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
	return exp
}

func (p *Parser) parseKeywordLiteral() ast.Node {
	switch p.curToken.Value {
	case "null", "undefined", "this":
		return &ast.Literal{BaseNode: p.tokenBase(), Value: p.curToken.Value, Raw: p.curToken.Value}
	case "function", "async":
		return p.parseFunctionExpression()
	case "new":
		return p.parseNewExpression()
	default:
		return nil
	}
}

func (p *Parser) parseNewExpression() ast.Node {
	exp := &ast.NewExpression{BaseNode: p.tokenBase()}
	p.nextToken() // move to class name
	exp.Callee = p.parseExpression(CALL)
	return exp
}

func (p *Parser) parseIfStatement() ast.Node {
	stmt := &ast.IfStatement{BaseNode: p.tokenBase()}

	if !p.expectPeekValue(lexer.TokenPunctuation, "(") {
		return nil
	}
	p.nextToken()
	stmt.Test = p.parseExpression(LOWEST)

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	if p.peekToken.Value == "{" {
		p.nextToken()
		stmt.Consequent = p.parseBlockStatement()
	} else {
		p.nextToken()
		stmt.Consequent = p.parseStatement()
	}

	if p.peekToken.Value == "else" {
		p.nextToken()

		if p.peekToken.Value == "if" {
			p.nextToken()
			stmt.Alternate = p.parseIfStatement()
		} else if p.peekToken.Value == "{" {
			p.nextToken()
			stmt.Alternate = p.parseBlockStatement()
		} else {
			p.nextToken()
			stmt.Alternate = p.parseStatement()
		}
	}

	return stmt
}

func (p *Parser) parseWhileStatement() ast.Node {
	stmt := &ast.WhileStatement{BaseNode: p.tokenBase()}

	if !p.expectPeekValue(lexer.TokenPunctuation, "(") {
		return nil
	}
	p.nextToken()
	stmt.Test = p.parseExpression(LOWEST)

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	if p.peekToken.Value == "{" {
		p.nextToken()
		stmt.Body = p.parseBlockStatement()
	} else {
		p.nextToken()
		stmt.Body = p.parseStatement()
	}

	return stmt
}

func (p *Parser) parseForStatement() ast.Node {
	stmt := &ast.ForStatement{BaseNode: p.tokenBase()}

	if !p.expectPeekValue(lexer.TokenPunctuation, "(") {
		return nil
	}
	p.nextToken()

	// Init
	if p.curToken.Value != ";" {
		stmt.Init = p.parseStatement()
	}
	// Note: parseStatement might already consume the ; or not.
	// In our parser, parseVariableDeclaration does NOT consume the ;.
	if p.peekToken.Value == ";" {
		p.nextToken()
	}

	p.nextToken()
	if p.curToken.Value != ";" {
		stmt.Test = p.parseExpression(LOWEST)
		if p.peekToken.Value == ";" {
			p.nextToken()
		}
	}

	p.nextToken()
	if p.curToken.Value != ")" {
		stmt.Update = p.parseExpression(LOWEST)
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	if p.peekToken.Value == "{" {
		p.nextToken()
		stmt.Body = p.parseBlockStatement()
	} else {
		p.nextToken()
		stmt.Body = p.parseStatement()
	}

	return stmt
}

func (p *Parser) parseClassDeclaration() ast.Node {
	stmt := &ast.ClassDeclaration{BaseNode: p.tokenBase()}

	if !p.expectPeek(lexer.TokenIdentifier) {
		return nil
	}
	stmt.Name = &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}

	if !p.expectPeekValue(lexer.TokenPunctuation, "{") {
		return nil
	}

	for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		// Simple: look for identifier
		if p.curToken.Type == lexer.TokenIdentifier {
			// Could be property name or method name
			name := &ast.Identifier{BaseNode: p.tokenBase(), Name: p.curToken.Value}
			if p.peekToken.Value == "(" {
				// Method
				method := &ast.MethodDeclaration{BaseNode: p.tokenBase(), Name: name}
				p.nextToken() // move to (
				method.Parameters = []*ast.Parameter{}
				for p.peekToken.Value != ")" && p.peekToken.Type != lexer.TokenEOF {
					p.nextToken()
					param := p.parseParameter()
					if param != nil {
						method.Parameters = append(method.Parameters, param)
					}
					if p.peekToken.Value == "," {
						p.nextToken()
					}
				}
				p.expectPeekValue(lexer.TokenPunctuation, ")") // consume )
				if p.peekToken.Value == ":" {
					p.nextToken()
					p.nextToken()
					method.ReturnType = &ast.TypeAnnotation{BaseNode: p.tokenBase(), TypeName: p.curToken.Value}
				}
				p.expectPeekValue(lexer.TokenPunctuation, "{") // consume {
				method.Body = p.parseBlockStatement()
				stmt.Body = append(stmt.Body, method)
			} else {
				// Property
				prop := &ast.PropertySignature{BaseNode: p.tokenBase(), Key: name}
				if p.peekToken.Value == ":" {
					p.nextToken()
					p.nextToken()
					prop.Type = &ast.TypeAnnotation{BaseNode: p.tokenBase(), TypeName: p.curToken.Value}
				}
				if p.peekToken.Value == ";" {
					p.nextToken()
				}
				stmt.Body = append(stmt.Body, prop)
			}
		} else if p.curToken.Value == "constructor" {
			// Special method
			method := &ast.MethodDeclaration{
				BaseNode: p.tokenBase(), 
				Name: &ast.Identifier{BaseNode: p.tokenBase(), Name: "constructor"},
			}
			p.expectPeekValue(lexer.TokenPunctuation, "(") // consume (
			method.Parameters = []*ast.Parameter{}
			for p.peekToken.Value != ")" && p.peekToken.Type != lexer.TokenEOF {
				p.nextToken()
				param := p.parseParameter()
				if param != nil {
					method.Parameters = append(method.Parameters, param)
				}
				if p.peekToken.Value == "," {
					p.nextToken()
				}
			}
			p.expectPeekValue(lexer.TokenPunctuation, ")") // consume )
			p.expectPeekValue(lexer.TokenPunctuation, "{") // consume {
			method.Body = p.parseBlockStatement()
			stmt.Body = append(stmt.Body, method)
		}
	}
	p.expectPeekValue(lexer.TokenPunctuation, "}") // consume }
	return stmt
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{BaseNode: p.tokenBase(), Statements: []ast.Node{}}
	p.nextToken()

	for p.curToken.Value != "}" && p.curToken.Type != lexer.TokenEOF {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	return block
}

func (p *Parser) parseThrowStatement() ast.Node {
	stmt := &ast.ThrowStatement{
		BaseNode: p.tokenBase(),
	}
	p.nextToken() // move past 'throw'
	stmt.Argument = p.parseExpression(LOWEST)
	return stmt
}

func (p *Parser) parseAssignmentExpression(left ast.Node) ast.Node {
	assign := &ast.AssignmentExpression{
		BaseNode: p.tokenBase(),
		Left:     left,
		Operator: p.curToken.Value,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	assign.Right = p.parseExpression(precedence)

	return assign
}

func (p *Parser) parsePunctuation() ast.Node {
	switch p.curToken.Value {
	case "(":
		// Use lookahead to determine if this is an arrow function or grouped expression
		if p.isArrowFunction() {
			return p.parseArrowFunction()
		}
		return p.parseGroupedExpression()
	case "[":
		return p.parseArrayLiteral()
	case "{":
		if p.isObjectLiteral() {
			return p.parseObjectLiteral()
		}
		return nil
	default:
		return nil
	}
}

func (p *Parser) isObjectLiteral() bool {
	// If we're at a { and the next token is } it's an empty object literal.
	if p.peekToken.Value == "}" {
		return true
	}
	
	// Case: { key: ...
	lexerState := p.l.SaveState()
	savedCur := p.curToken
	savedPeek := p.peekToken
	
	// curToken is {
	// peekToken is the potential key
	
	p.nextToken() 
	// Now curToken is the potential key, peekToken is the potential colon
	
	isObj := false
	if (p.curToken.Type == lexer.TokenIdentifier || p.curToken.Type == lexer.TokenString) && p.peekToken.Value == ":" {
		isObj = true
	}
	
	p.l.RestoreState(lexerState)
	p.curToken = savedCur
	p.peekToken = savedPeek
	return isObj
}

// isArrowFunction uses lookahead to determine if the current ( starts an arrow function
func (p *Parser) isArrowFunction() bool {
	// Save lexer state
	lexerState := p.l.SaveState()
	savedCur := p.curToken
	savedPeek := p.peekToken

	// Skip past the opening (
	p.nextToken()

	// Track paren depth to find matching )
	parenDepth := 1
	foundArrow := false

	for parenDepth > 0 && p.curToken.Type != lexer.TokenEOF {
		if p.curToken.Value == "(" {
			parenDepth++
		} else if p.curToken.Value == ")" {
			parenDepth--
			if parenDepth == 0 {
				// Found matching ), now check what comes next
				// Could be: ) => or ): type =>
				if p.peekToken.Value == "=>" {
					foundArrow = true
				} else if p.peekToken.Value == ":" {
					// Might have return type annotation: ): type =>
					p.nextToken() // move to :
					p.nextToken() // move to type name
					// Skip the type (might have [] for arrays)
					for p.peekToken.Value == "[" || p.peekToken.Value == "]" {
						p.nextToken()
					}
					if p.peekToken.Value == "=>" {
						foundArrow = true
					}
				}
				break
			}
		}
		p.nextToken()
	}

	// Restore state
	p.l.RestoreState(lexerState)
	p.curToken = savedCur
	p.peekToken = savedPeek

	return foundArrow
}

func (p *Parser) parseGroupedExpression() ast.Node {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}
	return exp
}

func (p *Parser) parseSwitchStatement() ast.Node {
	stmt := &ast.SwitchStatement{BaseNode: p.tokenBase()}

	if !p.expectPeekValue(lexer.TokenPunctuation, "(") {
		return nil
	}

	p.nextToken()
	stmt.Discriminant = p.parseExpression(LOWEST)

	if !p.expectPeekValue(lexer.TokenPunctuation, ")") {
		return nil
	}

	if !p.expectPeekValue(lexer.TokenPunctuation, "{") {
		return nil
	}

	for p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		if p.curToken.Value == "case" {
			caseNode := &ast.SwitchCase{BaseNode: p.tokenBase()}
			p.nextToken()
			caseNode.Test = p.parseExpression(LOWEST)
			if !p.expectPeekValue(lexer.TokenPunctuation, ":") {
				return nil
			}
			caseNode.Consequent = p.parseSwitchCaseBody()
			stmt.Cases = append(stmt.Cases, caseNode)
		} else if p.curToken.Value == "default" {
			caseNode := &ast.SwitchCase{BaseNode: p.tokenBase()}
			if !p.expectPeekValue(lexer.TokenPunctuation, ":") {
				return nil
			}
			caseNode.Consequent = p.parseSwitchCaseBody()
			stmt.Cases = append(stmt.Cases, caseNode)
		} else {
			p.Errors = append(p.Errors, fmt.Sprintf("[%d:%d] Expected 'case' or 'default', got %s", p.curToken.Line, p.curToken.Col, p.curToken.Value))
			return nil
		}
	}

	p.expectPeekValue(lexer.TokenPunctuation, "}") // consume }

	return stmt
}

func (p *Parser) parseSwitchCaseBody() []ast.Node {
	var body []ast.Node
	for p.peekToken.Value != "case" && p.peekToken.Value != "default" && p.peekToken.Value != "}" && p.peekToken.Type != lexer.TokenEOF {
		p.nextToken()
		stmt := p.parseStatement()
		if stmt != nil {
			body = append(body, stmt)
		}
	}
	return body
}

func (p *Parser) parseBreakStatement() ast.Node {
	stmt := &ast.BreakStatement{BaseNode: p.tokenBase()}
	if p.peekToken.Value == ";" {
		p.nextToken()
	}
	return stmt
}
