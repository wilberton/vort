package checker

import (
	"fmt"

	"github.com/wilberton/vort/pkg/ast"
)

type Symbol struct {
	Name    string
	Type    string // e.g., "number", "string", or custom interface name
	IsConst bool
	Func    *FunctionSig
	ObjMethods map[string]*FunctionSig
}

type FunctionSig struct {
	Name     string
	Params   []string
	MinArgs  int
	MaxArgs  int
	RetType  string
}

type Error struct {
	Msg  string
	File string
	Line int
	Col  int
}

type Scope struct {
	Symbols map[string]*Symbol
	Parent  *Scope
}

func NewScope(parent *Scope) *Scope {
	return &Scope{
		Symbols: make(map[string]*Symbol),
		Parent:  parent,
	}
}

func (s *Scope) Define(name string, typeName string, isConst bool) {
	s.Symbols[name] = &Symbol{Name: name, Type: typeName, IsConst: isConst}
}

func (s *Scope) Resolve(name string) (*Symbol, bool) {
	sym, ok := s.Symbols[name]
	if !ok && s.Parent != nil {
		return s.Parent.Resolve(name)
	}
	return sym, ok
}

type Checker struct {
	RootScope         *Scope
	Errors            []Error
	CurrentReturnType string
	ClassMethods      map[string]map[string]*FunctionSig
	ClassConstructors map[string]*FunctionSig
}

func New() *Checker {
	root := NewScope(nil)
	root.Define("true", "boolean", true)
	root.Define("false", "boolean", true)
	return &Checker{
		RootScope: root,
		ClassMethods: make(map[string]map[string]*FunctionSig),
		ClassConstructors: make(map[string]*FunctionSig),
	}
}

func (c *Checker) log(format string, args ...interface{}) {
	// fmt.Printf("[Check] "+format+"\n", args...)
}

func (c *Checker) Check(program *ast.Program) {
	for _, node := range program.Body {
		c.checkNode(node, c.RootScope)
	}
	// c.log("Check complete. Found %d errors.", len(c.Errors))
}

func (c *Checker) addError(node ast.Node, msg string) {
	l, col := node.GetPos()
	c.Errors = append(c.Errors, Error{Msg: msg, File: node.GetFile(), Line: l, Col: col})
}

func (c *Checker) functionSigFromDecl(name string, params []*ast.Parameter, retType string) *FunctionSig {
	paramTypes := make([]string, 0, len(params))
	minArgs := 0
	for _, param := range params {
		pType := "any"
		if param.Type != nil {
			pType = param.Type.TypeName
			if param.Type.IsArray {
				pType += "[]"
			}
		}
		paramTypes = append(paramTypes, pType)
		if param.DefaultValue == nil {
			minArgs++
		}
	}
	return &FunctionSig{
		Name:    name,
		Params:  paramTypes,
		MinArgs: minArgs,
		MaxArgs: len(params),
		RetType: retType,
	}
}

func (c *Checker) newExpressionType(expr *ast.NewExpression) string {
	switch callee := expr.Callee.(type) {
	case *ast.Identifier:
		return callee.Name
	case *ast.CallExpression:
		if id, ok := callee.Callee.(*ast.Identifier); ok {
			return id.Name
		}
	}
	return "any"
}

