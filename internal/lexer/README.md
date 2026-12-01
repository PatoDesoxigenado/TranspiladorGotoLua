# Analisador Léxico (*Lexer*) — `internal/lexer`

Documentação técnica da primeira fase do pipeline do **TranspiladorGotoLua**, implementada manualmente em Go puro (sem `go/scanner` ou `go/parser`).

---

## 1. Papel e Foco no Transpilador

O Analisador Léxico converte o código-fonte Go (`.go`) em um fluxo linear, imutável e tipado de **tokens** (`token.Token`), removendo espaços em branco e comentários irrelevantes, preservando localização exata (`Arquivo:Linha:Coluna`) e normalizando quebras de linha via **ASI** (*Automatic Semicolon Insertion*).

**Foco principal do módulo:**
1. **Independência total de bibliotecas prontas de parsing:** varredura caractere a caractere (`rune`) compatível com UTF-8.
2. **Previsibilidade para o Parser:** entregar delimitadores `;` explícitos (reais ou sintéticos) para simplificar a gramática da próxima fase.
3. **Resiliência (Recuperação de Erros):** acumular múltiplos erros léxicos no `diagnostics.Collector` em uma única passada, sem abortar no primeiro problema nem entrar em loop infinito.
4. **Observabilidade em tempo de execução:** registrar comportamento esperado, métricas e falhas com logs estruturados (`log/slog`).

---

## 2. Principais Pontos de Design

### 2.1. Varredura UTF-8 e Posicionamento Preciso
- Decodificação manual de `rune` via `unicode/utf8`, garantindo contagem correta de **linha** e **coluna em caracteres** (não em bytes) mesmo com acentuação em identificadores ou strings.
- Remoção transparente de BOM UTF-8 (`\uFEFF`) no início do arquivo e tratamento de quebras de linha Windows (`\r\n`) e Unix (`\n`).

### 2.2. Separação entre Palavras-chave e Tipos Pré-declarados
- Palavras reservadas do escopo (`package`, `import`, `var`, `const`, `type`, `struct`, `func`, `return`, `if`, `else`, `switch`, `case`, `default`, `for`, `range`, `break`, `continue`, `true`, `false`) são resolvidas em $O(1)$ por `token.LookupIdent`.
- Identificadores como `int`, `float64`, `string`, `bool`, `len`, `append` e `fmt` são emitidos como `IDENT`, mantendo fidelidade à especificação do Go e delegando a resolução de tipos/símbolos à Análise Semântica.

### 2.3. Inserção Automática de Ponto-e-Vírgula (ASI)
Em Go, quebras de linha encerram instruções automaticamente quando o último token antes de `\n`, `EOF` ou comentário de bloco multilinhas é um gatilho válido (`token.TokenType.TriggersASI()`):
- **Ativam ASI:** `IDENT`, `INT`, `FLOAT`, `STRING`, `TRUE`, `FALSE`, `break`, `continue`, `return`, `++`, `--`, `)`, `]`, `}`.
- **Não ativam ASI:** operadores binários (`+`, `=`, `:=`, `&&`, etc.), `,`, `.`, `(`, `[`, `{`.

Quando a regra é satisfeita, o lexer emite um token `SEMICOLON` (`;`) marcado com `Synthetic: true` — visível na coluna `ASI = auto` da CLI.

### 2.4. Lookahead e Literais
- Lookahead de 1 `rune` (`peekChar()`) para distinguir operadores simples e compostos (`=` vs `==`, `:` vs `:=`, `+` vs `++`, `-` vs `--`, `!` vs `!=`, `<` vs `<=`, `>` vs `>=`, `&&`, `||`).
- Suporte a inteiros (`42`), decimais (`3.14`, `.5`, `6.0`) e strings com escapes (`\n`, `\t`, `\r`, `\"`, `\\`).
- Comentários de linha (`// ...`) e de bloco (`/* ... */`), preservando a regra de ASI quando um comentário de bloco contém quebra de linha.

---

## 3. Recuperação de Erros e Códigos de Diagnóstico

Todos os erros léxicos são registrados no `diagnostics.Collector` com `Phase = LEXICAL`, `Severity = ERROR`, código padronizado e posição exata:

| Código | Constante | Cenário | Comportamento de Recuperação |
| :--- | :--- | :--- | :--- |
| `LEX001` | `ErrIllegalChar` | Caractere fora da gramática (ex.: `@`, `$`) | Emite `ILLEGAL` e avança para o próximo caractere. |
| `LEX002` | `ErrUnterminatedString` | String `"` aberta até `\n` ou `EOF` | Emite `ILLEGAL`, preserva `\n` para a linha seguinte. |
| `LEX003` | `ErrInvalidEscape` | Escape desconhecido dentro de string (ex.: `\q`) | Registra erro e continua lendo até o `"` de fechamento. |
| `LEX004` | `ErrUnterminatedComment` | Comentário `/*` sem `*/` antes do `EOF` | Emite `ILLEGAL` e encerra varredura no `EOF`. |
| `LEX005` | `ErrMalformedNumber` | Literal numérico inválido (ex.: `1.2.3`, `1..2`) | Consome a sequência numérica inválida, emite `ILLEGAL`. |
| `LEX006` | `ErrUnsupportedOperator` | `&` ou `\|` isolados (fora do escopo bitwise) | Sugere `&&` ou `\|\|`, emite `ILLEGAL` e avança. |

---

## 4. Monitoramento e Logs Estruturados (`observability`)

O lexer recebe um `*slog.Logger` configurável pela CLI (`internal/observability`) para monitorar tanto o **fluxo esperado** quanto **anomalias**, em formato `text` (terminal) ou `json` (pronto para coletores estilo OpenTelemetry):

- **`INFO` — Ciclo de vida e métricas:**
  - `lexical_analysis_started`: `phase`, `file`, `bytes`.
  - `lexical_analysis_completed`: `phase`, `file`, `token_count`, `asi_semicolons`, `error_count`, `lines`, `duration_ms`.
- **`DEBUG` — Rastreamento granular de comportamento esperado:**
  - `asi_semicolon_inserted`: registra linha e coluna de cada `;` sintético inserido.
  - `token_emitted`: registra `token_type`, `literal`, `line`, `column` e `synthetic` para cada token.
- **`WARN` — Anomalias e erros léxicos:**
  - `lexical_error_detected`: registra `code`, `line`, `column` e `message` no momento da ocorrência.
  - `lexical_analysis_completed_with_errors`: resumo final quando `error_count > 0`.

---

## 5. Como Executar e Testar

```bash
# Inspecionar tokens com logs padrão (INFO em texto)
go run ./cmd/gotolua testdata/exemplo.go

# Monitoramento detalhado em JSON (DEBUG)
go run ./cmd/gotolua -log-level=debug -log-format=json testdata/exemplo.go

# Rodar análise estática e suíte de testes com cobertura
go vet ./...
go test -v -cover ./internal/lexer/...
```
