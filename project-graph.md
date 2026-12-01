# Project Graph (v2.0)

> [!NOTE]
> Mapa estrutural e semântico para Obsidian e Otimização de Tokens do Antigravity.
> **Atualizado em**: 2026-12-01 11:11:33 | **Stack**: Go | **Arquivos Indexados**: 13
> **Legenda de Certeza**: `-->` Confirmada | `-.->` Inferida | `⚠️` Dependência Dinâmica/Desconhecida (exige validação no código).

## 1. Índice Estrutural (Visão Rápida)

- **Pontos de Entrada**: [[cmd/gotolua/main.go]], [[internal/token/token.go]], [[testdata/exemplo.go]]
- **⚠️ Zona Cega / Conexões Dinâmicas**: Nenhum padrão dinâmico detectado.

## 2. Grafo de Relacionamentos (Mermaid.js)

```mermaid
graph TD
    classDef default fill:#1e1e2e,stroke:#89b4fa,stroke-width:1px,color:#cdd6f4;
    classDef dynamic fill:#312229,stroke:#f9e2af,stroke-width:2px,color:#f9e2af;
    n_internal_diagnostics_diagnostic_go["[[internal/diagnostics/diagnostic.go]]"] --> n_internal_diagnostics_diagnostic_test_go["[[internal/diagnostics/diagnostic_test.go]]"]
    n_internal_diagnostics_diagnostic_test_go["[[internal/diagnostics/diagnostic_test.go]]"] --> n_internal_diagnostics_diagnostic_go["[[internal/diagnostics/diagnostic.go]]"]
    n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"] --> n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"]
    n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"] --> n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"]
    n_internal_observability_logger_go["[[internal/observability/logger.go]]"] --> n_internal_observability_logger_test_go["[[internal/observability/logger_test.go]]"]
    n_internal_observability_logger_test_go["[[internal/observability/logger_test.go]]"] --> n_internal_observability_logger_go["[[internal/observability/logger.go]]"]
```

## 3. Detalhamento por Nó (Wikilinks, Símbolos & Resumos)

### [[LICENSE]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[cmd/gotolua/main.go]]
- **Resumo (IA)**:
  - Ponto de entrada CLI com validação OWASP de arquivo .go, flags -lex, -log-level e -log-format.
  - Orquestra [[internal/observability/logger.go]], [[internal/diagnostics/diagnostic.go]] e [[internal/lexer/lexer.go]].
- **Símbolos principais**: `func main()`, `func run()`, `func readValidatedSource()`, `func printTokens()`, `func formatLiteral()`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[go.mod]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[internal/diagnostics/diagnostic.go]]
- **Resumo (IA)**:
  - Define Position, Phase, Severity, Diagnostic e Collector para todo o pipeline.
  - Recebe erros e avisos emitidos por [[internal/lexer/lexer.go]] e futuras fases.
  - Fornece Position reutilizada diretamente por [[internal/token/token.go]].
- **Símbolos principais**: `func String()`, `func String()`, `func NewCollector()`, `func Add()`, `func AddError()`, `func AddWarning()`, `func HasErrors()`, `func ErrorCount()`, `func All()`, `type Position`, `type Diagnostic`, `type Collector`
- **Dependências Confirmadas**: [[internal/diagnostics/diagnostic_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/diagnostics/diagnostic_test.go]]
- **Testes associados**: [[internal/diagnostics/diagnostic_test.go]]

### [[internal/diagnostics/diagnostic_test.go]]
- **Resumo (IA)**:
  - Valida formatação de posição, contagem de erros e cópia defensiva em [[internal/diagnostics/diagnostic.go]].
- **Símbolos principais**: `func TestPositionString()`, `func TestDiagnosticStringAndCollector()`
- **Dependências Confirmadas**: [[internal/diagnostics/diagnostic.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/diagnostics/diagnostic.go]]

