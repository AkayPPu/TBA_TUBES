package main

import (
    "fmt"
    "os"
    "strings"
)

func main() {
    if len(os.Args) != 2 {
        fmt.Fprintln(os.Stderr, "Usage: go run . <file.cpp>")
        os.Exit(1)
    }

    filePath := os.Args[1]

    source, err := os.ReadFile(filePath)
    if err != nil {
        fmt.Fprintln(os.Stderr, "Error reading file:", err)
        os.Exit(1)
    }

    lexemes := Split(string(source))

    tokens, accepted := MultiDFA(lexemes)

    if !accepted {
        fmt.Println("Syntax Error")
        return
    }

    tokenNames := make([]string, len(tokens))

    for i, token := range tokens {
        tokenNames[i] = string(token)
    }

    fmt.Printf("[%s]\n", strings.Join(tokenNames, ", "))
}
