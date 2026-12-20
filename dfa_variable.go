package main

func dfaVariable(input string) bool {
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
            if isASCIILetter(ch) || ch == '_' {
                state = q1
            } else {
                state = qReject
            }

        case q1:
            if isASCIILetter(ch) || isASCIIDigit(ch) || ch == '_' {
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

func isASCIILetter(ch byte) bool {
    return (ch >= 'a' && ch <= 'z') ||
        (ch >= 'A' && ch <= 'Z')
}

func isASCIIDigit(ch byte) bool {
    return ch >= '0' && ch <= '9'
}
