# PROJETO FINAL COMPILADORES (CIÊNCIA DA COMPUTAÇÃO) — 3ª AVALIAÇÃO (2026.2)

**TranspiladorGotoLua**

**Repositório:** https://github.com/PatoDesoxigenado/TranspiladorGotoLua

**Discentes:**
- Ana Kelry Fernandes Cabral Do Nascimento
- Thafine Jennifer Viana Siqueira
- Jean Vitor Dantas de Lucena
- Luiz Fernando Santos Teixeira
- Alerrandro de Moura Martins

---

## 1. Introdução e Justificativa

A transpilação consiste em converter programas expressos em uma linguagem de alto nível de origem para uma linguagem de alto nível de destino, preservando a semântica operacional do programa original. Diferentemente de compiladores que emitem código de máquina, transpiladores permitem combinar as garantias estáticas e a ergonomia de uma linguagem moderna com a portabilidade e o ecossistema de execução de outra plataforma.

### 1.1. Linguagem de Origem e Linguagem de Destino

- **Linguagem de Origem — Go (estaticamente tipado):** programas estruturados em um arquivo `package main`, com importação opcional de `"fmt"`, declarações de funções de nível de pacote (incluindo `func main()`), variáveis e constantes escalares (`int` de 64 bits, `float64` IEEE 754 de 64 bits, `bool` e `string`), expressões aritméticas, relacionais e lógicas, blocos `{ ... }` com escopo léxico, condicionais `if` / `else if` / `else`, laços `for` (clássico, condicional e infinito) com `break` e `continue`, comando `return`, chamadas de função como instrução ou expressão, entrada padrão via `fmt.Scan`/`fmt.Scanln(&variavel, ...)` e saída padrão via `fmt.Println`.
- **Linguagem de Destino — Lua 5.3 / 5.4:** código Lua autossuficiente, legível e executável diretamente em interpretadores com inteiros nativos de 64 bits e ponto flutuante IEEE 754 de 64 bits, preservando o comportamento semântico do Go por meio de auxiliares mínimos emitidos sob demanda.

### 1.2. Justificativa e Relevância

Do ponto de vista prático, Lua é uma das linguagens de *scripting* embarcado mais presentes na indústria, sendo adotada em motores de jogos (Roblox/Luau, Defold), editores extensíveis (Neovim), servidores e *gateways* web de alto desempenho (NGINX/OpenResty, Kong), bancos de dados em memória (Redis) e dispositivos embarcados com restrição de recursos. Contudo, por possuir tipagem dinâmica e escopo global por padrão, erros de tipo, aridade de função, variáveis não declaradas ou mutações indevidas em Lua frequentemente só se manifestam em tempo de execução. Um transpilador de Go para Lua permite desenvolver a lógica com verificação estática rigorosa antes da execução — detectando incompatibilidades de tipos, redeclarações, constantes alteradas, caminhos sem retorno e variáveis não utilizadas, e distribuir o resultado como um script leve executável sobre qualquer máquina virtual.

Do ponto de vista acadêmico, traduzir uma linguagem estaticamente tipada e compilada para uma linguagem dinamicamente tipada e interpretada exige percorrer integralmente todas as fases clássicas de compilação e solucionar divergências semânticas reais entre os dois paradigmas, conforme sintetizado na Tabela 1.

**Tabela 1.** Principais desafios semânticos na tradução Go → Lua e estratégias adotadas.

