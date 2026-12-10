package lexer

func Split(source string) []string {
	lexemes := make([]string, 0)
	current := make([]rune, 0)
	characters := []rune(source)

	flush := func() {
		if len(current) == 0 {
			return
		}
		lexemes = append(lexemes, string(current))
		current = current[:0]
	}

	for i := 0; i < len(characters); i++ {
		ch := characters[i]

		if isWhitespace(ch) {
			flush()
			continue
		}

		if i+1 < len(characters) && isTwoCharacterRelOp(ch, characters[i+1]) {
			flush()
			lexemes = append(lexemes, string([]rune{ch, characters[i+1]}))
			i++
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

func isWhitespace(ch rune) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func isTwoCharacterRelOp(first, second rune) bool {
	return (first == '=' && second == '=') ||
		(first == '!' && second == '=') ||
		(first == '<' && second == '=') ||
		(first == '>' && second == '=')
}

func isSingleSymbol(ch rune) bool {
	switch ch {
	case '(', ')', '{', '}', ',', ';',
		'+', '-', '*', '/',
		'=', '<', '>', '!':
		return true
	default:
		return false
	}
}
