package ast

type BlockStatement struct {
	BaseNode
	Statements []Node
}

func (b *BlockStatement) GetType() NodeType { return NodeBlockStmt }

type IfStatement struct {
	BaseNode
	Test       Node
	Consequent Node // Can be another IfStatement, BlockStatement, or any single statement
	Alternate  Node // Can be another IfStatement, BlockStatement, or any single statement
}

func (i *IfStatement) GetType() NodeType { return NodeIfStmt }

type ThrowStatement struct {
	BaseNode
	Argument Node
}

func (t *ThrowStatement) GetType() NodeType { return NodeThrowStmt }

type WhileStatement struct {
	BaseNode
	Test Node
	Body Node
}

func (w *WhileStatement) GetType() NodeType { return NodeWhileStmt }

type ForStatement struct {
	BaseNode
	Init      Node
	Test      Node
	Update    Node
	Body      Node
}

func (f *ForStatement) GetType() NodeType { return NodeForStmt }

type ClassDeclaration struct {
	BaseNode
	Name    *Identifier
	Body    []Node // PropertySignatures and MethodDeclarations
}

func (c *ClassDeclaration) GetType() NodeType { return NodeClassDecl }

type MethodDeclaration struct {
	BaseNode
	Name       *Identifier
	Parameters []*Parameter
	ReturnType *TypeAnnotation
	Body       *BlockStatement
}

func (m *MethodDeclaration) GetType() NodeType { return NodeMethodDecl }

type NewExpression struct {
	BaseNode
	Callee Node
}

func (n *NewExpression) GetType() NodeType { return NodeNewExpr }

type SwitchStatement struct {
	BaseNode
	Discriminant Node
	Cases        []*SwitchCase
}

func (s *SwitchStatement) GetType() NodeType { return NodeSwitchStmt }

type SwitchCase struct {
	BaseNode
	Test       Node // nil for default
	Consequent []Node
}

func (s *SwitchCase) GetType() NodeType { return NodeSwitchCase }

type BreakStatement struct {
	BaseNode
}

func (b *BreakStatement) GetType() NodeType { return NodeBreakStmt }
