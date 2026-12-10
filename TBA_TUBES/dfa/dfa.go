package dfa

import "fmt"

func ClassifyLexeme(lexeme string) (TokenType, bool) {
	// Prioritas 1: keyword.
	if dfaKeyword(lexeme) {
		switch lexeme {
		case "int":
			return KW_INT, true
		case "if":
			return KW_IF, true
		case "else":
			return KW_ELSE, true
		case "while":
			return KW_WHILE, true
		case "return":
			return KW_RETURN, true
		}
	}

	if dfaIdentifier(lexeme) {
		return ID, true
	}
	if dfaInteger(lexeme) {
		return INT_LIT, true
	}

	if dfaAssignOp(lexeme) {
		return ASSIGN, true
	}

	if dfaRelOp(lexeme) {
		return REL_OP, true
	}

	if dfaArithOp(lexeme) {
		return ARITH_OP, true
	}

	if tokenType, accepted := dfaDelimiter(lexeme); accepted {
		return tokenType, true
	}

	return "", false
}

func MultiDFA(lexemes []string) ([]Token, error) {
	tokens := make([]Token, 0, len(lexemes))

	for _, lexeme := range lexemes {
		tokenType, accepted := ClassifyLexeme(lexeme)
		if !accepted {
			return nil, fmt.Errorf("lexeme tidak dikenali: %q", lexeme)
		}

		tokens = append(tokens, Token{
			Lexeme: lexeme,
			Type:   tokenType,
		})
	}

	return tokens, nil
}

func TokenNames(tokens []Token) []string {
	names := make([]string, 0, len(tokens))
	for _, token := range tokens {
		names = append(names, string(token.Type))
	}
	return names
}
