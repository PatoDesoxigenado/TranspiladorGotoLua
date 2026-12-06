package lexer

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/observability"
	"TranspiladorGotoLua/internal/token"
)

type expectedToken struct {
	typ       token.TokenType
	lit       string
	synthetic bool
}

func assertTokens(t *testing.T, src string, want []expectedToken) ([]token.Token, *diagnostics.Collector, Stats) {
	t.Helper()
	collector := diagnostics.NewCollector()
	lx := New("test.go", src, collector, nil)
	got, stats := lx.Tokenize()

	if len(got) != len(want) {
		t.Fatalf("quantidade de tokens = %d, esperado %d\nobtido: %+v", len(got), len(want), got)
	}

	for i, w := range want {
		if got[i].Type != w.typ || got[i].Literal != w.lit || got[i].Synthetic != w.synthetic {
			t.Fatalf("token[%d] = (%s, %q, synthetic=%v), esperado (%s, %q, synthetic=%v)",
				i, got[i].Type, got[i].Literal, got[i].Synthetic, w.typ, w.lit, w.synthetic)
		}
	}

	return got, collector, stats
}

func TestKeywordsIdentifiersAndLiterals(t *testing.T) {
	src := `package import var const type struct func return if else switch case default for range break continue true false _ variável123 42 3.14 .5 "olá\n\t\"mundo\"\\"`
	want := []expectedToken{
		{token.PACKAGE, "package", false},
		{token.IMPORT, "import", false},
		{token.VAR, "var", false},
		{token.CONST, "const", false},
		{token.TYPE, "type", false},
		{token.STRUCT, "struct", false},
		{token.FUNC, "func", false},
		{token.RETURN, "return", false},
		{token.IF, "if", false},
		{token.ELSE, "else", false},
		{token.SWITCH, "switch", false},
		{token.CASE, "case", false},
		{token.DEFAULT, "default", false},
		{token.FOR, "for", false},
		{token.RANGE, "range", false},
		{token.BREAK, "break", false},
		{token.CONTINUE, "continue", false},
		{token.TRUE, "true", false},
		{token.FALSE, "false", false},
		{token.IDENT, "_", false},
		{token.IDENT, "variável123", false},
		{token.INT, "42", false},
		{token.FLOAT, "3.14", false},
		{token.FLOAT, ".5", false},
		{token.STRING, "olá\n\t\"mundo\"\\", false},
		{token.SEMICOLON, ";", true}, // ASI no EOF após STRING
		{token.EOF, "", false},
	}

	_, collector, _ := assertTokens(t, src, want)
	if collector.HasErrors() {
		t.Fatalf("não esperava erros léxicos, obteve: %v", collector.All())
	}
}

func TestOperatorsAndDelimiters(t *testing.T) {
	src := `= := + - * / % ++ -- == != < <= > >= && || ! ( ) { } [ ] , . : ;`
	want := []expectedToken{
		{token.ASSIGN, "=", false},
		{token.DEFINE, ":=", false},
		{token.PLUS, "+", false},
		{token.MINUS, "-", false},
		{token.ASTERISK, "*", false},
		{token.SLASH, "/", false},
		{token.PERCENT, "%", false},
		{token.INC, "++", false},
		{token.DEC, "--", false},
		{token.EQ, "==", false},
		{token.NEQ, "!=", false},
		{token.LT, "<", false},
		{token.LTE, "<=", false},
		{token.GT, ">", false},
		{token.GTE, ">=", false},
		{token.AND, "&&", false},
		{token.OR, "||", false},
		{token.NOT, "!", false},
		{token.LPAREN, "(", false},
		{token.RPAREN, ")", false},
		{token.LBRACE, "{", false},
		{token.RBRACE, "}", false},
		{token.LBRACKET, "[", false},
		{token.RBRACKET, "]", false},
		{token.COMMA, ",", false},
		{token.DOT, ".", false},
		{token.COLON, ":", false},
		{token.SEMICOLON, ";", false},
		{token.EOF, "", false},
	}

	_, collector, _ := assertTokens(t, src, want)
	if collector.HasErrors() {
		t.Fatalf("não esperava erros léxicos, obteve: %v", collector.All())
	}
}

