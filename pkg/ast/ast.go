package ast

type NodeType string

const (
	NodeProgram           NodeType = "Program"
	NodeVarDeclaration    NodeType = "VariableDeclaration"
	NodeFuncDeclaration   NodeType = "FunctionDeclaration"
	NodeIdentifier        NodeType = "Identifier"
	NodeLiteral           NodeType = "Literal"
	NodeBinaryExpression  NodeType = "BinaryExpression"
	NodeTypeAnnotation    NodeType = "TypeAnnotation"
	NodeInterfaceDecl     NodeType = "InterfaceDeclaration"
	NodePropertySignature NodeType = "PropertySignature"
	NodeExpressionStmt    NodeType = "ExpressionStatement"
	NodeAssignment        NodeType = "AssignmentExpression"
	NodeCallExpr          NodeType = "CallExpression"
	NodeMemberExpr        NodeType = "MemberExpression"
	NodeReturnStmt        NodeType = "ReturnStatement"
	NodeThrowStmt         NodeType = "ThrowStatement"
	NodeArrowFunc         NodeType = "ArrowFunction"
	NodeArrayExpr         NodeType = "ArrayExpression"
	NodeBlockStmt         NodeType = "BlockStatement"
	NodeIfStmt            NodeType = "IfStatement"
	NodeForStmt           NodeType = "ForStatement"
	NodeWhileStmt         NodeType = "WhileStatement"
	NodeClassDecl         NodeType = "ClassDeclaration"
	NodeMethodDecl        NodeType = "MethodDeclaration"
	NodeNewExpr           NodeType = "NewExpression"
	NodeObjectLiteral     NodeType = "ObjectLiteral"
	NodeObjectProperty    NodeType = "ObjectProperty"
	NodePrefixExpression  NodeType = "PrefixExpression"
	NodePostfixExpression NodeType = "PostfixExpression"
	NodeSwitchStmt        NodeType = "SwitchStatement"
	NodeSwitchCase        NodeType = "SwitchCase"
	NodeBreakStmt         NodeType = "BreakStatement"
)

type Node interface {
	GetType() NodeType
	GetPos() (int, int)
	GetFile() string
}

type BaseNode struct {
	File string
	Line int
	Col  int
}

func (b BaseNode) GetPos() (int, int) { return b.Line, b.Col }
func (b BaseNode) GetFile() string    { return b.File }

type Program struct {
	BaseNode
	Body []Node
}

func (p *Program) GetType() NodeType { return NodeProgram }

type VariableDeclaration struct {
	BaseNode
	Kind       string // "var", "let", "const"
	Identifier *Identifier
	Type       *TypeAnnotation
	Init       Node
}

func (v *VariableDeclaration) GetType() NodeType { return NodeVarDeclaration }

type FunctionDeclaration struct {
	BaseNode
	Name       *Identifier
	Parameters []*Parameter
	ReturnType *TypeAnnotation
	Body       []Node
}

func (f *FunctionDeclaration) GetType() NodeType { return NodeFuncDeclaration }

type Parameter struct {
	BaseNode
	Name         *Identifier
	Type         *TypeAnnotation
	DefaultValue Node
}

func (p *Parameter) GetType() NodeType { return NodeIdentifier }

type ReturnStatement struct {
	BaseNode
	Argument Node
}

func (r *ReturnStatement) GetType() NodeType { return NodeReturnStmt }

type ArrowFunction struct {
	BaseNode
	Parameters []*Parameter
	ReturnType *TypeAnnotation
	Body       []Node
}

func (a *ArrowFunction) GetType() NodeType { return NodeArrowFunc }

type Identifier struct {
	BaseNode
	Name string
}

func (i *Identifier) GetType() NodeType { return NodeIdentifier }

type TypeAnnotation struct {
	BaseNode
	TypeName string // e.g., "string", "number"
	IsArray  bool
}

func (t *TypeAnnotation) GetType() NodeType { return NodeTypeAnnotation }

type Literal struct {
	BaseNode
	Value interface{}
	Raw   string
}

func (l *Literal) GetType() NodeType { return NodeLiteral }

type BinaryExpression struct {
	BaseNode
	Operator string
	Left     Node
	Right    Node
}

func (b *BinaryExpression) GetType() NodeType { return NodeBinaryExpression }

type PrefixExpression struct {
	BaseNode
	Operator string
	Right    Node
}

func (p *PrefixExpression) GetType() NodeType { return NodePrefixExpression }

type PostfixExpression struct {
	BaseNode
	Operator string
	Left     Node
}

func (p *PostfixExpression) GetType() NodeType { return NodePostfixExpression }

type InterfaceDeclaration struct {
	BaseNode
	Name string
	Body []Node // PropertySignatures
}

func (i *InterfaceDeclaration) GetType() NodeType { return NodeInterfaceDecl }

type PropertySignature struct {
	BaseNode
	Key  *Identifier
	Type *TypeAnnotation
}

func (p *PropertySignature) GetType() NodeType { return NodePropertySignature }

type ExpressionStatement struct {
	BaseNode
	Expression Node
}

func (e *ExpressionStatement) GetType() NodeType { return NodeExpressionStmt }

type AssignmentExpression struct {
	BaseNode
	Left     Node // Identifier or MemberExpression
	Operator string
	Right    Node
}

func (a *AssignmentExpression) GetType() NodeType { return NodeAssignment }

type CallExpression struct {
	BaseNode
	Callee    Node
	Arguments []Node
}

func (c *CallExpression) GetType() NodeType { return NodeCallExpr }

type MemberExpression struct {
	BaseNode
	Object   Node
	Property Node // Can be Identifier or Expression
	Computed bool
}

func (m *MemberExpression) GetType() NodeType { return NodeMemberExpr }

type ArrayExpression struct {
	BaseNode
	Elements []Node
}

func (a *ArrayExpression) GetType() NodeType { return NodeArrayExpr }

type ObjectLiteral struct {
	BaseNode
	Properties []*ObjectProperty
}

func (o *ObjectLiteral) GetType() NodeType { return NodeObjectLiteral }

type ObjectProperty struct {
	BaseNode
	Key   Node // Identifier or Literal
	Value Node
}

func (o *ObjectProperty) GetType() NodeType { return NodeObjectProperty }
