package dfa

var integerTransitions = map[int]map[characterClass]int{
	0: {classDigit: 1},
	1: {classDigit: 1},
}

var integerAcceptStates = map[int]bool{
	1: true,
}

func dfaInteger(lexeme string) bool {
	if lexeme == "" {
		return false
	}

	state := 0
	for _, ch := range lexeme {
		class := getCharacterClass(ch)
		nextState, exists := integerTransitions[state][class]
		if !exists {
			return false
		}
		state = nextState
	}

	return integerAcceptStates[state]
}
