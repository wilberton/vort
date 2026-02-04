package emitter

import (
	"fmt"
	"strings"

	"github.com/wilberton/vort/pkg/ast"
)

type Emitter struct {
	builder strings.Builder
	indent  int
}

func New() *Emitter {
	return &Emitter{}
}

var precedence = map[string]int{
	"*": 10, "/": 10, "%": 10,
	"+": 9, "-": 9,
	"<<": 8, ">>": 8, ">>>": 8,
	"<": 7, ">": 7, "<=": 7, ">=": 7,
	"==": 6, "!=": 6, "===": 6, "!==": 6,
	"&": 5,
	"^": 4,
	"|": 3,
	"&&": 2,
	"||": 1,
}

func (e *Emitter) Emit(program *ast.Program) string {
	for _, node := range program.Body {
		e.emitStatement(node)
	}
	return e.builder.String()
}

func (e *Emitter) writeIndent() {
	for i := 0; i < e.indent; i++ {
		e.builder.WriteString("\t")
	}
}

func (e *Emitter) emitStatement(node ast.Node) {
	if node == nil {
		return
	}
	e.writeIndent()
	e.emitNode(node)
	if e.needsSemicolon(node) {
		e.builder.WriteString(";")
	}
	e.builder.WriteString("\n")
}

func (e *Emitter) emitStatements(nodes []ast.Node) {
	for _, node := range nodes {
		e.emitStatement(node)
	}
}

func (e *Emitter) needsSemicolon(node ast.Node) bool {
	switch node.(type) {
	case *ast.VariableDeclaration,
		*ast.ExpressionStatement,
		*ast.AssignmentExpression,
		*ast.ReturnStatement,
		*ast.ThrowStatement,
		*ast.BreakStatement:
		return true
	default:
		return false
	}
}

