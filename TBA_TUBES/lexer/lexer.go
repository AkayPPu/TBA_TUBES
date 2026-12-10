package lexer

import "tba-compiler/dfa"

type Token = dfa.Token
type TokenType = dfa.TokenType

func MultiDFA(lexemes []string) ([]Token, error) {
	return dfa.MultiDFA(lexemes)
}

func Lex(source string) ([]Token, error) {
	lexemes := Split(source)
	return MultiDFA(lexemes)
}

func TokenNames(tokens []Token) []string {
	return dfa.TokenNames(tokens)
}