| Aspecto | Go (Origem) | Lua 5.3/5.4 (Destino) | Estratégia no Transpilador |
| :--- | :--- | :--- | :--- |
| **Tipagem e inferência** | Estática e forte (`var`, `:=`) | Dinâmica | Checagem de tipos, inferência e constantes (512 bits) na fase semântica antes da geração. |
| **Operador `+`** | Soma numérica ou concatenação de strings | `+` (soma) e `..` (concatenação) | O gerador seleciona `+` ou `..` com base nos tipos resolvidos na análise semântica. |
| **Divisão inteira (`/`, `%`)** | Quociente truncado para zero; resto com sinal do dividendo | `//` arredonda para $-\infty$; `%` usa sinal do divisor | Emissão sob demanda de `_idiv(a, b, remainder)` ajustando quociente e resto. |
| **Operadores lógicos e relacionais** | `!=`, `&&`, `\|\|`, `!` | `~=`, `and`, `or`, `not` | Mapeamento direto preservando curto-circuito; strings usam `_strcmp` por bytes. |
| **Valor zero (*Zero Value*)** | `var x int` inicia com `0` (`""`, `false`, `0.0`) | Variável não inicializada é `nil` | Inicialização explícita com o valor zero correspondente ao tipo declarado. |
| **Escopo léxico e recursão** | Sombreamento (*shadowing*) em blocos `{ ... }` | Variáveis locais por bloco | Cada invocação cria `local _locals = {}` com slots numerados por escopo, evitando colisões e isolando chamadas recursivas. |
| **Comando `continue`** | Nativo em laços `for` | Inexistente nativamente | Emissão de `goto __continue_N` com rótulo `::__continue_N::` posicionado antes do *post*. |
| **Recursão direta e mútua** | Funções visíveis em todo o pacote | Funções locais exigem declaração prévia | Pré-declaração no topo do módulo (`local _fn_1_..., _main`) antes da atribuição dos corpos. |
| **Entrada padrão (`fmt.Scan` / `fmt.Scanln`)** | Leitura por endereço (`&x`) separada por espaços, com conversão tipada | `io.read` sem separação/conversão automática para os tipos do Go | Auxiliar `_scan` sobre `io.read(1)` emitido sob demanda com *lookahead* de 1 caractere, preservando `\n` entre chamadas e validando `int`, `float64`, `bool` e `string`. |
| **Saída padrão (`fmt.Println`)** | Espaço simples e formatação exata de `float64` (`NaN`, `+Inf`, `-0`) | `print` separa por `\t` e usa formato próprio | Auxiliares `_println` (`io.write`) e formatador IEEE 754 (`float.go`) emitidos sob demanda. |

---

## 2. Arquitetura do Pipeline de Compilação

O transpilador foi projetado com arquitetura modular em Go puro (módulo `TranspiladorGotoLua`, versão `go 1.27.1`, sem dependências externas), separando cada estágio do compilador em pacotes internos sob `internal/` e orquestrando a execução pela interface de linha de comando em `cmd/gotolua/main.go`.

- **Análise Léxica (`internal/lexer` e `internal/token`):** realiza a varredura manual caractere a caractere em UTF-8 (`unicode/utf8`), contando linha e coluna em *runes*, removendo BOM UTF-8 (`\uFEFF`), normalizando quebras de linha (`\r\n` e `\n`), aplicando a Inserção Automática de Ponto-e-Vírgula (ASI) do Go, acumulando múltiplos erros léxicos com recuperação e emitindo telemetria estruturada via `log/slog`.
- **Análise Sintática (`internal/parser` e `internal/ast`):** implementa um analisador descendente recursivo com *lookahead* de 1 token (`peek()`) e algoritmo *precedence climbing* para expressões binárias, construindo a Árvore Sintática Abstrata (`*ast.File`) com nós tipados para declarações, instruções e expressões.
- **Análise Semântica (`internal/semantic`):** percorre a AST com tabela de símbolos hierárquica (`scope` pai/filho), registra previamente todas as assinaturas de funções no escopo de pacote (habilitando chamadas antecipadas e recursão mútua), valida tipos e constantes sem tipo com precisão arbitrária (`math/big`, até 512 bits), verifica condições booleanas, uso válido de `break`/`continue`, retorno obrigatório em todos os caminhos (*terminating statements*), alvos válidos em `fmt.Scan`/`fmt.Scanln`, além de detectar importações e variáveis não utilizadas.
- **Geração de Código (`internal/codegen`):** consome a AST validada e o resultado `semantic.Analysis` para emitir código Lua 5.3/5.4 indentado e seguro (sanitizando nomes para evitar colisões com palavras reservadas de Lua) e incluindo apenas os auxiliares de runtime efetivamente utilizados (`_println`, `_println_value`, `_idiv`, `_strcmp` e `_scan`).
- **Diagnósticos e Observabilidade (`internal/diagnostics` e `internal/observability`):** centralizam a reportagem de erros com fase (`LEXICAL`, `SYNTACTIC`, `SEMANTIC`), código padronizado, arquivo, linha e coluna no `stderr`, além de logs configuráveis em formato `text` ou `json`.

