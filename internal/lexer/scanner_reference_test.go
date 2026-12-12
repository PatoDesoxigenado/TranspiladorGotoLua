package lexer

import (
	"go/scanner"
	gotoken "go/token"
	"strconv"
	"strings"
	"testing"

	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/token"
)

func TestGoScannerReference(t *testing.T) {
	const filename = "reference.go"
	for _, tc := range []struct{ name, src string }{
		{"explicit", `package p; var s string = "a\n\t\r\"\\b"; var x = .5;`},
		{"newline", "package p // line comment\nfunc f(x int) bool {\nreturn x+2 >= 3 &&\ntrue || false\n};"},
		{"block comment", "package p; var x = 1 /* first\nsecond\nlast */ var y = /* inline */ 2;"},
		{"EOF", "package p; var x = 42"},
		{"scan address", "package p; import \"fmt\"; func main() { fmt.Scanln(&x) }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			collector := diagnostics.NewCollector()
			got, _ := New(filename, tc.src, collector, nil).Tokenize()
			if ds := collector.All(); len(ds) != 0 {
				t.Fatalf("lexer diagnostics: %v", ds)
			}

			file := gotoken.NewFileSet().AddFile(filename, -1, len(tc.src))
			var reference scanner.Scanner
			reference.Init(file, []byte(tc.src), func(pos gotoken.Position, msg string) {
				t.Fatalf("go/scanner at %s: %s", pos, msg)
			}, 0) // Both lexers discard comments.
			for i := 0; ; i++ {
				pos, kind, lit := reference.Scan()
				p := file.Position(pos)
				want := token.Token{
					Type: token.TokenType(kind.String()), Literal: lit,
					Pos: diagnostics.Position{File: p.Filename, Line: p.Line, Column: p.Column, Offset: p.Offset},
				}
				switch {
				case kind.IsKeyword():
					want.Type = token.TokenType(strings.ToUpper(kind.String()))
				case kind == gotoken.IDENT && lit == "true":
					want.Type = token.TRUE
				case kind == gotoken.IDENT && lit == "false":
					want.Type = token.FALSE
				case kind == gotoken.STRING:
					// The project lexer exposes decoded strings, not source spelling.
					unquoted, err := strconv.Unquote(lit)
					if err != nil {
						t.Fatalf("decode scanner literal %q: %v", lit, err)
					}
					want.Literal = unquoted
				case kind == gotoken.SEMICOLON:
					// go/scanner spells inserted semicolons "\n".
					if lit == "\n" {
						want.Literal, want.Synthetic = ";", true
					}
				case kind.IsOperator():
					// go/scanner reports no literal for other punctuation.
					want.Literal = kind.String()
				}
				if i >= len(got) {
					t.Fatalf("missing token %d: want %+v", i, want)
				}
				if got[i] != want {
					t.Errorf("token %d: got %+v, want %+v", i, got[i], want)
				}
				if kind == gotoken.EOF {
					if i+1 != len(got) {
						t.Errorf("unexpected trailing tokens: %+v", got[i+1:])
					}
					break
				}
			}
		})
	}
}
