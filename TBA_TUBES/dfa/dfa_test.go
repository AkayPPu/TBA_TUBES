package dfa

import "testing"

func TestAllSixteenTerminalCategories(t *testing.T) {
	cases := []struct {
		lexeme string
		want   TokenType
	}{
		{"int", KW_INT}, {"if", KW_IF}, {"else", KW_ELSE},
		{"while", KW_WHILE}, {"return", KW_RETURN},
		{"main", ID}, {"_value2", ID}, {"2026", INT_LIT},
		{"=", ASSIGN}, {"==", REL_OP}, {"!=", REL_OP},
		{"<", REL_OP}, {">", REL_OP}, {"<=", REL_OP}, {">=", REL_OP},
		{"+", ARITH_OP}, {"-", ARITH_OP}, {"*", ARITH_OP}, {"/", ARITH_OP},
		{"(", LPAREN}, {")", RPAREN}, {"{", LBRACE}, {"}", RBRACE},
		{",", COMMA}, {";", SEMI},
	}

	for _, testCase := range cases {
		got, accepted := ClassifyLexeme(testCase.lexeme)
		if !accepted || got != testCase.want {
			t.Errorf("ClassifyLexeme(%q) = (%q, %v), want (%q, true)", testCase.lexeme, got, accepted, testCase.want)
		}
	}
}

func TestIdentifierDFA(t *testing.T) {
	valid := []string{"x", "total", "_value", "A_1", "nilai2026"}
	for _, value := range valid {
		if !dfaIdentifier(value) {
			t.Errorf("identifier %q seharusnya diterima", value)
		}
	}

	invalid := []string{"", "2total", "3nilai", "a-b", "a.b"}
	for _, value := range invalid {
		if dfaIdentifier(value) {
			t.Errorf("identifier %q seharusnya ditolak", value)
		}
	}
}

func TestIntegerDFA(t *testing.T) {
	valid := []string{"0", "1", "123", "2026"}
	for _, value := range valid {
		if !dfaInteger(value) {
			t.Errorf("integer %q seharusnya diterima", value)
		}
	}

	invalid := []string{"", "-1", "1a", "3.14", "12_3"}
	for _, value := range invalid {
		if dfaInteger(value) {
			t.Errorf("integer %q seharusnya ditolak", value)
		}
	}
}

func TestOperatorDFAs(t *testing.T) {
	for _, value := range []string{"="} {
		if !dfaAssignOp(value) {
			t.Errorf("assignment %q seharusnya diterima", value)
		}
	}
	for _, value := range []string{"==", "!=", "<", ">", "<=", ">="} {
		if !dfaRelOp(value) {
			t.Errorf("relational operator %q seharusnya diterima", value)
		}
	}
	for _, value := range []string{"+", "-", "*", "/"} {
		if !dfaArithOp(value) {
			t.Errorf("arithmetic operator %q seharusnya diterima", value)
		}
	}
	for _, value := range []string{"", "!", "===", "++", "&&"} {
		if dfaAssignOp(value) || dfaRelOp(value) || dfaArithOp(value) {
			t.Errorf("operator %q seharusnya tidak diterima", value)
		}
	}
}

func TestKeywordIsCaseSensitive(t *testing.T) {
	if !dfaKeyword("int") || dfaKeyword("Int") || dfaKeyword("INT") {
		t.Fatal("DFA keyword harus case-sensitive")
	}
	if tokenType, accepted := ClassifyLexeme("Int"); !accepted || tokenType != ID {
		t.Fatalf("Int harus diklasifikasikan sebagai ID, didapat (%q, %v)", tokenType, accepted)
	}
}

func TestRejectsInvalidLexemes(t *testing.T) {
	invalid := []string{"2total", "3.14", "!", "@", "&&", ""}
	for _, value := range invalid {
		if _, accepted := ClassifyLexeme(value); accepted {
			t.Errorf("lexeme %q seharusnya ditolak", value)
		}
	}
}
