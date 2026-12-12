
package lexer

import "unicode"

func Split(source string) []string {
	lexemes := make([]string, 0)
	current := make([]rune, 0)

	flush := func() {
		if len(current) == 0 {
			return
		}

		lexemes = append(lexemes, string(current))
		current = current[:0]
	}

	for _, ch := range source {
		if unicode.IsSpace(ch) {
			flush()
			continue
		}

		if isSingleSymbol(ch) {
			flush()
			lexemes = append(lexemes, string(ch))
			continue
		}

		current = append(current, ch)
	}

	flush()
	return lexemes
}

func isSingleSymbol(ch rune) bool {
	switch ch {
	case '(', ')', ';', '=', '+', '-', '*', '/':
		return true
	default:
		return false
	}
}