func (c *Checker) checkNode(node ast.Node, scope *Scope) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.VariableDeclaration:
		c.log("Checking VarDecl %s", n.Identifier.Name)
		
		// Check for redeclaration in the current scope
		if _, ok := scope.Symbols[n.Identifier.Name]; ok {
			c.addError(n, fmt.Sprintf("Variable %s redeclared", n.Identifier.Name))
		}

		var varType string
		if n.Type != nil {
			varType = n.Type.TypeName
			if n.Type.IsArray {
				varType += "[]"
			}
		}

		var initFuncSig *FunctionSig
		var initObjMethods map[string]*FunctionSig
		if n.Init != nil {
			c.checkNode(n.Init, scope) // Ensure we check the initializer (e.g. arrow function body)
			
			initType := c.inferType(n.Init, scope)
			switch init := n.Init.(type) {
			case *ast.NewExpression:
				initType = c.newExpressionType(init)
			case *ast.CallExpression:
				if newExpr, ok := init.Callee.(*ast.NewExpression); ok {
					initType = c.newExpressionType(newExpr)
				}
			}
			if varType != "" {
				if initType != varType && varType != "any" {
					c.addError(n, fmt.Sprintf("Type mismatch: cannot assign %s to %s", initType, varType))
				}
			} else {
				varType = initType
			}

			switch init := n.Init.(type) {
			case *ast.FunctionDeclaration:
				initFuncSig = c.functionSigFromDecl(n.Identifier.Name, init.Parameters, initType[len("function:"):])
			case *ast.ArrowFunction:
				initFuncSig = c.functionSigFromDecl(n.Identifier.Name, init.Parameters, initType[len("function:"):])
			case *ast.ObjectLiteral:
				initObjMethods = c.objectMethodSignatures(init)
			}
		}

		if varType == "" {
			varType = "any"
		}
		scope.Define(n.Identifier.Name, varType, n.Kind == "const")
		if initFuncSig != nil {
			scope.Symbols[n.Identifier.Name].Func = initFuncSig
		}
		if initObjMethods != nil {
			scope.Symbols[n.Identifier.Name].ObjMethods = initObjMethods
		}
	case *ast.FunctionDeclaration:
		retType := "any"
		if n.ReturnType != nil {
			retType = n.ReturnType.TypeName
		}
		if n.Name != nil {
			scope.Define(n.Name.Name, "function:"+retType, true)
			scope.Symbols[n.Name.Name].Func = c.functionSigFromDecl(n.Name.Name, n.Parameters, retType)
		}

		oldRet := c.CurrentReturnType
		c.CurrentReturnType = retType
		funcScope := NewScope(scope)
		for _, param := range n.Parameters {
			pType := "any"
			if param.Type != nil {
				pType = param.Type.TypeName
			}
			funcScope.Define(param.Name.Name, pType, false)
		}

		for _, stmt := range n.Body {
			c.checkNode(stmt, funcScope)
		}
		c.CurrentReturnType = oldRet
	case *ast.ArrowFunction:
		retType := "any"
		if n.ReturnType != nil {
			retType = n.ReturnType.TypeName
		}
		oldRet := c.CurrentReturnType
		c.CurrentReturnType = retType
		funcScope := NewScope(scope)
		for _, param := range n.Parameters {
			pType := "any"
			if param.Type != nil {
				pType = param.Type.TypeName
			}
			funcScope.Define(param.Name.Name, pType, false)
		}

		for _, stmt := range n.Body {
			c.checkNode(stmt, funcScope)
		}
		c.CurrentReturnType = oldRet
	case *ast.ReturnStatement:
		if c.CurrentReturnType != "" {
			retType := "void"
			if n.Argument != nil {
				retType = c.inferType(n.Argument, scope)
			}
			if retType != c.CurrentReturnType && retType != "any" && c.CurrentReturnType != "any" {
				c.addError(n, fmt.Sprintf("Return type mismatch: expected %s, got %s", c.CurrentReturnType, retType))
			}
		}
		if n.Argument != nil {
			c.checkNode(n.Argument, scope)
		}
	case *ast.InterfaceDeclaration:
		scope.Define(n.Name, "interface", true)
	case *ast.ExpressionStatement:
		c.checkNode(n.Expression, scope)
	case *ast.AssignmentExpression:
		leftType := c.inferType(n.Left, scope)
		rightType := c.inferType(n.Right, scope)
		c.log("Checking Assignment: left=%s right=%s", leftType, rightType)
		
		if leftType != "any" && rightType != "any" && leftType != rightType {
			c.addError(n, fmt.Sprintf("Type mismatch in assignment: cannot assign %s to %s", rightType, leftType))
		}
		
		if id, ok := n.Left.(*ast.Identifier); ok {
			sym, ok := scope.Resolve(id.Name)
			if ok {
				if sym.IsConst {
					c.addError(n, fmt.Sprintf("Type mismatch in assignment: cannot assign %s to const", rightType))
				}
			} else {
				c.addError(n, fmt.Sprintf("Variable %s not defined", id.Name))
			}
		}
		c.checkNode(n.Left, scope)
		c.checkNode(n.Right, scope)
	case *ast.WhileStatement:
		c.checkNode(n.Test, scope)
		c.checkNode(n.Body, scope)
	case *ast.ForStatement:
		forScope := NewScope(scope)
		c.checkNode(n.Init, forScope)
		c.checkNode(n.Test, forScope)
		c.checkNode(n.Update, forScope)
		c.checkNode(n.Body, forScope)
	case *ast.ClassDeclaration:
		scope.Define(n.Name.Name, "class", true)
		classScope := NewScope(scope)
		classScope.Define("this", n.Name.Name, true)
		methods := map[string]*FunctionSig{}
		constructorSig := (*FunctionSig)(nil)
		for _, member := range n.Body {
			if method, ok := member.(*ast.MethodDeclaration); ok && method.Name != nil {
				retType := "any"
				if method.ReturnType != nil {
					retType = method.ReturnType.TypeName
				}
				sig := c.functionSigFromDecl(method.Name.Name, method.Parameters, retType)
				methods[method.Name.Name] = sig
				if method.Name.Name == "constructor" {
					constructorSig = sig
				}
			}
			c.checkNode(member, classScope)
		}
		if len(methods) > 0 {
			c.ClassMethods[n.Name.Name] = methods
		}
		if constructorSig == nil {
			constructorSig = &FunctionSig{
				Name:    "constructor",
				Params:  []string{},
				MinArgs: 0,
				MaxArgs: 0,
				RetType: "any",
			}
		}
		c.ClassConstructors[n.Name.Name] = constructorSig
	case *ast.MethodDeclaration:
		oldRet := c.CurrentReturnType
		if n.ReturnType != nil {
			c.CurrentReturnType = n.ReturnType.TypeName
		} else {
			c.CurrentReturnType = "any"
		}
		methodScope := NewScope(scope)
		for _, param := range n.Parameters {
			pType := "any"
			if param.Type != nil {
				pType = param.Type.TypeName
			}
			methodScope.Define(param.Name.Name, pType, false)
		}
		c.checkNode(n.Body, methodScope)
		c.CurrentReturnType = oldRet
	case *ast.CallExpression:
		if _, ok := n.Callee.(*ast.NewExpression); !ok {
			c.checkNode(n.Callee, scope)
		}
		for _, arg := range n.Arguments {
			c.checkNode(arg, scope)
		}
		c.checkCallArguments(n, scope)
	case *ast.NewExpression:
		c.checkNewArguments(n, nil, scope)
	case *ast.BinaryExpression:
		c.checkNode(n.Left, scope)
		c.checkNode(n.Right, scope)
	case *ast.IfStatement:
		c.checkNode(n.Test, scope)
		c.checkNode(n.Consequent, scope)
		if n.Alternate != nil {
			c.checkNode(n.Alternate, scope)
		}
	case *ast.BlockStatement:
		blockScope := NewScope(scope)
		for _, stmt := range n.Statements {
			c.checkNode(stmt, blockScope)
		}
	case *ast.ThrowStatement:
		if n.Argument != nil {
			c.checkNode(n.Argument, scope)
		}
	case *ast.ObjectLiteral:
		for _, prop := range n.Properties {
			c.checkNode(prop, scope)
		}
	case *ast.ObjectProperty:
		c.checkNode(n.Value, scope)
	case *ast.PrefixExpression:
		c.checkNode(n.Right, scope)
	case *ast.PostfixExpression:
		c.checkNode(n.Left, scope)
	case *ast.SwitchStatement:
		c.checkNode(n.Discriminant, scope)
		for _, caseNode := range n.Cases {
			c.checkNode(caseNode, scope)
		}
	case *ast.SwitchCase:
		if n.Test != nil {
			c.checkNode(n.Test, scope)
		}
		for _, stmt := range n.Consequent {
			c.checkNode(stmt, scope)
		}
	case *ast.BreakStatement:
		// Nothing to check for now
	}
}