func TestASIRules(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []expectedToken
	}{
		{
			name: "gatilhos de ASI em quebras de linha",
			src:  "x := 1\ny := 2.5\ns := \"ok\"\nb := true\nc := false\ni++\nj--\nreturn\nbreak\ncontinue\nf()\na[0]\n}",
			want: []expectedToken{
				{token.IDENT, "x", false}, {token.DEFINE, ":=", false}, {token.INT, "1", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "y", false}, {token.DEFINE, ":=", false}, {token.FLOAT, "2.5", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "s", false}, {token.DEFINE, ":=", false}, {token.STRING, "ok", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "b", false}, {token.DEFINE, ":=", false}, {token.TRUE, "true", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "c", false}, {token.DEFINE, ":=", false}, {token.FALSE, "false", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "i", false}, {token.INC, "++", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "j", false}, {token.DEC, "--", false}, {token.SEMICOLON, ";", true},
				{token.RETURN, "return", false}, {token.SEMICOLON, ";", true},
				{token.BREAK, "break", false}, {token.SEMICOLON, ";", true},
				{token.CONTINUE, "continue", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "f", false}, {token.LPAREN, "(", false}, {token.RPAREN, ")", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "a", false}, {token.LBRACKET, "[", false}, {token.INT, "0", false}, {token.RBRACKET, "]", false}, {token.SEMICOLON, ";", true},
				{token.RBRACE, "}", false}, {token.SEMICOLON, ";", true},
				{token.EOF, "", false},
			},
		},
		{
			name: "não insere ASI após operadores e delimitadores de abertura",
			src:  "x := 1 +\n2,\n(\n{\na =\n3",
			want: []expectedToken{
				{token.IDENT, "x", false}, {token.DEFINE, ":=", false}, {token.INT, "1", false}, {token.PLUS, "+", false},
				{token.INT, "2", false}, {token.COMMA, ",", false},
				{token.LPAREN, "(", false},
				{token.LBRACE, "{", false},
				{token.IDENT, "a", false}, {token.ASSIGN, "=", false},
				{token.INT, "3", false}, {token.SEMICOLON, ";", true},
				{token.EOF, "", false},
			},
		},
		{
			name: "ASI com comentário de linha e bloco",
			src:  "a := 1 // comentário\nb := 2 /* mesma linha */ + 3\nc := 4 /* multi\nlinha */ + 5",
			want: []expectedToken{
				{token.IDENT, "a", false}, {token.DEFINE, ":=", false}, {token.INT, "1", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "b", false}, {token.DEFINE, ":=", false}, {token.INT, "2", false}, {token.PLUS, "+", false}, {token.INT, "3", false}, {token.SEMICOLON, ";", true},
				{token.IDENT, "c", false}, {token.DEFINE, ":=", false}, {token.INT, "4", false}, {token.SEMICOLON, ";", true},
				{token.PLUS, "+", false}, {token.INT, "5", false}, {token.SEMICOLON, ";", true},
				{token.EOF, "", false},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, collector, _ := assertTokens(t, tc.src, tc.want)
			if collector.HasErrors() {
				t.Fatalf("erros inesperados: %v", collector.All())
			}
		})
	}
}

func TestPositionsBOMAndCRLF(t *testing.T) {
	src := "\uFEFFx := 1\r\n  á := \"oi\"\r\n"
	got, collector, stats := assertTokens(t, src, []expectedToken{
		{token.IDENT, "x", false},
		{token.DEFINE, ":=", false},
		{token.INT, "1", false},
		{token.SEMICOLON, ";", true},
		{token.IDENT, "á", false},
		{token.DEFINE, ":=", false},
		{token.STRING, "oi", false},
		{token.SEMICOLON, ";", true},
		{token.EOF, "", false},
	})

	if collector.HasErrors() {
		t.Fatalf("erros inesperados: %v", collector.All())
	}
	if stats.SyntheticSemicolons != 2 {
		t.Fatalf("SyntheticSemicolons = %d, esperado 2", stats.SyntheticSemicolons)
	}

	// 'x' na linha 1, coluna 1 (BOM removido).
	if got[0].Pos.Line != 1 || got[0].Pos.Column != 1 {
		t.Fatalf("pos(x) = %d:%d, esperado 1:1", got[0].Pos.Line, got[0].Pos.Column)
	}
	// 'á' na linha 2, coluna 3 (após 2 espaços).
	if got[4].Pos.Line != 2 || got[4].Pos.Column != 3 {
		t.Fatalf("pos(á) = %d:%d, esperado 2:3", got[4].Pos.Line, got[4].Pos.Column)
	}
	// ':=' após 'á' deve estar na coluna 5 (contagem por rune, não byte).
	if got[5].Pos.Line != 2 || got[5].Pos.Column != 5 {
		t.Fatalf("pos(:=) = %d:%d, esperado 2:5", got[5].Pos.Line, got[5].Pos.Column)
	}
}

