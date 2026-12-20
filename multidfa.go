package main

func MultiDFA(lexemes []string) ([]Token, bool) {
    tokens := make([]Token, 0, len(lexemes))

    for _, lexeme := range lexemes {
        if dfaVariable(lexeme) {
            tokens = append(tokens, TokenVar)

        } else if dfaInteger(lexeme) {
            tokens = append(tokens, TokenIntLit)

        } else if dfaAssignOp(lexeme) {
            tokens = append(tokens, TokenAssign)

        } else if dfaArithOp(lexeme) {
            tokens = append(tokens, TokenArithOp)

        } else if dfaDelimiter(lexeme) {

            switch lexeme {
            case "(":
                tokens = append(tokens, TokenLParen)

            case ")":
                tokens = append(tokens, TokenRParen)

            case ";":
                tokens = append(tokens, TokenSemi)
            }

        } else {
            return nil, false
        }
    }

    return tokens, true
}