func (c *Checker) checkCallArguments(call *ast.CallExpression, scope *Scope) {
	name := "function"
	var sig *FunctionSig

	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		name = callee.Name
		if sym, ok := scope.Resolve(callee.Name); ok {
			sig = sym.Func
		}
	case *ast.MemberExpression:
		objName, propName := c.memberNames(callee)
		if objName != "" && propName != "" {
			if sym, ok := scope.Resolve(objName); ok {
				if sym.ObjMethods != nil {
					if methodSig, ok := sym.ObjMethods[propName]; ok {
						sig = methodSig
						name = objName + "." + propName
					}
				}
				if sig == nil {
					if classMethods, ok := c.ClassMethods[sym.Type]; ok {
						if methodSig, ok := classMethods[propName]; ok {
							sig = methodSig
							name = objName + "." + propName
						}
					}
				}
			}
		}
	}

	if sig == nil {
		if newExpr, ok := call.Callee.(*ast.NewExpression); ok {
			c.checkNewArguments(newExpr, call.Arguments, scope)
		}
		return
	}

	argCount := len(call.Arguments)
	if argCount < sig.MinArgs {
		c.addError(call, fmt.Sprintf("Function %s expects at least %d arguments, got %d", name, sig.MinArgs, argCount))
	}
	if argCount > sig.MaxArgs {
		c.addError(call, fmt.Sprintf("Function %s expects at most %d arguments, got %d", name, sig.MaxArgs, argCount))
	}

	maxCheck := argCount
	if sig.MaxArgs < maxCheck {
		maxCheck = sig.MaxArgs
	}
	for i := 0; i < maxCheck; i++ {
		expected := sig.Params[i]
		if expected == "any" {
			continue
		}
		got := c.inferType(call.Arguments[i], scope)
		if got == "any" || got == expected {
			continue
		}
		c.addError(call, fmt.Sprintf("Argument %d of %s expects %s, got %s", i+1, name, expected, got))
	}
}

