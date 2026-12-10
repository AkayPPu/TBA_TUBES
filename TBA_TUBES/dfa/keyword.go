package dfa

var keywordTransitions = map[int]map[rune]int{
	0:  {'i': 1, 'e': 2, 'w': 3, 'r': 4},
	1:  {'n': 5, 'f': 6},
	5:  {'t': 7},
	2:  {'l': 8},
	8:  {'s': 9},
	9:  {'e': 10},
	3:  {'h': 11},
	11: {'i': 12},
	12: {'l': 13},
	13: {'e': 14},
	4:  {'e': 15},
	15: {'t': 16},
	16: {'u': 17},
	17: {'r': 18},
	18: {'n': 19},
}

var keywordAcceptStates = map[int]bool{
	6:  true, // if
	7:  true, // int
	10: true, // else
	14: true, // while
	19: true, // return
}

func dfaKeyword(lexeme string) bool {
	if lexeme == "" {
		return false
	}

	state := 0
	for _, ch := range lexeme {
		nextState, exists := keywordTransitions[state][ch]
		if !exists {
			return false
		}
		state = nextState
	}

	return keywordAcceptStates[state]
}
