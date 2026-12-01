// Package diagnostics define posições de código-fonte, diagnósticos tipados
// e um coletor compartilhado por todas as fases do transpilador.
package diagnostics

import "fmt"

// Phase identifica a etapa do compilador que originou o diagnóstico.
type Phase string

const (
	PhaseLexical   Phase = "LEXICAL"
	PhaseSyntactic Phase = "SYNTACTIC"
	PhaseSemantic  Phase = "SEMANTIC"
	PhaseCodegen   Phase = "CODEGEN"
)

// Severity indica a criticidade do diagnóstico emitido.
type Severity string

const (
	SeverityError   Severity = "ERROR"
	SeverityWarning Severity = "WARNING"
)

// Position representa uma localização exata (linha, coluna e offset em bytes) no arquivo-fonte.
type Position struct {
	File   string
	Line   int
	Column int
	Offset int
}

// String formata a posição como "<File>:<Line>:<Column>" ou "<Line>:<Column>".
func (p Position) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// Diagnostic representa um erro ou aviso estruturado de compilação.
type Diagnostic struct {
	Phase    Phase
	Severity Severity
	Code     string
	Pos      Position
	Message  string
}

// String formata o diagnóstico no padrão "[PHASE][CODE] <Pos>: <Message>".
func (d Diagnostic) String() string {
	return fmt.Sprintf("[%s][%s] %s: %s", d.Phase, d.Code, d.Pos.String(), d.Message)
}

// Collector acumula diagnósticos durante uma ou mais fases do pipeline.
type Collector struct {
	items []Diagnostic
}

// NewCollector cria um novo coletor de diagnósticos vazio.
func NewCollector() *Collector {
	return &Collector{}
}

// Add registra um diagnóstico já montado no coletor.
func (c *Collector) Add(d Diagnostic) {
	c.items = append(c.items, d)
}

// AddError registra um diagnóstico de erro para a fase e posição informadas.
func (c *Collector) AddError(phase Phase, code string, pos Position, message string) {
	c.Add(Diagnostic{
		Phase:    phase,
		Severity: SeverityError,
		Code:     code,
		Pos:      pos,
		Message:  message,
	})
}

// AddWarning registra um diagnóstico de aviso para a fase e posição informadas.
func (c *Collector) AddWarning(phase Phase, code string, pos Position, message string) {
	c.Add(Diagnostic{
		Phase:    phase,
		Severity: SeverityWarning,
		Code:     code,
		Pos:      pos,
		Message:  message,
	})
}

// HasErrors indica se há ao menos um diagnóstico com severidade ERROR.
func (c *Collector) HasErrors() bool {
	return c.ErrorCount() > 0
}

// ErrorCount retorna a quantidade total de diagnósticos com severidade ERROR.
func (c *Collector) ErrorCount() int {
	count := 0
	for _, item := range c.items {
		if item.Severity == SeverityError {
			count++
		}
	}
	return count
}

// All retorna uma cópia defensiva de todos os diagnósticos coletados.
func (c *Collector) All() []Diagnostic {
	out := make([]Diagnostic, len(c.items))
	copy(out, c.items)
	return out
}