func (c *Checker) checkNewArguments(newExpr *ast.NewExpression, args []ast.Node, scope *Scope) {
	className := c.extractNewTargetName(newExpr)
	if className == "" {
		return
	}
	sig, ok := c.ClassConstructors[className]
	if !ok || sig == nil {
		return
	}

	if args == nil {
		args = []ast.Node{}
	}
	argCount := len(args)
	if argCount < sig.MinArgs {
		c.addError(newExpr, fmt.Sprintf("Constructor %s expects at least %d arguments, got %d", className, sig.MinArgs, argCount))
	}
	if argCount > sig.MaxArgs {
		c.addError(newExpr, fmt.Sprintf("Constructor %s expects at most %d arguments, got %d", className, sig.MaxArgs, argCount))
	}

	maxCheck := argCount
	if sig.MaxArgs < maxCheck {
		maxCheck = sig.MaxArgs
	}
	for i := 0; i < maxCheck; i++ {
		expected := sig.Params[i]
		if expected == "any" {
			continue
		}
		got := c.inferType(args[i], scope)
		if got == "any" || got == expected {
			continue
		}
		c.addError(newExpr, fmt.Sprintf("Argument %d of %s expects %s, got %s", i+1, className, expected, got))
	}
}

func (c *Checker) extractNewTargetName(newExpr *ast.NewExpression) string {
	switch callee := newExpr.Callee.(type) {
	case *ast.Identifier:
		return callee.Name
	case *ast.CallExpression:
		if id, ok := callee.Callee.(*ast.Identifier); ok {
			return id.Name
		}
	}
	return ""
}

