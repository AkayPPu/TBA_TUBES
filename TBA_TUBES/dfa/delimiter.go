package dfa

var delimiterTransitions = map[int]map[rune]int{
	0: {
		'(': 1,
		')': 1,
		'{': 1,
		'}': 1,
		',': 1,
		';': 1,
	},
}

var delimiterAcceptStates = map[int]bool{
	1: true,
}

var delimiterTokenTypes = map[string]TokenType{
	"(": LPAREN,
	")": RPAREN,
	"{": LBRACE,
	"}": RBRACE,
	",": COMMA,
	";": SEMI,
}

func dfaDelimiter(lexeme string) (TokenType, bool) {
	if !runRuneDFA(lexeme, delimiterTransitions, delimiterAcceptStates) {
		return "", false
	}

	tokenType, exists := delimiterTokenTypes[lexeme]
	return tokenType, exists
}
