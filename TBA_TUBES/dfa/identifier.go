package dfa

type characterClass int

const (
	classOther characterClass = iota
	classLetter
	classDigit
	classUnderscore
)

func getCharacterClass(ch rune) characterClass {
	switch {
	case isASCIILetter(ch):
		return classLetter
	case isASCIIDigit(ch):
		return classDigit
	case ch == '_':
		return classUnderscore
	default:
		return classOther
	}
}

var identifierTransitions = map[int]map[characterClass]int{
	0: {
		classLetter:     1,
		classUnderscore: 1,
	},
	1: {
		classLetter:     1,
		classDigit:      1,
		classUnderscore: 1,
	},
}

var identifierAcceptStates = map[int]bool{
	1: true,
}

func dfaIdentifier(lexeme string) bool {
	if lexeme == "" {
		return false
	}

	state := 0
	for _, ch := range lexeme {
		class := getCharacterClass(ch)
		nextState, exists := identifierTransitions[state][class]
		if !exists {
			return false
		}
		state = nextState
	}

	return identifierAcceptStates[state]
}

func isASCIILetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isASCIIDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}