### [[internal/lexer/README.md]]
- **Resumo (IA)**:
  - Documenta arquitetura, regras de ASI, códigos de erro e monitoramento por logs do [[internal/lexer/lexer.go]].
  - Referenciado na visão geral do repositório em [[README.md]].
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[internal/lexer/lexer.go]]
- **Resumo (IA)**:
  - Analisador léxico UTF-8 manual com suporte a ASI, comentários, strings, números e recuperação de erros.
  - Produz tokens de [[internal/token/token.go]] e registra erros em [[internal/diagnostics/diagnostic.go]].
  - Emite logs estruturados de ciclo de vida, tokens e falhas via [[internal/observability/logger.go]].
- **Símbolos principais**: `func New()`, `func Tokenize()`, `func NextToken()`, `func scanTwoCharOrSingleOperator()`, `func matchPair()`, `func singleToken()`, `func skipWhitespaceAndCheckASI()`, `func skipLineComment()`, `func handleBlockComment()`, `func readIdentifier()`, `func readNumber()`, `func consumeMalformedNumber()`
- **Dependências Confirmadas**: [[internal/lexer/lexer_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/lexer/lexer_test.go]]
- **Testes associados**: [[internal/lexer/lexer_test.go]]

### [[internal/lexer/lexer_test.go]]
- **Resumo (IA)**:
  - Suíte unitária e de integração para [[internal/lexer/lexer.go]] cobrindo ASI, BOM/CRLF, erros LEX001-LEX006 e logs JSON.
  - Executa validação ponta a ponta sobre o arquivo [[testdata/exemplo.go]].
- **Símbolos principais**: `func assertTokens()`, `func TestKeywordsIdentifiersAndLiterals()`, `func TestOperatorsAndDelimiters()`, `func TestASIRules()`, `func TestPositionsBOMAndCRLF()`, `func TestLexicalErrorsAndRecovery()`, `func TestStructuredLoggingMonitoring()`, `func TestExampleFixtureIntegration()`, `type expectedToken`
- **Dependências Confirmadas**: [[internal/lexer/lexer.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/lexer/lexer.go]]

### [[internal/observability/logger.go]]
- **Resumo (IA)**:
  - Configura logger estruturado baseado em log/slog nos formatos text e json.
  - Recebe nível e formato via CLI ([[cmd/gotolua/main.go]]) ou fornece NewNopLogger para testes.
  - Consumido por [[internal/lexer/lexer.go]] para monitorar eventos, métricas e falhas.
- **Símbolos principais**: `func ParseLevel()`, `func ParseFormat()`, `func NewLogger()`, `func NewNopLogger()`, `type Config`
- **Dependências Confirmadas**: [[internal/observability/logger_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/observability/logger_test.go]]
- **Testes associados**: [[internal/observability/logger_test.go]]

### [[internal/observability/logger_test.go]]
- **Resumo (IA)**:
  - Testa parsing de níveis/formatos e filtragem de logs em [[internal/observability/logger.go]].
  - Valida saída JSON e formato text em memória via bytes.Buffer.
- **Símbolos principais**: `func TestParseLevel()`, `func TestParseFormat()`, `func TestNewLoggerFormatsAndFiltering()`, `func TestNewNopLogger()`
- **Dependências Confirmadas**: [[internal/observability/logger.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/observability/logger.go]]

### [[internal/token/token.go]]
- **Resumo (IA)**:
  - Define TokenType, Token, tabela de keywords O(1) e TriggersASI() para Go.
  - Importa Position de [[internal/diagnostics/diagnostic.go]] sem duplicar tipos.
  - Base de saída produzida por [[internal/lexer/lexer.go]] e exibida em [[cmd/gotolua/main.go]].
- **Símbolos principais**: `func LookupIdent()`, `func TriggersASI()`, `type Token`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[testdata/exemplo.go]]
- **Resumo (IA)**:
  - Programa Go de referência alinhado ao escopo de [[README.md]] (structs, slices, funções e for range).
  - Utilizado como fixture de integração em [[internal/lexer/lexer_test.go]] e execuções da CLI.
- **Símbolos principais**: `func avaliar()`, `func main()`, `type Aluno`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta
