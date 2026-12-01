package observability

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input   string
		want    slog.Level
		wantErr bool
	}{
		{input: "debug", want: slog.LevelDebug},
		{input: "INFO", want: slog.LevelInfo},
		{input: " warn ", want: slog.LevelWarn},
		{input: "warning", want: slog.LevelWarn},
		{input: "Error", want: slog.LevelError},
		{input: "trace", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParseLevel(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("ParseLevel(%q) esperava erro, obteve nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseLevel(%q) erro inesperado: %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("ParseLevel(%q) = %v, esperado %v", tc.input, got, tc.want)
		}
	}
}

func TestParseFormat(t *testing.T) {
	tests := []struct {
		input   string
		want    Format
		wantErr bool
	}{
		{input: "text", want: FormatText},
		{input: " JSON ", want: FormatJSON},
		{input: "xml", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParseFormat(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("ParseFormat(%q) esperava erro, obteve nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseFormat(%q) erro inesperado: %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("ParseFormat(%q) = %v, esperado %v", tc.input, got, tc.want)
		}
	}
}

func TestNewLoggerFormatsAndFiltering(t *testing.T) {
	var jsonBuf bytes.Buffer
	jsonLogger := NewLogger(Config{
		Level:  slog.LevelInfo,
		Format: FormatJSON,
		Output: &jsonBuf,
	})

	jsonLogger.Debug("ignorado")
	jsonLogger.Info("evento_teste", "phase", "LEXICAL", "count", 3)

	raw := strings.TrimSpace(jsonBuf.String())
	if raw == "" {
		t.Fatal("esperava saída JSON, mas o buffer está vazio")
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("saída não é JSON válido (%q): %v", raw, err)
	}
	if parsed["msg"] != "evento_teste" || parsed["phase"] != "LEXICAL" {
		t.Fatalf("campos inesperados no log JSON: %v", parsed)
	}

	var textBuf bytes.Buffer
	textLogger := NewLogger(Config{
		Level:  slog.LevelWarn,
		Format: FormatText,
		Output: &textBuf,
	})
	textLogger.Info("ignorado_info")
	textLogger.Warn("aviso_teste", "code", "LEX001")

	textOut := textBuf.String()
	if strings.Contains(textOut, "ignorado_info") {
		t.Fatalf("mensagem INFO não deveria aparecer com nível WARN: %q", textOut)
	}
	if !strings.Contains(textOut, "aviso_teste") || !strings.Contains(textOut, "LEX001") {
		t.Fatalf("saída text esperada não encontrada: %q", textOut)
	}
}

func TestNewNopLogger(t *testing.T) {
	logger := NewNopLogger()
	logger.Error("não deve entrar em pânico ou escrever saída")
}