---

## 3. Análise Léxica e Tokens Suportados

O analisador léxico (`internal/lexer/lexer.go`) é escrito integralmente à mão, sem recorrer a `go/scanner` no código de produção. Os tipos de tokens são especificados em `internal/token/token.go` e distribuídos em cinco categorias: controle, identificadores/literais de dados, operadores, delimitadores/símbolos e palavras reservadas.

### 3.1. Tokens de Controle, Identificadores e Literais de Dados

**Tabela 2.** Tokens de controle, identificadores e literais dos tipos de dados suportados.

| Token | Padrão Léxico | Exemplos | Semântica Léxica e Restrições |
| :--- | :--- | :--- | :--- |
| `ILLEGAL` | Caractere ou literal inválido | `@`, `$`, `1.2.3` | Registra erro no `Collector` e continua a varredura (recuperação de erros). |
| `EOF` | Fim do fluxo de entrada | `<EOF>` | Marca o término do arquivo após eventual inserção de `;` por ASI. |
| `IDENT` | `('_' \| Letra) ('_' \| Letra \| Dígito)*` (Unicode) | `x`, `soma2`, `ação`, `_`, `int`, `float64`, `fmt` | Identificadores UTF-8. Tipos pré-declarados (`int`, `float64`, `string`, `bool`) permanecem `IDENT`, conforme especificação do Go. |
| `INT` | `[0-9]+` | `0`, `42`, `010`, `9223372036854775807` | Inteiros decimais e octais tradicionais (prefixo `0`). Sem `0x`/`0b`/`0o` ou separador `_`. |
| `FLOAT` | `[0-9]+ '.' [0-9]*` ou `'.' [0-9]+` | `3.14`, `6.0`, `.5`, `10.` | Literais decimais em ponto flutuante (sem expoente `e`/`E`). |
| `STRING` | `" ... "` (mesma linha) | `"olá"`, `"a\nb"`, `"\"x\"\\"` | Escapes aceitos: `\n`, `\t`, `\r`, `\"` e `\\`. Não há *raw strings* nem literais de runa. |
| `TRUE`, `FALSE` | `true`, `false` | `true`, `false` | Literais booleanos reconhecidos em tempo $O(1)$ via tabela `keywords`. |

### 3.2. Operadores e Delimitadores (Símbolos)

**Tabela 3.** Operadores (19 tokens) e delimitadores/símbolos (10 tokens) reconhecidos pelo lexer.

| Categoria | Tokens | Lexemas |
| :--- | :--- | :--- |
| **Atribuição e definição** | `ASSIGN`, `DEFINE` | `=`, `:=` |
| **Aritméticos** | `PLUS`, `MINUS`, `ASTERISK`, `SLASH`, `PERCENT` | `+`, `-`, `*`, `/`, `%` |
| **Incremento e decremento** | `INC`, `DEC` | `++`, `--` |
| **Relacionais** | `EQ`, `NEQ`, `LT`, `LTE`, `GT`, `GTE` | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| **Lógicos** | `AND`, `OR`, `NOT` | `&&`, `\|\|`, `!` |
| **Endereço (entrada padrão)** | `AMP` | `&` (usado em `fmt.Scan(&x)` / `fmt.Scanln(&x)`) |
| **Delimitadores ativos** | `LPAREN`, `RPAREN`, `LBRACE`, `RBRACE`, `COMMA`, `DOT`, `SEMICOLON` | `(`, `)`, `{`, `}`, `,`, `.`, `;` |
| **Símbolos reservados no lexer** | `LBRACKET`, `RBRACKET`, `COLON` | `[`, `]`, `:` *(reservados para slices, structs e switch)* |

### 3.3. Palavras Reservadas, Comentários, ASI e Diagnósticos Léxicos

**Tabela 4.** Palavras reservadas reconhecidas em $O(1)$ por `token.LookupIdent`.

| Status no Pipeline | Quantidade | Tokens / Palavras Reservadas |
| :--- | :--- | :--- |
| **Ativas em todo o pipeline** (Lexer → Parser → Semântica → Lua) | 11 palavras-chave + 2 booleanos | `package`, `import`, `var`, `const`, `func`, `return`, `if`, `else`, `for`, `break`, `continue`, `true`, `false` |
| **Reconhecidas no Lexer** (reservadas para extensões futuras) | 6 palavras-chave | `type`, `struct`, `switch`, `case`, `default`, `range` |

