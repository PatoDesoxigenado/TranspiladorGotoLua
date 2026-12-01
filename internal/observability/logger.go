// Package observability fornece configuração de logs estruturados (log/slog)
// para monitoramento de comportamento esperado, métricas de execução e falhas do transpilador.
package observability

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Format representa o formato de serialização dos logs estruturados.
type Format string

const (
	// FormatText emite logs legíveis em pares chave=valor para uso em terminal.
	FormatText Format = "text"
	// FormatJSON emite logs estruturados em JSON compatíveis com coletores OpenTelemetry.
	FormatJSON Format = "json"
)

// Config agrupa os parâmetros de criação do logger estruturado.
type Config struct {
	Level  slog.Level
	Format Format
	Output io.Writer
}

// ParseLevel converte uma string (case-insensitive) para slog.Level.
func ParseLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("nível de log inválido %q: use debug, info, warn ou error", raw)
	}
}

// ParseFormat converte uma string (case-insensitive) para Format.
func ParseFormat(raw string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "text":
		return FormatText, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("formato de log inválido %q: use text ou json", raw)
	}
}

// NewLogger cria um *slog.Logger configurado conforme Config.
// Caso Output seja nil, os logs são direcionados para os.Stderr.
func NewLogger(cfg Config) *slog.Logger {
	out := cfg.Output
	if out == nil {
		out = os.Stderr
	}

	opts := &slog.HandlerOptions{
		Level: cfg.Level,
	}

	var handler slog.Handler
	if cfg.Format == FormatJSON {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}

	return slog.New(handler)
}

// NewNopLogger retorna um logger silencioso que descarta todas as mensagens,
// ideal para testes unitários sem poluição de saída.
func NewNopLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{
		Level: slog.LevelError + 1,
	}))
}
