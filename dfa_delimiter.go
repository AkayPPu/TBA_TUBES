package main

func dfaDelimiter(input string) bool {
    const (
        q0 = iota
        q1
        q2
        q3
        qReject
    )

    state := q0

    for i := 0; i < len(input); i++ {
        ch := input[i]

        switch state {
        case q0:
            switch ch {
            case '(':
                state = q1
            case ')':
                state = q2
            case ';':
                state = q3
            default:
                state = qReject
            }

        case q1, q2, q3:
            state = qReject
        }

        if state == qReject {
            return false
        }
    }

    return state == q1 ||
        state == q2 ||
        state == q3
}