O lexer ignora espaços em branco (`' '`, `\t`, `\r`) e comentários de linha (`// ...`) ou de bloco (`/* ... */`). Seguindo a especificação do Go, implementa ASI (*Automatic Semicolon Insertion*): sempre que ocorre uma quebra de linha (`\n`), `EOF` ou comentário de bloco multilinhas imediatamente após um token que ativa ASI (`IDENT`, `INT`, `FLOAT`, `STRING`, `TRUE`, `FALSE`, `BREAK`, `CONTINUE`, `RETURN`, `INC`, `DEC`, `RPAREN`, `RBRACKET` ou `RBRACE`), o lexer insere um token `SEMICOLON` sintético (`Synthetic: true`). Em caso de anomalias, seis códigos padronizados são emitidos sem interromper a varredura: `LEX001` (caractere ilegal), `LEX002` (string não terminada), `LEX003` (escape inválido), `LEX004` (comentário de bloco não fechado), `LEX005` (literal numérico malformado) e `LEX006` (operador `|` isolado).

---

## 4. Análise Sintática e Gramática Utilizada

O analisador sintático (`internal/parser/parser.go`) utiliza uma abordagem descendente recursiva pura, na qual cada não-terminal principal corresponde diretamente a uma função em Go (`file`, `funcDecl`, `paramList`, `block`, `ifStmt`, `forStmt`, `statement`, `simpleStmt`, `expression`, `unary`, `primary`). A desambiguação entre instruções simples no cabeçalho do `for`, atribuições, declarações curtas, incrementos/decrementos e chamadas de função utiliza *lookahead* de um token (`peek()`). Para expressões binárias, o parser aplica o método de *precedence climbing* (`expression(minPrecedence)`), garantindo associatividade à esquerda e precedência fiel à linguagem Go sem necessidade de múltiplos níveis redundantes de chamadas recursivas.

**Listagem 1** — Gramática EBNF implementada em `internal/parser/parser.go` (onde `";"` inclui ASI).

```ebnf
File       = "package" "main" ";"
             [ "import" "\"fmt\"" ";" ]
             { ";" } FuncDecl { ( ";" { ";" } FuncDecl ) } [ ";" { ";" } ] EOF ;

FuncDecl   = "func" IDENT ParamList [ IDENT ] Block ;
ParamList  = "(" [ ParamGroup { "," ParamGroup } ] ")" ;
ParamGroup = IDENT { "," IDENT } IDENT ;

Block      = "{" { ";" | Statement ( ";" | & "}" ) } "}" ;

Statement  = Block
           | IfStmt
           | ForStmt
           | BranchStmt
           | ReturnStmt
           | ConstDecl
           | VarDecl
           | SimpleStmt ;

IfStmt     = "if" Expr Block [ "else" ( IfStmt | Block ) ] ;

ForStmt    = "for" Block
           | "for" Expr Block
           | "for" [ InitSimpleStmt ] ";" [ Expr ] ";" [ PostSimpleStmt ] Block ;

InitSimpleStmt = SimpleStmt ;               (* permite ":=" *)
PostSimpleStmt = SimpleStmtNoShortDecl ;    (* não permite ":=" *)

BranchStmt = "break" | "continue" ;
ReturnStmt = "return" [ Expr ] ;

ConstDecl  = "const" IDENT [ IDENT ] "=" Expr ;
VarDecl    = "var" IDENT IDENT [ "=" Expr ]
           | "var" IDENT "=" Expr ;

SimpleStmt = CallStmt | IncDecStmt | ShortDecl | AssignStmt | PrintlnStmt | ScanStmt ;
SimpleStmtNoShortDecl
           = CallStmt | IncDecStmt | AssignStmt | PrintlnStmt | ScanStmt ;

CallStmt    = IDENT "(" [ CallArgs ] ")" ;
PrintlnStmt = "fmt" "." "Println" "(" [ CallArgs ] ")" ;
ScanStmt    = "fmt" "." ( "Scan" | "Scanln" ) "(" [ ScanArgs ] ")" ;
IncDecStmt  = IDENT ( "++" | "--" ) ;
ShortDecl   = IdentList ":=" ExprList ;
AssignStmt  = IdentList "=" ExprList ;

IdentList  = IDENT { "," IDENT } ;
ExprList   = Expr { "," Expr } ;
CallArgs   = Expr { "," Expr } ;
ScanArgs   = "&" IDENT { "," "&" IDENT } ;

(* Expressões — Precedence Climbing com associatividade à esquerda *)
Expr           = LogicalOr ;
LogicalOr      = LogicalAnd { "||" LogicalAnd } ;
LogicalAnd     = Comparison { "&&" Comparison } ;
Comparison     = Additive { ( "==" | "!=" | "<" | "<=" | ">" | ">=" ) Additive } ;
Additive       = Multiplicative { ( "+" | "-" ) Multiplicative } ;
Multiplicative = Unary { ( "*" | "/" | "%" ) Unary } ;
Unary          = ( "!" | "+" | "-" ) Unary | Primary ;
Primary        = IDENT "(" [ CallArgs ] ")"
               | IDENT | INT | FLOAT | "true" | "false" | STRING
               | "(" Expr ")" ;
```

