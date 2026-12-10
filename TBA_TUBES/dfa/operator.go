package dfa

var assignmentTransitions = map[int]map[rune]int{
	0: {'=': 1},
}

var assignmentAcceptStates = map[int]bool{
	1: true,
}

func dfaAssignOp(lexeme string) bool {
	return runRuneDFA(lexeme, assignmentTransitions, assignmentAcceptStates)
}

var relationalTransitions = map[int]map[rune]int{
	0: {'=': 1, '!': 2, '<': 3, '>': 4},
	1: {'=': 5},
	2: {'=': 5},
	3: {'=': 5},
	4: {'=': 5},
}

var relationalAcceptStates = map[int]bool{
	3: true,
	4: true,
	5: true,
}

func dfaRelOp(lexeme string) bool {
	return runRuneDFA(lexeme, relationalTransitions, relationalAcceptStates)
}

var arithmeticTransitions = map[int]map[rune]int{
	0: {'+': 1, '-': 1, '*': 1, '/': 1},
}

var arithmeticAcceptStates = map[int]bool{
	1: true,
}

func dfaArithOp(lexeme string) bool {
	return runRuneDFA(lexeme, arithmeticTransitions, arithmeticAcceptStates)
}

func runRuneDFA(
	input string,
	transitions map[int]map[rune]int,
	acceptStates map[int]bool,
) bool {
	if input == "" {
		return false
	}

	state := 0
	for _, ch := range input {
		nextState, exists := transitions[state][ch]
		if !exists {
			return false
		}
		state = nextState
	}

	return acceptStates[state]
}
