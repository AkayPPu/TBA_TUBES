package dfa

type TokenType string

const (
	KW_INT    TokenType = "KW_INT"
	KW_IF     TokenType = "KW_IF"
	KW_ELSE   TokenType = "KW_ELSE"
	KW_WHILE  TokenType = "KW_WHILE"
	KW_RETURN TokenType = "KW_RETURN"

	ID       TokenType = "ID"
	INT_LIT  TokenType = "INT_LIT"
	ASSIGN   TokenType = "ASSIGN"
	REL_OP   TokenType = "REL_OP"
	ARITH_OP TokenType = "ARITH_OP"

	LPAREN TokenType = "LPAREN"
	RPAREN TokenType = "RPAREN"
	LBRACE TokenType = "LBRACE"
	RBRACE TokenType = "RBRACE"
	COMMA  TokenType = "COMMA"
	SEMI   TokenType = "SEMI"
)

type Token struct {
	Lexeme string
	Type   TokenType
}