**Tabela 5.** Hierarquia de precedência e associatividade de operadores nas expressões.

| Nível | Classe | Operadores | Associatividade |
| :--- | :--- | :--- | :--- |
| **6 (maior)** | Unários | `!`, `+`, `-` | À direita (`unary()`) |
| **5** | Multiplicativos | `*`, `/`, `%` | À esquerda |
| **4** | Aditivos | `+`, `-` | À esquerda |
| **3** | Relacionais | `==`, `!=`, `<`, `<=`, `>`, `>=` | À esquerda |
| **2** | Conjunção lógica | `&&` | À esquerda (curto-circuito) |
| **1 (menor)** | Disjunção lógica | `\|\|` | À esquerda (curto-circuito) |

---

## 5. Atendimento aos Requisitos Mínimos do Transpilador

A Tabela 6 confronta cada comando mínimo exigido na especificação da 3ª avaliação com o estado atual da implementação verificada no ramo `main` do repositório.

**Tabela 6.** Matriz de conformidade entre os requisitos do projeto final e a implementação atual.

| Requisito do Enunciado | Status | Recursos Implementados no TranspiladorGotoLua |
| :--- | :--- | :--- |
| **Declaração e atribuição de variáveis** | Atendido | `var x T`, `var x T = expr`, `var x = expr`, `const c [T] = expr`, declaração curta `a, b := 1, 2`, atribuição simples e múltipla `a, b = b, a`, `x++`/`x--` como instrução e valores zero automáticos. |
| **Entrada e saída padrão** | Atendido | **Saída padrão:** `fmt.Println(...)` implementada para `int`, `float64`, `bool` e `string` via `io.write`. **Entrada padrão:** `fmt.Scan(&x, ...)` e `fmt.Scanln(&x, ...)` implementadas para `int`, `float64`, `bool` e `string` via auxiliar `_scan` sobre `io.read(1)`. |
| **Expressões aritméticas (4 operações)** | Atendido | `+`, `-`, `*`, `/` (além de `%` inteiro e sinais unários `+`, `-`), parênteses e precedência padrão. |
| **Expressões lógicas (E, OU, NÃO)** | Atendido | `&&` (`and`), `\|\|` (`or`) e `!` (`not`), com validação estrita de operandos `bool` e curto-circuito. |
| **Comando condicional** | Atendido | `if`, `else if` e `else` com condições estritamente `bool`, além de blocos `{ ... }` com escopo léxico e sombreamento. |
| **Comando de repetição** | Atendido | `for` clássico (`for init; cond; post {}`), condicional (`for cond {}`) e infinito (`for {}`), com `break` e `continue` (executando `post`). |
| **Declaração e chamada de função com parâmetros** | Atendido | Funções tipadas de pacote com parâmetros posicionais (incluindo agrupados `a, b int`), retorno vazio ou escalar único, chamadas como instrução/expressão, chamadas antecipadas e recursão direta e mútua. |

---

## 6. Estudo de Caso: Transpilação Ponta a Ponta (Go → Lua)

