package lexer

func (l *Lexer) skipComment() {
	if l.pos + 1 < len(l.input) && l.input[l.pos+1] == '*' {
		// Multi-line comment
		l.pos += 2
		l.col += 2
		for l.pos < len(l.input) {
			if l.input[l.pos] == '*' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '/' {
				l.pos += 2
				l.col += 2
				return
			}
			if l.input[l.pos] == '\n' {
				l.line++
				l.col = 1
			} else {
				l.col++
			}
			l.pos++
		}
	} else {
		// Single-line comment
		for l.pos < len(l.input) && l.input[l.pos] != '\n' {
			l.pos++
			l.col++
		}
	}
}
