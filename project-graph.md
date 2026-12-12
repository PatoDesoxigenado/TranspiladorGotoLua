# Project Graph (v2.0)

> [!NOTE]
> Mapa estrutural e semântico para Obsidian e Otimização de Tokens do Antigravity.
> **Atualizado em**: 2026-12-11 21:41:13 | **Stack**: Go | **Arquivos Indexados**: 30
> **Legenda de Certeza**: `-->` Confirmada | `-.->` Inferida | `⚠️` Dependência Dinâmica/Desconhecida (exige validação no código).

## 1. Índice Estrutural (Visão Rápida)

- **Pontos de Entrada**: [[cmd/gotolua/main.go]], [[internal/ast/ast.go]], [[internal/codegen/codegen_test.go]], [[internal/codegen/flow_test.go]], [[internal/parser/parser_test.go]], [[internal/semantic/semantic_test.go]], [[internal/token/token.go]], [[testdata/exemplo.go]], [[testdata/transpilacao.go]]
- **⚠️ Zona Cega / Conexões Dinâmicas (1)**: [[internal/codegen/codegen_test.go]]

## 2. Grafo de Relacionamentos (Mermaid.js)

```mermaid
graph TD
    classDef default fill:#1e1e2e,stroke:#89b4fa,stroke-width:1px,color:#cdd6f4;
    classDef dynamic fill:#312229,stroke:#f9e2af,stroke-width:2px,color:#f9e2af;
    n_cmd_gotolua_main_go["[[cmd/gotolua/main.go]]"] --> n_cmd_gotolua_main_test_go["[[cmd/gotolua/main_test.go]]"]
    n_cmd_gotolua_main_test_go["[[cmd/gotolua/main_test.go]]"] --> n_cmd_gotolua_main_go["[[cmd/gotolua/main.go]]"]
    n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"] --> n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"]
    n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"] --> n_internal_codegen_float_go["[[internal/codegen/float.go]]"]
    n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"] --> n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"]
    n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"] --> n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"]
    n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"] --> n_internal_codegen_float_go["[[internal/codegen/float.go]]"]
    n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"] --> n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"]
    n_internal_codegen_float_go["[[internal/codegen/float.go]]"] --> n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"]
    n_internal_codegen_float_go["[[internal/codegen/float.go]]"] --> n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"]
    n_internal_codegen_float_go["[[internal/codegen/float.go]]"] --> n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"]
    n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"] --> n_internal_codegen_codegen_go["[[internal/codegen/codegen.go]]"]
    n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"] --> n_internal_codegen_codegen_test_go["[[internal/codegen/codegen_test.go]] ⚠️"]
    n_internal_codegen_flow_test_go["[[internal/codegen/flow_test.go]]"] --> n_internal_codegen_float_go["[[internal/codegen/float.go]]"]
    n_internal_diagnostics_diagnostic_go["[[internal/diagnostics/diagnostic.go]]"] --> n_internal_diagnostics_diagnostic_test_go["[[internal/diagnostics/diagnostic_test.go]]"]
    n_internal_diagnostics_diagnostic_test_go["[[internal/diagnostics/diagnostic_test.go]]"] --> n_internal_diagnostics_diagnostic_go["[[internal/diagnostics/diagnostic.go]]"]
    n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"] --> n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"]
    n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"] --> n_internal_lexer_scanner_reference_test_go["[[internal/lexer/scanner_reference_test.go]]"]
    n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"] --> n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"]
    n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"] --> n_internal_lexer_scanner_reference_test_go["[[internal/lexer/scanner_reference_test.go]]"]
    n_internal_lexer_scanner_reference_test_go["[[internal/lexer/scanner_reference_test.go]]"] --> n_internal_lexer_lexer_go["[[internal/lexer/lexer.go]]"]
    n_internal_lexer_scanner_reference_test_go["[[internal/lexer/scanner_reference_test.go]]"] --> n_internal_lexer_lexer_test_go["[[internal/lexer/lexer_test.go]]"]
    n_internal_observability_logger_go["[[internal/observability/logger.go]]"] --> n_internal_observability_logger_test_go["[[internal/observability/logger_test.go]]"]
    n_internal_observability_logger_test_go["[[internal/observability/logger_test.go]]"] --> n_internal_observability_logger_go["[[internal/observability/logger.go]]"]
    n_internal_parser_parser_go["[[internal/parser/parser.go]]"] --> n_internal_parser_parser_test_go["[[internal/parser/parser_test.go]]"]
    n_internal_parser_parser_test_go["[[internal/parser/parser_test.go]]"] --> n_internal_parser_parser_go["[[internal/parser/parser.go]]"]
    n_internal_semantic_operators_go["[[internal/semantic/operators.go]]"] --> n_internal_semantic_semantic_go["[[internal/semantic/semantic.go]]"]
    n_internal_semantic_operators_go["[[internal/semantic/operators.go]]"] --> n_internal_semantic_semantic_test_go["[[internal/semantic/semantic_test.go]]"]
    n_internal_semantic_semantic_go["[[internal/semantic/semantic.go]]"] --> n_internal_semantic_operators_go["[[internal/semantic/operators.go]]"]
    n_internal_semantic_semantic_go["[[internal/semantic/semantic.go]]"] --> n_internal_semantic_semantic_test_go["[[internal/semantic/semantic_test.go]]"]
    n_internal_semantic_semantic_test_go["[[internal/semantic/semantic_test.go]]"] --> n_internal_semantic_operators_go["[[internal/semantic/operators.go]]"]
    n_internal_semantic_semantic_test_go["[[internal/semantic/semantic_test.go]]"] --> n_internal_semantic_semantic_go["[[internal/semantic/semantic.go]]"]
    n_testdata_exemplo_go["[[testdata/exemplo.go]]"] --> n_testdata_transpilacao_go["[[testdata/transpilacao.go]]"]
    n_testdata_transpilacao_go["[[testdata/transpilacao.go]]"] --> n_testdata_exemplo_go["[[testdata/exemplo.go]]"]
    class n_internal_codegen_codegen_test_go dynamic;
```

