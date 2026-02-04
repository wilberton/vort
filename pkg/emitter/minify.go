package emitter

import "unicode"

func Minify(source string) string {
	var out []rune
	inString := false
	var stringQuote rune
	escape := false

	runes := []rune(source)
	length := len(runes)

	isIdent := func(r rune) bool {
		return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
	}

	isOp := func(r rune) bool {
		switch r {
		case '+', '-', '*', '/', '%', '&', '|', '^', '<', '>', '=':
			return true
		default:
			return false
		}
	}

	nextNonSpace := func(i int) rune {
		for j := i; j < length; j++ {
			if !unicode.IsSpace(runes[j]) {
				return runes[j]
			}
		}
		return 0
	}

	var prevNonSpace rune

	for i := 0; i < length; i++ {
		ch := runes[i]

		if inString {
			out = append(out, ch)
			if escape {
				escape = false
				continue
			}
			if ch == '\\' {
				escape = true
				continue
			}
			if ch == stringQuote {
				inString = false
			}
			prevNonSpace = ch
			continue
		}

		if ch == '"' || ch == '\'' {
			inString = true
			stringQuote = ch
			out = append(out, ch)
			prevNonSpace = ch
			continue
		}

		if unicode.IsSpace(ch) {
			next := nextNonSpace(i + 1)
			if next == 0 {
				continue
			}
			if isIdent(prevNonSpace) && isIdent(next) {
				out = append(out, ' ')
				prevNonSpace = ' '
			} else if (prevNonSpace == '+' && next == '+') || (prevNonSpace == '-' && next == '-') {
				out = append(out, ' ')
				prevNonSpace = ' '
			} else if isOp(prevNonSpace) && isOp(next) {
				out = append(out, ' ')
				prevNonSpace = ' '
			}
			continue
		}

		out = append(out, ch)
		prevNonSpace = ch
	}

	return string(out)
}
