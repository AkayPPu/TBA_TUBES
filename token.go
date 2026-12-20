package main

type Token string

const (
    TokenVar     Token = "VAR"
    TokenIntLit  Token = "INT_LIT"
    TokenAssign  Token = "ASSIGN"
    TokenArithOp Token = "ARITH_OP"
    TokenLParen  Token = "LPAREN"
    TokenRParen  Token = "RPAREN"
    TokenSemi    Token = "SEMI"
)