Para demonstrar o funcionamento integrado de todas as fases do compilador, a Listagem 2 apresenta um programa Go completo envolvendo declaração explícita com valor zero, laço `for` clássico com `continue`, função auxiliar com parâmetros agrupados, recursão direta (fatorial), expressão lógica combinando `&&`, `||` e `!`, condicional `if`/`else` e saída padrão via `fmt.Println`. A Listagem 3 reproduz exatamente o código Lua 5.3/5.4 emitido pelo comando `go run ./cmd/gotolua -emit-lua`.

**Listagem 2** — Programa de entrada em Go.

```go
package main

import "fmt"

func fatorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * fatorial(n-1)
}

func somar(a, b int) int {
	return a + b
}

func main() {
	var total int
	for i := 1; i <= 5; i++ {
		if i == 3 {
			continue
		}
		total = somar(total, i)
	}
	falha := false
	valido := (total > 10 && !falha) || (total == 0)
	if valido {
		fmt.Println("total:", total, "5! =", fatorial(5))
	} else {
		fmt.Println("invalido")
	}
}
```

**Listagem 3** — Código Lua 5.3/5.4 efetivamente gerado pelo TranspiladorGotoLua.

```lua
local _println_value = tostring
local function _println(...)
  for i = 1, select("#", ...) do
    if i > 1 then io.write(" ") end
    io.write(_println_value((select(i, ...))))
  end
  io.write("\n")
end
local _fn_1_fatorial, _fn_2_somar, _main
_fn_1_fatorial = function(_arg_1)
  local _locals = {}
  _locals[1] = _arg_1
  if (_locals[1] <= 1) then
    return 1
  end
  return (_locals[1] * _fn_1_fatorial((_locals[1] - 1)))
end
_fn_2_somar = function(_arg_1, _arg_2)
  local _locals = {}
  _locals[1] = _arg_1
  _locals[2] = _arg_2
  return (_locals[1] + _locals[2])
end
_main = function()
  local _locals = {}
  _locals[1] = 0
  do
    _locals[2] = 1
    while (_locals[2] <= 5) do
      do
        if (_locals[2] == 3) then
          goto __continue_1
        end
        do
          local _rhs = {}
          _rhs[1] = _fn_2_somar(_locals[1], _locals[2])
          _locals[1] = _rhs[1]
        end
      end
      ::__continue_1::
      _locals[2] = _locals[2] + 1
    end
  end
  _locals[3] = false
  _locals[4] = ((((_locals[1] > 10) and (not _locals[3]))) or ((_locals[1] == 0)))
  if _locals[4] then
    _println("total:", _locals[1], "5! =", _fn_1_fatorial(5))
  else
    _println("invalido")
  end
end
_main()
```

Ao executar o arquivo Go original com `go run` e o arquivo gerado com `lua5.3` ou `lua5.4`, ambos produzem saída rigorosamente idêntica na saída padrão: `total: 12 5! = 120`. Observa-se na Listagem 3 o isolamento de cada quadro de chamada por meio de `local _locals = {}`, a pré-declaração de funções locais no topo do módulo, a inicialização explícita do valor zero `_locals[1] = 0`, o posicionamento do rótulo `::__continue_1::` imediatamente antes do incremento `_locals[2] = _locals[2] + 1` e o mapeamento direto dos operadores lógicos para `and`, `or` e `not`.

---

## 7. Validação e Estratégia de Testes

A confiabilidade do transpilador é garantida por uma suíte automatizada executada via `go test`, combinando testes unitários por fase com testes diferenciais frente às ferramentas oficiais do Go e aos interpretadores Lua:

