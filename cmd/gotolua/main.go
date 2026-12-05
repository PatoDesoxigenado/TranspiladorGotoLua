package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"TranspiladorGotoLua/internal/codegen"
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/lexer"
	"TranspiladorGotoLua/internal/observability"
	"TranspiladorGotoLua/internal/parser"
	"TranspiladorGotoLua/internal/token"
)

const maxInputSizeBytes = 10 * 1024 * 1024 // 10 MiB

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gotolua", flag.ContinueOnError)
	fs.SetOutput(stderr)

	showLex := fs.Bool("lex", true, "exibe a tabela de tokens gerada pelo analisador léxico")
	emitLua := fs.Bool("emit-lua", false, "emite Lua em vez da tabela de tokens")
	logLevelRaw := fs.String("log-level", "info", "nível de log estruturado (debug, info, warn, error)")
	logFormatRaw := fs.String("log-format", "text", "formato do log estruturado (text, json)")

	fs.Usage = func() {
		fmt.Fprintln(stderr, "Uso: gotolua [flags] <arquivo.go>")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "erro: informe exatamente 1 arquivo-fonte .go")
		fs.Usage()
		return 2
	}

	level, err := observability.ParseLevel(*logLevelRaw)
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 2
	}

	format, err := observability.ParseFormat(*logFormatRaw)
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 2
	}

	logger := observability.NewLogger(observability.Config{
		Level:  level,
		Format: format,
		Output: stderr,
	})

	inputPath := filepath.Clean(fs.Arg(0))
	displayName := filepath.Base(inputPath)

	src, err := readValidatedSource(inputPath, displayName)
	if err != nil {
		logger.Error("input_validation_failed", "file", displayName, "error", err.Error())
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 1
	}

	if *emitLua {
		return transpile(displayName, src, stdout, stderr)
	}

	collector := diagnostics.NewCollector()
	lx := lexer.New(displayName, src, collector, logger)
	tokens, _ := lx.Tokenize()

	if *showLex {
		if err := printTokens(stdout, tokens); err != nil {
			logger.Error("token_output_failed", "file", displayName, "error", err.Error())
			return 1
		}
	}

	for _, d := range collector.All() {
		fmt.Fprintln(stderr, d.String())
	}

	if collector.HasErrors() {
		return 1
	}
	return 0
}

func transpile(file, src string, stdout, stderr io.Writer) int {
	tree, ds := parser.Parse(file, src)
	for _, d := range ds {
		fmt.Fprintln(stderr, d.String())
	}
	if tree == nil {
		return 1
	}
	lua, err := codegen.Generate(tree)
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 1
	}
	if _, err := io.WriteString(stdout, lua); err != nil {
		fmt.Fprintf(stderr, "erro ao escrever Lua: %v\n", err)
		return 1
	}
	return 0
}

func readValidatedSource(cleanPath, displayName string) (string, error) {
	if strings.ToLower(filepath.Ext(cleanPath)) != ".go" {
		return "", fmt.Errorf("arquivo %q deve possuir extensão .go", displayName)
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("arquivo %q não encontrado", displayName)
		}
		return "", fmt.Errorf("falha ao inspecionar %q", displayName)
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q não é um arquivo regular", displayName)
	}

	if info.Size() > maxInputSizeBytes {
		return "", fmt.Errorf("arquivo %q excede o limite máximo de %d bytes", displayName, maxInputSizeBytes)
	}

	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return "", fmt.Errorf("falha ao ler arquivo %q", displayName)
	}

	return string(data), nil
}

func printTokens(w io.Writer, tokens []token.Token) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "POS\tTIPO\tLITERAL\tASI"); err != nil {
		return err
	}

	for _, tok := range tokens {
		asiFlag := "-"
		if tok.Synthetic {
			asiFlag = "auto"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", tok.Pos.String(), tok.Type, formatLiteral(tok), asiFlag); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func formatLiteral(tok token.Token) string {
	if tok.Type == token.STRING {
		return fmt.Sprintf("%q", tok.Literal)
	}
	if tok.Type == token.EOF {
		return "<EOF>"
	}
	return tok.Literal
}
