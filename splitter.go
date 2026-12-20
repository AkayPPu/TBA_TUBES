package main

func Split(source string) []string {
    lexemes := make([]string, 0)
    current := make([]rune, 0)

    funcFlush := func() {
        if len(current) == 0 {
            return
        }

        lexemes = append(lexemes, string(current))
        current = current[:0]
    }

    for _, ch := range source {

        if isWhitespace(ch) {
            funcFlush()
            continue
        }

        if isSplitSymbol(ch) {
            funcFlush()
            lexemes = append(lexemes, string(ch))
            continue
        }

        current = append(current, ch)
    }

    funcFlush()

    return lexemes
}

func isWhitespace(ch rune) bool {
    switch ch {
    case ' ', '\t', '\n', '\r':
        return true
    default:
        return false
    }
}

func isSplitSymbol(ch rune) bool {
    switch ch {
    case '(', ')', ';', '=', '+', '-', '*', '/':
        return true
    default:
        return false
    }
}