- **Validação Diferencial do Lexer (`internal/lexer/scanner_reference_test.go` e `lexer_test.go`):** confronta a sequência de tokens, literais, posições e pontos-e-vírgulas inseridos por ASI produzidos pelo lexer manual contra o scanner oficial `go/scanner` da biblioteca padrão.
- **Testes do Parser (`internal/parser/parser_test.go`):** validam precedência de operadores, ASI, blocos, `if`/`else if`/`else`, os três formatos de `for`, `break`/`continue`, declarações de funções com parâmetros agrupados, chamadas, instruções `fmt.Scan`/`fmt.Scanln` e rejeição de entradas sintaticamente malformadas.
- **Validação Diferencial Semântica (`internal/semantic/semantic_test.go`):** compara diretamente a aceitação e a rejeição de programas (tipos, overflow de inteiros e floats, constantes, sombreamento, laços, `break`/`continue`, aridade, tipos de argumentos, retorno obrigatório, alvos de `fmt.Scan`/`fmt.Scanln` e recursão mútua) contra o verificador de tipos oficial `go/types`.
- **Testes Ponta a Ponta Go vs. Lua 5.3/5.4 (`internal/codegen/codegen_test.go`, `flow_test.go` e `cmd/gotolua/main_test.go`):** transpilam programas abrangentes (incluindo `testdata/transpilacao.go`, aritmética inteira de 64 bits, mais de 2.000 valores `float64`, laços aninhados, fatorial, Fibonacci, recursão mútua par/ímpar e leitura de entrada padrão via `fmt.Scan`/`fmt.Scanln`), executam o mesmo código em `go run`, `lua5.3` e `lua5.4` (em Linux, macOS e Windows), exigindo igualdade byte a byte do `stdout`.

---

## 8. Instruções de Instalação, Execução e Testes

### 8.1. Pré-requisitos

- **Go 1.27.1** (ou superior compatível com `go.mod`). Nenhuma dependência externa é necessária.
- **Lua 5.3 ou Lua 5.4** com inteiros de 64 bits (necessário apenas para executar o código Lua gerado ou rodar os testes comparativos Go vs. Lua).

### 8.2. Clonagem, Compilação e Execução

**Listagem 4** — Comandos de clonagem, transpilação e execução.

```sh
# 1. Clonar o repositório
git clone https://github.com/PatoDesoxigenado/TranspiladorGotoLua.git
cd TranspiladorGotoLua

# 2. (Opcional) Compilar o binário da CLI
go build -o gotolua ./cmd/gotolua

# 3. Transpilar um arquivo Go para Lua (flags devem preceder o arquivo)
go run ./cmd/gotolua -emit-lua testdata/transpilacao.go > programa.lua

# 4. Executar o código Lua gerado (use LC_ALL=C em Linux/macOS para garantir ponto decimal)
LC_ALL=C lua5.4 programa.lua

# Alternativa direta via pipe
go run ./cmd/gotolua -emit-lua testdata/transpilacao.go | LC_ALL=C lua5.4 -
```

### 8.3. Inspeção Léxica, Logs Estruturados e Suíte de Testes

**Listagem 5** — Inspeção de tokens, observabilidade e validação automatizada.

```sh
# Exibir tabela de tokens e flags de ASI (modo padrão da CLI)
go run ./cmd/gotolua testdata/exemplo.go

# Ativar logs estruturados em JSON (níveis: debug, info, warn, error)
go run ./cmd/gotolua -log-level=debug -log-format=json testdata/exemplo.go

# Análise estática e suíte completa de testes (com -race em Linux/macOS ou CGO habilitado)
go vet ./...
go test -race -v ./...

# Exigir execução comparativa Go vs. Lua 5.3 e 5.4 (modo utilizado em CI)
GOTOLUA_REQUIRE_LUA=1 go test -v ./...
```

> **Observação para Windows (PowerShell):** sem compilador C (CGO/GCC) instalado, execute `go test -v ./...` sem a flag `-race`; para exigir os interpretadores Lua no PowerShell, defina `$env:GOTOLUA_REQUIRE_LUA="1"` antes de rodar `go test`.

---

## 9. Considerações Finais

O TranspiladorGotoLua demonstra na prática a construção de um compilador *source-to-source* completo por análise descendente recursiva, cobrindo da varredura léxica UTF-8 com ASI até a geração de código Lua 5.3/5.4 semanticamente equivalente ao Go. A separação clara de responsabilidades entre lexer, parser, analisador semântico e gerador de código, aliada à validação diferencial contra `go/scanner`, `go/types` e interpretadores Lua reais, conferiu alta robustez e manutenibilidade ao projeto.

Como trabalhos futuros diretamente alinhados à arquitetura atual e aos tokens já reservados no analisador léxico, destacam-se: (i) suporte a `switch`/`case`; (ii) tipos compostos homogêneos (*slices* com `len`, `append` e `for range` ajustando indexação base 0 → base 1) e `struct`; e (iii) funções com múltiplos valores de retorno e conversões explícitas de tipo.
