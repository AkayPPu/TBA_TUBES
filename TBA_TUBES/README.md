# Modul Splitter dan Multi-DFA — Proyek TBA

Implementasi ini mengikuti spesifikasi proyek subset C++ pada dokumen tugas:
- Splitter memecah source code menjadi lexeme.
- Multi-DFA mengklasifikasikan lexeme menjadi 16 token terminal.
- DFA dibuat menggunakan tabel transisi state eksplisit, tanpa package `regexp`.
- Operator relasional dua karakter (`==`, `!=`, `<=`, `>=`) dipertahankan sebagai satu lexeme.
- Lexeme yang tidak dikenal menyebabkan error dan dapat diterjemahkan program utama menjadi `Syntax Error`.

## Struktur

```text
TBA-Compiler/
├── main.go                 # program utama kelompok
├── grammar_cnf.txt         # grammar dari anggota kelompok lain
├── go.mod                  # gunakan go.mod milik proyek kelompok
├── dfa/
│   ├── token.go
│   ├── keyword.go
│   ├── identifier.go
│   ├── integer.go
│   ├── operator.go
│   ├── delimiter.go
│   └── dfa.go
└── lexer/
    ├── splitter.go
    └── lexer.go
```

File pengujian disertakan di folder `dfa` dan `lexer`, tetapi tidak wajib dipakai oleh `main.go`.

## Cara menjalankan pengujian

Dari folder modul ini:

```bash
go test ./...
```

## Cara memakai dari main.go

Pastikan import path mengikuti nama module pada `go.mod` kelompok. Jika module kelompok bernama `tba-compiler`, contoh pemakaiannya:

```go
package main

import (
    "fmt"
    "os"

    "tba-compiler/lexer"
)

func main() {
    sourceBytes, err := os.ReadFile("example.cpp")
    if err != nil {
        fmt.Println("Syntax Error")
        return
    }

    tokens, err := lexer.Lex(string(sourceBytes))
    if err != nil {
        fmt.Println("Syntax Error")
        return
    }

    terminalNames := lexer.TokenNames(tokens)
    fmt.Println(terminalNames)
    // Teruskan terminalNames ke CYK Parser milik kelompok.
}
```

Catatan: contoh di atas hanya menunjukkan integrasi Splitter dan Multi-DFA. Program utama final harus mengirim `terminalNames` ke CYK Parser, lalu mencetak tepat satu baris `Accepted` atau `Syntax Error` sesuai hasil keseluruhan parser. Jangan menampilkan debug output pada stdout final.

## Catatan integrasi

1. Jangan menimpa `go.mod` kelompok jika sudah ada. Sesuaikan import `tba-compiler/dfa` dan `tba-compiler/lexer` dengan nama module yang dipakai kelompok.
2. Paket `dfa` menyimpan tipe `Token` dan `TokenType` supaya paket `lexer` dapat memanggil DFA tanpa import cycle.
3. Semua 16 nama terminal ditulis sesuai tabel spesifikasi dan dapat diambil melalui `lexer.TokenNames(tokens)`.
4. Spesifikasi Splitter tidak mencantumkan secara eksplisit pemisahan `=`, `<`, `>`, dan `!` pada daftar simbol tunggal. Implementasi memisahkannya agar operator tunggal dan operator dua karakter dapat diuji oleh DFA. `!` tunggal tetap ditolak.
5. Komentar C++ tidak ditangani karena tidak tercantum sebagai bagian dari subset bahasa pada spesifikasi yang diberikan.