## 3. Detalhamento por Nó (Wikilinks, Símbolos & Resumos)

### [[.github/workflows/ci.yml]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[AGENTS.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[DOCUMENTO_FINAL.md]]
- **Resumo (IA)**:
  - Documento final da 3ª avaliação com justificativa, tabela de tokens, gramática EBNF e estudo de caso Go -> Lua.
  - Destacado no topo de [[README.md]] e sincronizado com o código em [[internal/parser/parser.go]] e [[internal/codegen/codegen.go]].
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[DOCUMENTO_FINAL.pdf]]
- **Resumo (IA)**:
  - Versão em PDF do documento final gerada a partir de [[DOCUMENTO_FINAL.md]] em Times New Roman 12pt.
  - Referenciada no destaque inicial de [[README.md]] para entrega da 3ª avaliação.
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[LICENSE]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[cmd/gotolua/main.go]]
- **Resumo (IA)**:
  - Ponto de entrada CLI com validação de arquivo .go, flags -lex, -emit-lua, -log-level e -log-format.
  - Orquestra [[internal/lexer/lexer.go]], [[internal/parser/parser.go]] e [[internal/codegen/codegen.go]].
- **Símbolos principais**: `func main()`, `func run()`, `func transpile()`, `func readValidatedSource()`, `func printTokens()`, `func formatLiteral()`
- **Dependências Confirmadas**: [[cmd/gotolua/main_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[cmd/gotolua/main_test.go]]
- **Testes associados**: [[cmd/gotolua/main_test.go]]

### [[cmd/gotolua/main_test.go]]
- **Resumo (IA)**:
  - Testa modos da CLI, erros por fase e execução ponta a ponta Go vs Lua multiplataforma.
  - Valida [[cmd/gotolua/main.go]] usando [[testdata/transpilacao.go]].
- **Símbolos principais**: `func TestCLIModes()`, `func TestCLIInvalidLua()`, `func TestCLIEndToEnd()`, `func runCommand()`, `func expectDivideByZero()`, `func runProcess()`
- **Dependências Confirmadas**: [[cmd/gotolua/main.go]]
- **Quem usa (Confirmado) / Impacto**: [[cmd/gotolua/main.go]]

### [[go.mod]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[internal/ast/ast.go]]
- **Resumo (IA)**:
  - Define os nós tipados da AST (File, FuncDecl, Stmt, Expr, PrintlnStmt, ScanStmt) com posição de origem.
  - Construída por [[internal/parser/parser.go]] e consumida por [[internal/semantic/semantic.go]] e [[internal/codegen/codegen.go]].
- **Símbolos principais**: `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`, `func Pos()`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[internal/codegen/codegen.go]]
- **Resumo (IA)**:
  - Emite código Lua 5.3/5.4 seguro e indentado a partir de [[internal/ast/ast.go]] e [[internal/semantic/semantic.go]].
  - Inclui auxiliares sob demanda (_println, _idiv, _strcmp, _scan) e formatador IEEE 754 ([[internal/codegen/float.go]]).
