package main

func dfaInteger(input string) bool {
    const (
        q0 = iota
        q1
        qReject
    )

    state := q0

    for i := 0; i < len(input); i++ {
        ch := input[i]

        switch state {
        case q0:
            if isASCIIDigit(ch) {
                state = q1
            } else {
                state = qReject
            }

        case q1:
            if isASCIIDigit(ch) {
                state = q1
            } else {
                state = qReject
            }
        }

        if state == qReject {
            return false
        }
    }

    return state == q1
}