func TestLexicalErrorsAndRecovery(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantCode string
	}{
		{name: "caractere ilegal", src: "@", wantCode: ErrIllegalChar},
		{name: "string não fechada antes de newline", src: "\"abc\nx := 1", wantCode: ErrUnterminatedString},
		{name: "string não fechada no EOF", src: "\"abc", wantCode: ErrUnterminatedString},
		{name: "escape inválido", src: "\"a\\qb\"", wantCode: ErrInvalidEscape},
		{name: "comentário de bloco não fechado", src: "x := 1 /* sem fim", wantCode: ErrUnterminatedComment},
		{name: "número malformado com dois pontos", src: "1.2.3", wantCode: ErrMalformedNumber},
		{name: "número malformado com pontos seguidos", src: "1..2", wantCode: ErrMalformedNumber},
		{name: "operador & isolado", src: "a & b", wantCode: ErrUnsupportedOperator},
		{name: "operador | isolado", src: "a | b", wantCode: ErrUnsupportedOperator},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			collector := diagnostics.NewCollector()
			lx := New("err.go", tc.src, collector, nil)
			tokens, stats := lx.Tokenize()

			if len(tokens) == 0 || tokens[len(tokens)-1].Type != token.EOF {
				t.Fatalf("Tokenize() deveria sempre encerrar com EOF, obteve: %+v", tokens)
			}
			if !collector.HasErrors() || stats.LexicalErrors == 0 {
				t.Fatalf("esperava erro %s, mas nenhum foi registrado", tc.wantCode)
			}
			if collector.All()[0].Code != tc.wantCode {
				t.Fatalf("código de erro = %s, esperado %s (msg: %s)",
					collector.All()[0].Code, tc.wantCode, collector.All()[0].Message)
			}
		})
	}

	t.Run("recuperação acumulando múltiplos erros", func(t *testing.T) {
		src := "x := @\ny := \"sem_fim\nz := 1.2.3\nw := a & b"
		collector := diagnostics.NewCollector()
		lx := New("multi.go", src, collector, nil)
		tokens, stats := lx.Tokenize()

		if tokens[len(tokens)-1].Type != token.EOF {
			t.Fatal("esperava token final EOF após recuperação")
		}
		if stats.LexicalErrors != 4 || collector.ErrorCount() != 4 {
			t.Fatalf("esperava 4 erros coletados, obteve stats=%d collector=%d (%v)",
				stats.LexicalErrors, collector.ErrorCount(), collector.All())
		}
	})
}

func TestStructuredLoggingMonitoring(t *testing.T) {
	var buf bytes.Buffer
	logger := observability.NewLogger(observability.Config{
		Level:  slog.LevelDebug,
		Format: observability.FormatJSON,
		Output: &buf,
	})

	collector := diagnostics.NewCollector()
	lx := New("monitor.go", "x := 1\ny := @", collector, logger)
	lx.Tokenize()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) < 5 {
		t.Fatalf("esperava múltiplos logs estruturados, obteve %d linhas", len(lines))
	}

	seen := map[string]bool{}
	for _, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("linha de log inválida (%q): %v", line, err)
		}
		if msg, ok := entry["msg"].(string); ok {
			seen[msg] = true
		}
		if entry["phase"] != string(diagnostics.PhaseLexical) {
			t.Fatalf("campo phase inesperado no log: %v", entry)
		}
	}

	expectedEvents := []string{
		"lexical_analysis_started",
		"token_emitted",
		"asi_semicolon_inserted",
		"lexical_error_detected",
		"lexical_analysis_completed_with_errors",
	}
	for _, ev := range expectedEvents {
		if !seen[ev] {
			t.Fatalf("evento de monitoramento %q não foi emitido; vistos: %v", ev, seen)
		}
	}
}

func TestExampleFixtureIntegration(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "exemplo.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("falha ao ler fixture %s: %v", path, err)
	}

	collector := diagnostics.NewCollector()
	lx := New("exemplo.go", string(data), collector, nil)
	tokens, stats := lx.Tokenize()

	if collector.HasErrors() {
		t.Fatalf("exemplo.go não deveria ter erros léxicos: %v", collector.All())
	}
	if stats.TotalTokens == 0 || stats.SyntheticSemicolons == 0 {
		t.Fatalf("estatísticas inesperadas para exemplo.go: %+v", stats)
	}
	if tokens[len(tokens)-1].Type != token.EOF {
		t.Fatal("último token deveria ser EOF")
	}
}