- **Símbolos principais**: `func Generate()`, `func sanitizeIdent()`, `func emitFunction()`, `func newEmitScope()`, `func lookup()`, `func pad()`, `func withBlockScope()`, `func stmts()`, `func stmt()`, `func returnStmt()`, `func ifStmt()`, `func forStmt()`
- **Dependências Confirmadas**: [[internal/codegen/codegen_test.go]], [[internal/codegen/float.go]], [[internal/codegen/flow_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/codegen/codegen_test.go]], [[internal/codegen/float.go]], [[internal/codegen/flow_test.go]]
- **Testes associados**: [[internal/codegen/codegen_test.go]], [[internal/codegen/flow_test.go]]

### [[internal/codegen/codegen_test.go]] ⚠️ *(contém conexões dinâmicas/ocultas)*
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func main()`, `func generate()`, `func TestGenerate()`, `func TestGenerateRejectsInvalidInput()`, `func TestGenerateTypedValues()`, `func main()`, `func main()`, `func TestGenerateConditionalsAndBlocks()`, `func main()`, `func TestLuaMatchesGo()`, `func TestFloatPrintMatchesGo()`, `func main()`
- **Dependências Confirmadas**: [[internal/codegen/codegen.go]], [[internal/codegen/float.go]], [[internal/codegen/flow_test.go]]
- **⚠️ Dependências Desconhecidas / Dinâmicas**: chamada de processo externo (`exec.Command`)
- **Quem usa (Confirmado) / Impacto**: [[internal/codegen/codegen.go]], [[internal/codegen/float.go]], [[internal/codegen/flow_test.go]]

### [[internal/codegen/float.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Dependências Confirmadas**: [[internal/codegen/codegen.go]], [[internal/codegen/codegen_test.go]], [[internal/codegen/flow_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/codegen/codegen.go]], [[internal/codegen/codegen_test.go]], [[internal/codegen/flow_test.go]]
- **Testes associados**: [[internal/codegen/codegen_test.go]], [[internal/codegen/flow_test.go]]

### [[internal/codegen/flow_test.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func main()`, `func fatorial()`, `func fib()`, `func par()`, `func impar()`, `func soma()`, `func escala()`, `func saudacao()`, `func contar()`, `func local()`, `func main()`, `func TestGenerateLoops()`
- **Dependências Confirmadas**: [[internal/codegen/codegen.go]], [[internal/codegen/codegen_test.go]], [[internal/codegen/float.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/codegen/codegen.go]], [[internal/codegen/codegen_test.go]], [[internal/codegen/float.go]]

### [[internal/diagnostics/diagnostic.go]]
- **Resumo (IA)**:
  - Define Position, Phase, Severity, Diagnostic e Collector para todo o pipeline.
  - Recebe erros e avisos emitidos por [[internal/lexer/lexer.go]], [[internal/parser/parser.go]] e [[internal/semantic/semantic.go]].
  - Fornece Position reutilizada diretamente por [[internal/token/token.go]] e [[internal/ast/ast.go]].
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
- **Dependências Confirmadas**: [[internal/lexer/lexer_test.go]], [[internal/lexer/scanner_reference_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/lexer/lexer_test.go]], [[internal/lexer/scanner_reference_test.go]]
- **Testes associados**: [[internal/lexer/lexer_test.go]], [[internal/lexer/scanner_reference_test.go]]

### [[internal/lexer/lexer_test.go]]
- **Resumo (IA)**:
  - Suíte unitária e de integração para [[internal/lexer/lexer.go]] cobrindo ASI, BOM/CRLF, erros LEX001-LEX006 e logs JSON.
  - Executa validação ponta a ponta sobre o arquivo [[testdata/exemplo.go]].
- **Símbolos principais**: `func assertTokens()`, `func TestKeywordsIdentifiersAndLiterals()`, `func TestOperatorsAndDelimiters()`, `func TestASIRules()`, `func TestPositionsBOMAndCRLF()`, `func TestLexicalErrorsAndRecovery()`, `func TestStructuredLoggingMonitoring()`, `func TestExampleFixtureIntegration()`, `type expectedToken`
- **Dependências Confirmadas**: [[internal/lexer/lexer.go]], [[internal/lexer/scanner_reference_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/lexer/lexer.go]], [[internal/lexer/scanner_reference_test.go]]

### [[internal/lexer/scanner_reference_test.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func TestGoScannerReference()`
- **Dependências Confirmadas**: [[internal/lexer/lexer.go]], [[internal/lexer/lexer_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/lexer/lexer.go]], [[internal/lexer/lexer_test.go]]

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

### [[internal/parser/parser.go]]
- **Resumo (IA)**:
  - Implementa analisador sintático descendente recursivo com precedence climbing para o subconjunto Go.
  - Consome tokens com ASI de [[internal/lexer/lexer.go]] e constrói a AST de [[internal/ast/ast.go]].
  - Suporta declarações, blocos, if/else, laços for, funções tipadas, fmt.Println e fmt.Scan/fmt.Scanln.
