package lexer

import (
	"reflect"
	"testing"
)

func TestSplitExampleFromAssignment(t *testing.T) {
	source := `int main() {
	int x = 10+2;
	if (x >= 12) {
		return x;
	}
}`

	got := Split(source)
	want := []string{
		"int", "main", "(", ")", "{", "int", "x", "=", "10", "+", "2", ";",
		"if", "(", "x", ">=", "12", ")", "{", "return", "x", ";", "}", "}",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Split() = %#v, want %#v", got, want)
	}
}

func TestSplitKeepsInvalidLexemesTogether(t *testing.T) {
	got := Split("int 2total = 3.14; x!=y; !")
	want := []string{"int", "2total", "=", "3.14", ";", "x", "!=", "y", ";", "!"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Split() = %#v, want %#v", got, want)
	}
}

func TestSplitAllRelationalOperators(t *testing.T) {
	got := Split("a==b a!=b a<b a>b a<=b a>=b")
	want := []string{"a", "==", "b", "a", "!=", "b", "a", "<", "b", "a", ">", "b", "a", "<=", "b", "a", ">=", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Split() = %#v, want %#v", got, want)
	}
}

func TestLexProducesExpectedTokenNames(t *testing.T) {
	source := `int main() { int x = 10+2; if (x >= 12) { return x; } }`
	tokens, err := Lex(source)
	if err != nil {
		t.Fatalf("Lex() error = %v", err)
	}

	got := TokenNames(tokens)
	want := []string{
		"KW_INT", "ID", "LPAREN", "RPAREN", "LBRACE", "KW_INT", "ID", "ASSIGN",
		"INT_LIT", "ARITH_OP", "INT_LIT", "SEMI", "KW_IF", "LPAREN", "ID", "REL_OP",
		"INT_LIT", "RPAREN", "LBRACE", "KW_RETURN", "ID", "SEMI", "RBRACE", "RBRACE",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TokenNames() = %#v, want %#v", got, want)
	}
}

func TestLexRejectsInvalidLexeme(t *testing.T) {
	_, err := Lex("int main() { int 2total = 5; }")
	if err == nil {
		t.Fatal("Lex() seharusnya menolak lexeme 2total")
	}
}
