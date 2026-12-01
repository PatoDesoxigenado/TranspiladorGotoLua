package diagnostics

import "testing"

func TestPositionString(t *testing.T) {
	withFile := Position{File: "main.go", Line: 10, Column: 4, Offset: 42}
	if got := withFile.String(); got != "main.go:10:4" {
		t.Fatalf("Position.String() = %q, esperado %q", got, "main.go:10:4")
	}

	withoutFile := Position{Line: 3, Column: 7}
	if got := withoutFile.String(); got != "3:7" {
		t.Fatalf("Position.String() = %q, esperado %q", got, "3:7")
	}
}

func TestDiagnosticStringAndCollector(t *testing.T) {
	c := NewCollector()
	if c.HasErrors() || c.ErrorCount() != 0 {
		t.Fatal("coletor novo não deveria possuir erros")
	}

	pos := Position{File: "teste.go", Line: 2, Column: 5}
	c.AddWarning(PhaseLexical, "LEX999", pos, "aviso de teste")
	if c.HasErrors() || c.ErrorCount() != 0 {
		t.Fatal("warning não deve contar como erro")
	}

	c.AddError(PhaseLexical, "LEX001", pos, "caractere inválido '@'")
	if !c.HasErrors() || c.ErrorCount() != 1 {
		t.Fatalf("ErrorCount() = %d, esperado 1", c.ErrorCount())
	}

	all := c.All()
	if len(all) != 2 {
		t.Fatalf("len(All()) = %d, esperado 2", len(all))
	}

	wantStr := "[LEXICAL][LEX001] teste.go:2:5: caractere inválido '@'"
	if got := all[1].String(); got != wantStr {
		t.Fatalf("Diagnostic.String() = %q, esperado %q", got, wantStr)
	}

	// Garante cópia defensiva em All().
	all[0].Message = "mutado"
	if c.All()[0].Message == "mutado" {
		t.Fatal("All() deveria retornar uma cópia independente")
	}
}