func (c *Checker) memberNames(member *ast.MemberExpression) (string, string) {
	id, ok := member.Object.(*ast.Identifier)
	if !ok {
		return "", ""
	}
	objName := id.Name
	propName := ""
	switch prop := member.Property.(type) {
	case *ast.Identifier:
		propName = prop.Name
	case *ast.Literal:
		if raw, ok := prop.Value.(string); ok {
			if len(raw) >= 2 && (raw[0] == '"' || raw[0] == '\'') {
				propName = raw[1 : len(raw)-1]
			} else {
				propName = raw
			}
		}
	}
	return objName, propName
}

func (c *Checker) objectMethodSignatures(obj *ast.ObjectLiteral) map[string]*FunctionSig {
	methods := map[string]*FunctionSig{}
	for _, prop := range obj.Properties {
		name := ""
		switch key := prop.Key.(type) {
		case *ast.Identifier:
			name = key.Name
		case *ast.Literal:
			if raw, ok := key.Value.(string); ok {
				if len(raw) >= 2 && (raw[0] == '"' || raw[0] == '\'') {
					name = raw[1 : len(raw)-1]
				} else {
					name = raw
				}
			}
		}
		if name == "" {
			continue
		}
		switch val := prop.Value.(type) {
		case *ast.FunctionDeclaration:
			retType := "any"
			if val.ReturnType != nil {
				retType = val.ReturnType.TypeName
			}
			methods[name] = c.functionSigFromDecl(name, val.Parameters, retType)
		case *ast.ArrowFunction:
			retType := "any"
			if val.ReturnType != nil {
				retType = val.ReturnType.TypeName
			}
			methods[name] = c.functionSigFromDecl(name, val.Parameters, retType)
		}
	}
	if len(methods) == 0 {
		return nil
	}
	return methods
}

func (c *Checker) inferType(node ast.Node, scope *Scope) string {
	if node == nil {
		return "any"
	}
	switch n := node.(type) {
	case *ast.Literal:
		if n.Value == "null" || n.Value == "undefined" {
			return "any"
		}
		if len(n.Raw) > 0 && (n.Raw[0] == '"' || n.Raw[0] == '\'') {
			return "string"
		}
		if n.Raw == "true" || n.Raw == "false" {
			return "boolean"
		}
		return "number"
	case *ast.ObjectLiteral:
		return "any"
	case *ast.Identifier:
		sym, ok := scope.Resolve(n.Name)
		if ok {
			return sym.Type
		}
		return "any"
	case *ast.MemberExpression:
		if n.Computed {
			objType := c.inferType(n.Object, scope)
			if len(objType) > 2 && objType[len(objType)-2:] == "[]" {
				return objType[:len(objType)-2]
			}
		}
		return "any"
	case *ast.ArrayExpression:
		if len(n.Elements) == 0 {
			return "any[]"
		}
		return c.inferType(n.Elements[0], scope) + "[]"
	case *ast.CallExpression:
		if newExpr, ok := n.Callee.(*ast.NewExpression); ok {
			return c.newExpressionType(newExpr)
		}
		calleeType := c.inferType(n.Callee, scope)
		if len(calleeType) > 9 && calleeType[:9] == "function:" {
			return calleeType[9:]
		}
		return "any"
	case *ast.NewExpression:
		return c.newExpressionType(n)
	case *ast.FunctionDeclaration:
		retType := "any"
		if n.ReturnType != nil {
			retType = n.ReturnType.TypeName
		}
		return "function:" + retType
	case *ast.ArrowFunction:
		retType := "any"
		if n.ReturnType != nil {
			retType = n.ReturnType.TypeName
		}
		return "function:" + retType
	case *ast.BinaryExpression:
		left := c.inferType(n.Left, scope)
		right := c.inferType(n.Right, scope)
		if left == "number" && right == "number" {
			switch n.Operator {
			case "==", "!=", "<", ">", "<=", ">=", "===", "!==":
				return "boolean"
			}
			return "number"
		}
		if left == "string" || right == "string" {
			return "string"
		}
		return "any"
	case *ast.PrefixExpression:
		if n.Operator == "!" {
			return "boolean"
		}
		return c.inferType(n.Right, scope)
	case *ast.PostfixExpression:
		return c.inferType(n.Left, scope)
	default:
		return "any"
	}
}