- **Símbolos principais**: `func Parse()`, `func current()`, `func peek()`, `func take()`, `func accept()`, `func expect()`, `func expectLiteral()`, `func unexpected()`, `func file()`, `func funcDecl()`, `func paramList()`, `func block()`
- **Dependências Confirmadas**: [[internal/parser/parser_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/parser/parser_test.go]]
- **Testes associados**: [[internal/parser/parser_test.go]]

### [[internal/parser/parser_test.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func TestProgramAndSemicolons()`, `func TestExpressionGrouping()`, `func TestRejectsUnsupportedOrMalformedSyntax()`, `func TestIncDecStatements()`, `func TestConstAndAssignment()`, `func TestTypedVarAndLiterals()`, `func TestBlocksAndConditionals()`, `func main()`, `func TestForLoopsAndBranches()`, `func main()`, `func TestFunctionsReturnsAndCalls()`, `func somar()`
- **Dependências Confirmadas**: [[internal/parser/parser.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/parser/parser.go]]

### [[internal/semantic/operators.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func isNumeric()`, `func rat()`, `func convertOperand()`, `func unary()`, `func binary()`, `func integerOp()`, `func checkNumeric()`, `func compareConstants()`
- **Dependências Confirmadas**: [[internal/semantic/semantic.go]], [[internal/semantic/semantic_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/semantic/semantic.go]], [[internal/semantic/semantic_test.go]]
- **Testes associados**: [[internal/semantic/semantic_test.go]]

### [[internal/semantic/semantic.go]]
- **Resumo (IA)**:
  - Valida escopos aninhados, funções antecipadas/recursivas, tipos, constantes de 512 bits e comandos de fluxo/E/S.
  - Recebe *ast.File de [[internal/ast/ast.go]] e gera Analysis consumida por [[internal/codegen/codegen.go]].
- **Símbolos principais**: `func newScope()`, `func lookupLocal()`, `func lookup()`, `func define()`, `func defineFunc()`, `func Check()`, `func Analyze()`, `func error()`, `func registerFunctions()`, `func checkFunc()`, `func isTerminatingList()`, `func isTerminating()`
- **Dependências Confirmadas**: [[internal/semantic/operators.go]], [[internal/semantic/semantic_test.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/semantic/operators.go]], [[internal/semantic/semantic_test.go]]
- **Testes associados**: [[internal/semantic/semantic_test.go]]

### [[internal/semantic/semantic_test.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func TestCheckAgainstGoTypes()`, `func TestCheckSuppressesDependentErrors()`, `func TestUnusedImportAgainstGoTypes()`, `func TestFunctionsAndRecursionAgainstGoTypes()`, `func main()`, `func aviso()`, `func fatorial()`, `func media()`, `func par()`, `func impar()`, `func saudar()`, `func infinito()`
- **Dependências Confirmadas**: [[internal/semantic/operators.go]], [[internal/semantic/semantic.go]]
- **Quem usa (Confirmado) / Impacto**: [[internal/semantic/operators.go]], [[internal/semantic/semantic.go]]

### [[internal/token/token.go]]
- **Resumo (IA)**:
  - Define TokenType, Token, tabela de keywords O(1) e TriggersASI() para Go.
  - Importa Position de [[internal/diagnostics/diagnostic.go]] sem duplicar tipos.
  - Base de saída produzida por [[internal/lexer/lexer.go]] e consumida por [[internal/parser/parser.go]].
- **Símbolos principais**: `func LookupIdent()`, `func TriggersASI()`, `type Token`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[testdata/exemplo.go]]
- **Resumo (IA)**:
  - Programa Go de referência para o lexer alinhado ao escopo planejado de [[README.md]] (structs, slices e for range).
  - Utilizado como fixture de integração em [[internal/lexer/lexer_test.go]].
- **Símbolos principais**: `func avaliar()`, `func main()`, `type Aluno`
- **Dependências Confirmadas**: [[testdata/transpilacao.go]]
- **Quem usa (Confirmado) / Impacto**: [[testdata/transpilacao.go]]

### [[testdata/transpilacao.go]]
- **Resumo (IA)**:
  - Fixture principal de transpilação ponta a ponta cobrindo variáveis, constantes, blocos, laços e funções.
  - Consumido por [[cmd/gotolua/main_test.go]] e instruções de uso em [[README.md]].
- **Símbolos principais**: `func main()`, `func fatorial()`, `func fib()`, `func par()`, `func impar()`, `func soma2()`, `func escala()`, `func repetir()`, `func contar()`
- **Dependências Confirmadas**: [[testdata/exemplo.go]]
- **Quem usa (Confirmado) / Impacto**: [[testdata/exemplo.go]]