func (e *Emitter) emitNode(node ast.Node) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.PostfixExpression:
		e.emitNode(n.Left)
		e.builder.WriteString(n.Operator)
	case *ast.VariableDeclaration:
		e.builder.WriteString(fmt.Sprintf("%s %s", n.Kind, n.Identifier.Name))
		if n.Init != nil {
			e.builder.WriteString(" = ")
			e.emitNode(n.Init)
		}
	case *ast.FunctionDeclaration:
		if n.Name != nil {
			e.builder.WriteString(fmt.Sprintf("function %s(", n.Name.Name))
		} else {
			e.builder.WriteString("function (")
		}
		for i, param := range n.Parameters {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.builder.WriteString(param.Name.Name)
			if param.DefaultValue != nil {
				e.builder.WriteString(" = ")
				e.emitNode(param.DefaultValue)
			}
		}
		e.builder.WriteString(") ")
		e.emitBlockStatements(n.Body)
	case *ast.ReturnStatement:
		e.builder.WriteString("return")
		if n.Argument != nil {
			e.builder.WriteString(" ")
			e.emitNode(n.Argument)
		}
	case *ast.Identifier:
		e.builder.WriteString(n.Name)
	case *ast.Literal:
		e.builder.WriteString(n.Raw)
	case *ast.InterfaceDeclaration:
		return
	case *ast.ExpressionStatement:
		e.emitNode(n.Expression)
	case *ast.AssignmentExpression:
		e.emitNode(n.Left)
		e.builder.WriteString(" " + n.Operator + " ")
		e.emitNode(n.Right)
	case *ast.CallExpression:
		e.emitNode(n.Callee)
		e.builder.WriteString("(")
		for i, arg := range n.Arguments {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.emitNode(arg)
		}
		e.builder.WriteString(")")
	case *ast.MemberExpression:
		e.emitNode(n.Object)
		if n.Computed {
			e.builder.WriteString("[")
			e.emitNode(n.Property)
			e.builder.WriteString("]")
		} else {
			e.builder.WriteString(".")
			if id, ok := n.Property.(*ast.Identifier); ok {
				e.builder.WriteString(id.Name)
			} else {
				e.emitNode(n.Property)
			}
		}
	case *ast.ArrayExpression:
		e.builder.WriteString("[")
		for i, el := range n.Elements {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.emitNode(el)
		}
		e.builder.WriteString("]")
	case *ast.ArrowFunction:
		e.builder.WriteString("(")
		for i, param := range n.Parameters {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.builder.WriteString(param.Name.Name)
			if param.DefaultValue != nil {
				e.builder.WriteString(" = ")
				e.emitNode(param.DefaultValue)
			}
		}
		e.builder.WriteString(") => ")
		if len(n.Body) == 1 {
			if ret, ok := n.Body[0].(*ast.ReturnStatement); ok {
				e.emitNode(ret.Argument)
				return
			}
		}
		e.emitBlockStatements(n.Body)
	case *ast.BinaryExpression:
		e.emitBinaryChild(n.Left, n.Operator, false)
		e.builder.WriteString(" " + n.Operator + " ")
		e.emitBinaryChild(n.Right, n.Operator, true)
	case *ast.BlockStatement:
		e.emitBlockStatements(n.Statements)
	case *ast.IfStatement:
		e.builder.WriteString("if (")
		e.emitNode(n.Test)
		e.builder.WriteString(") ")
		e.emitControlBody(n.Consequent)
		if n.Alternate != nil {
			e.builder.WriteString(" else ")
			e.emitControlBody(n.Alternate)
		}
	case *ast.ThrowStatement:
		e.builder.WriteString("throw ")
		e.emitNode(n.Argument)
	case *ast.WhileStatement:
		e.builder.WriteString("while (")
		e.emitNode(n.Test)
		e.builder.WriteString(") ")
		e.emitControlBody(n.Body)
	case *ast.ForStatement:
		e.builder.WriteString("for (")
		e.emitNode(n.Init)
		e.builder.WriteString("; ")
		e.emitNode(n.Test)
		e.builder.WriteString("; ")
		e.emitNode(n.Update)
		e.builder.WriteString(") ")
		e.emitControlBody(n.Body)
	case *ast.ClassDeclaration:
		e.builder.WriteString("class " + n.Name.Name + " {\n")
		e.indent++
		for _, node := range n.Body {
			e.emitStatement(node)
		}
		e.indent--
		e.writeIndent()
		e.builder.WriteString("}")
	case *ast.MethodDeclaration:
		if n.Name.Name == "constructor" {
			e.builder.WriteString("constructor(")
		} else {
			e.builder.WriteString(n.Name.Name + "(")
		}
		for i, param := range n.Parameters {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.builder.WriteString(param.Name.Name)
			if param.DefaultValue != nil {
				e.builder.WriteString(" = ")
				e.emitNode(param.DefaultValue)
			}
		}
		e.builder.WriteString(") ")
		e.emitNode(n.Body)
	case *ast.NewExpression:
		e.builder.WriteString("new ")
		e.emitNode(n.Callee)
	case *ast.ObjectLiteral:
		e.builder.WriteString("{")
		for i, prop := range n.Properties {
			if i > 0 {
				e.builder.WriteString(", ")
			}
			e.emitNode(prop)
		}
		e.builder.WriteString("}")
	case *ast.ObjectProperty:
		// Method shorthand check
		if fn, ok := n.Value.(*ast.FunctionDeclaration); ok && fn.Name != nil {
			// Actually, even if it has a name, if it was parsed as method shorthand, 
			// the name will match the key.
			// Let's check if they are the same identifier (referentially or by name)
			var keyName string
			if id, ok := n.Key.(*ast.Identifier); ok {
				keyName = id.Name
			}
			
			if keyName != "" && keyName == fn.Name.Name {
				// Emit as method shorthand: key() { ... }
				e.builder.WriteString(keyName + "(")
				for i, param := range fn.Parameters {
					if i > 0 {
						e.builder.WriteString(", ")
					}
					e.builder.WriteString(param.Name.Name)
					if param.DefaultValue != nil {
						e.builder.WriteString(" = ")
						e.emitNode(param.DefaultValue)
					}
				}
				e.builder.WriteString(") ")
				e.emitBlockStatements(fn.Body)
				return
			}
		}

		if id, ok := n.Key.(*ast.Identifier); ok {
			e.builder.WriteString(id.Name)
		} else {
			e.emitNode(n.Key)
		}
		e.builder.WriteString(": ")
		e.emitNode(n.Value)
	case *ast.PrefixExpression:
		e.builder.WriteString(n.Operator)
		if _, ok := n.Right.(*ast.BinaryExpression); ok {
			e.builder.WriteString("(")
			e.emitNode(n.Right)
			e.builder.WriteString(")")
		} else {
			e.emitNode(n.Right)
		}
	case *ast.SwitchStatement:
		e.builder.WriteString("switch (")
		e.emitNode(n.Discriminant)
		e.builder.WriteString(") {\n")
		e.indent++
		for _, caseNode := range n.Cases {
			e.emitNode(caseNode)
		}
		e.indent--
		e.writeIndent()
		e.builder.WriteString("}")
	case *ast.SwitchCase:
		e.writeIndent()
		if n.Test != nil {
			e.builder.WriteString("case ")
			e.emitNode(n.Test)
			e.builder.WriteString(":\n")
		} else {
			e.builder.WriteString("default:\n")
		}
		e.indent++
		e.emitStatements(n.Consequent)
		e.indent--
	case *ast.BreakStatement:
		e.builder.WriteString("break")
	}
}

func (e *Emitter) emitBlockStatements(statements []ast.Node) {
	e.builder.WriteString("{\n")
	e.indent++
	e.emitStatements(statements)
	e.indent--
	e.writeIndent()
	e.builder.WriteString("}")
}

func (e *Emitter) emitControlBody(body ast.Node) {
	if body == nil {
		return
	}
	if _, ok := body.(*ast.BlockStatement); ok {
		e.emitNode(body)
		return
	}
	if _, ok := body.(*ast.IfStatement); ok {
		e.emitNode(body)
		return
	}
	e.builder.WriteString("\n")
	e.indent++
	e.emitStatement(body)
	e.indent--
}

func (e *Emitter) emitBinaryChild(node ast.Node, parentOp string, isRight bool) {
	if bin, ok := node.(*ast.BinaryExpression); ok {
		pPrec := precedence[parentOp]
		cPrec := precedence[bin.Operator]
		
		if cPrec < pPrec || (isRight && cPrec == pPrec) {
			e.builder.WriteString("(")
			e.emitNode(node)
			e.builder.WriteString(")")
			return
		}
	}
	e.emitNode(node)
}
