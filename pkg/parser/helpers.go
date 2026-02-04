package parser

func (p *Parser) isAssignmentOperator(op string) bool {
	return op == "=" || op == "+=" || op == "-=" || op == "*=" || op == "/=" || op == "%=" || op == "&=" || op == "|=" || op == "^="
}
