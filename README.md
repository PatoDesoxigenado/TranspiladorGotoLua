# TranspiladorGotoLua

Projeto da disciplina de **Compiladores (2026.2)** — Transpilador *source-to-source* que traduz um subconjunto bem definido da linguagem **Go** para **Lua**.

> **Status do Projeto:** Especificação de escopo e requisitos arquiteturais (pré-implementação).
>
> **Navegação no Repositório:** O arquivo [`project-graph.md`](./project-graph.md) mantém um mapa estrutural e visual (com grafo Mermaid e links entre arquivos) para facilitar a visualização e navegação do projeto pelo grupo, evitando esforço desnecessário ao explorar a base de código. E para agentes de I.A utilizados, lembrar de se tornar uma diretriz ler grafo antes de qualquer leitura de arquivo para evitar busca desnecessária, podendo assim formar uma lista de arquivos úteis antes de ler qualquer um.

---

## 1. Objetivo

Construir um transpilador funcional que percorra todas as etapas clássicas de um compilador — **Análise Léxica**, **Análise Sintática**, **Análise Semântica** e **Geração de Código** — traduzindo programas escritos em um subconjunto de Go para código Lua válido e executável.

O foco do projeto é consolidar os conceitos da disciplina por meio de um mapeamento interessante entre duas linguagens com paradigmas distintos (tipagem estática compilada em Go vs. tipagem dinâmica interpretada em Lua), mantendo o escopo enxuto e viável para o semestre.

---

## 2. Por que Go $\rightarrow$ Lua? (Pontos Interessantes de Tradução)

A escolha desse par de linguagens traz desafios reais e didáticos de compilação sem exigir a implementação de um runtime complexo:

| Aspecto | Go (Origem) | Lua (Destino) | Desafio / Estratégia no Transpilador |
| :--- | :--- | :--- | :--- |
| **Tipagem** | Estática e forte | Dinâmica | Toda a checagem e inferência (`:=`) acontece na **Análise Semântica** antes de gerar o Lua. |
| **Operador `+`** | Soma numérica **ou** concatenação de strings | `+` (soma) e `..` (concatenação) | O gerador de código depende do tipo resolvido na análise semântica para escolher `+` ou `..`. |
| **Divisão inteira** | `5 / 2` resulta em `2` (para `int`) | `5 / 2` resulta em `2.5` | Emitir `5 // 2` (Lua 5.3+) ou `math.floor(5 / 2)` quando ambos os operandos forem `int`. |
| **Operadores** | `!=`, `&&`, `\|\|`, `!` | `~=`, `and`, `or`, `not` | Mapeamento direto de tokens/nós na geração de código. |
| **Indexação** | Base `0` (`arr[0]`) | Base `1` (`arr[1]`) | Ajuste automático de índice (`idx + 1`) ao acessar arrays/slices e `i - 1` em `ipairs`. |
| **Múltiplos retornos** | `return a, b` | `return a, b` | Suporte nativo em ambas as linguagens — tradução direta e elegante. |
| **Laço `continue`** | Nativo em Go | Inexistente nativamente em Lua | Emissão de `goto __continue_N` + label `:: __continue_N ::` (Lua 5.2+) ou controle por flag. |
| **Valor zero (*Zero Value*)** | `var x int` inicia com `0` | Variável sem valor é `nil` | Inicializar declarações sem atribuição com o valor padrão do tipo (`0`, `0.0`, `""`, `false`). |

---

## 3. Escopo Definido (O que o Transpilador Suporta)

### 3.1. Variáveis, Constantes e Escopo
- Declaração explícita com ou sem inicialização:
  - `var idade int = 20`
  - `var total float64` (recebe valor zero `0.0` em Lua)
- Declaração curta com inferência de tipo:
  - `nome := "Compiladores"`
- Constantes simples:
  - `const PI = 3.14159` (verificação de imutabilidade na análise semântica)
- Atribuição simples e múltipla (`a, b = b, a`).
- Declaração de variáveis sempre emitidas com `local` em Lua para respeitar o escopo de bloco do Go.

### 3.2. Tipos de Dados
- **Primitivos:** `int`, `float64`, `string`, `bool`.
- **Compostos (Diferencial do Escopo):**
  - **Slices homogêneos** (`[]int`, `[]string`, etc.): mapeados para tabelas indexadas em Lua, com suporte às funções embutidas `len(s)` ($\rightarrow$ `#s`) e `append(s, val)` ($\rightarrow$ `table.insert`).
  - **Structs básicas** (`type Pessoa struct { Nome string; Idade int }`): mapeadas para tabelas associativas em Lua (`{ Nome = "...", Idade = 0 }`), permitindo acesso a campos via ponto (`p.Nome`).

### 3.3. Expressões e Operadores
- **Aritméticos:** `+`, `-`, `*`, `/`, `%`.
- **Relacionais:** `==`, `!=`, `<`, `<=`, `>`, `>=`.
- **Lógicos:** `&&`, `||`, `!`.
- **Incremento / Decremento (como *statement*):** `i++`, `i--` $\rightarrow$ `i = i + 1`, `i = i - 1`.
- **Precedência e parênteses:** respeitando a hierarquia padrão de expressões.

### 3.4. Estruturas Condicionais
- `if`, `else if`, `else` $\rightarrow$ `if ... then ... elseif ... else ... end`.
- `switch` básico por valor (sem *fallthrough* implícito, como no Go) $\rightarrow$ cadeia `if / elseif / else` em Lua.

### 3.5. Laços de Repetição
- `for` clássico: `for i := 0; i < 10; i++ { ... }`
- `for` condicional (estilo `while`): `for x > 0 { ... }` $\rightarrow$ `while x > 0 do ... end`
- `for` infinito: `for { ... }` $\rightarrow$ `while true do ... end`
- `for range` em slices: `for i, v := range lista { ... }` $\rightarrow$ `for i, v in ipairs(lista) do` (ajustando `i` para base 0).
- Comandos de controle: `break` e `continue`.

### 3.6. Funções e Ponto de Entrada
- Declaração de funções com parâmetros tipados e **retorno vazio, simples ou múltiplo**:
  - `func soma(a int, b int) int`
  - `func dividir(a int, b int) (int, bool)`
- Chamadas de função e suporte a **recursão**.
- Função `func main()`: definida normalmente em Lua e invocada automaticamente ao final do arquivo gerado (`main()`).

### 3.7. Entrada/Saída Mínima (Para Testes Executáveis)
- Suporte simulado a `fmt.Println(...)` $\rightarrow$ `print(...)` e `fmt.Printf(...)` $\rightarrow$ `io.write(string.format(...))`, permitindo rodar e validar os programas gerados diretamente no interpretador Lua.

---

## 4. Fora do Escopo (Não-Objetivos)

Para manter o projeto viável dentro do cronograma da disciplina, **não** serão implementados:
- Concorrência (`goroutines`, `channels`, `select`).
- Ponteiros explícitos (`*T`, `&x`), `unsafe` e aritmética de ponteiros.
- Interfaces, *generics*, *type assertions* e *reflection*.
- Tratamento de exceções/fluxo avançado (`defer`, `panic`, `recover`).
- Gerenciamento de pacotes externos (`import` além da simulação básica de `fmt`).
- Funções anônimas / *closures* complexas (podem ficar como bônus futuro).

---

## 5. Arquitetura e Pontos Técnicos a Considerar

O pipeline do transpilador será dividido em quatro módulos principais, com separação clara de responsabilidades:

1. **Análise Léxica (*Lexer / Scanner*)** — veja os detalhes em [`internal/lexer/README.md`](./internal/lexer/README.md)
   - Reconhecimento de palavras-chave, identificadores, literais numéricos/string/booleanos e operadores.
   - **Ponto de atenção do Go:** *Automatic Semicolon Insertion (ASI)* — em Go, quebras de linha após certos tokens encerram instruções sem exigir `;`. O lexer (ou parser) precisa tratar quebras de linha de forma consistente para delimitar *statements*.
2. **Análise Sintática (*Parser*)**
   - Construção da **AST (Árvore Sintática Abstrata)** representando declarações, blocos, expressões e comandos.
   - Tratamento correto de precedência de operadores e distinção entre declaração curta (`:=`) e atribuição (`=`).
3. **Análise Semântica (*Type Checker & Symbol Table*)**
   - **Tabela de Símbolos com escopos aninhados** (global, função, blocos `if` e `for`).
   - Verificação de uso de variáveis não declaradas, redeclaração no mesmo escopo e mutabilidade de `const`.
   - Checagem estática de tipos em expressões, condições (`if`/`for` exigem `bool`), argumentos e retornos de funções.
   - Anotação de tipos na AST para auxiliar a geração de código (ex.: distinguir `+` numérico de `..` para strings, e `/` inteiro de `/` ponto flutuante).
4. **Geração de Código (*Codegen Lua*)**
   - Percorrimento da AST validada (padrão *Visitor*) emitindo código Lua legível e indentado.
   - Garantia de compatibilidade com **Lua 5.3 / 5.4** (suporte nativo a `//` para divisão inteira e `goto` para `continue`).
5. **Relatório de Erros**
   - Mensagens claras informando a **fase** (Léxica, Sintática ou Semântica), **linha** e **coluna** da ocorrência.

---

## 6. Exemplo Ilustrativo da Transpilação

### Entrada (`exemplo.go`)
```go
package main

import "fmt"

type Aluno struct {
    Nome string
    Nota float64
}

func avaliar(a Aluno) (string, bool) {
    if a.Nota >= 6.0 {
        return a.Nome + " aprovado", true
    }
    return a.Nome + " reprovado", false
}

func main() {
    notas := []int{7, 8, 5}
    soma := 0

    for _, n := range notas {
        if n < 6 {
            continue
        }
        soma = soma + n
    }

    aluno := Aluno{Nome: "Ana", Nota: 7.5}
    msg, ok := avaliar(aluno)
    fmt.Println(msg, ok, soma)
}
```

### Saída Esperada (`exemplo.lua`)
```lua
local function avaliar(a)
    if a.Nota >= 6.0 then
        return a.Nome .. " aprovado", true
    end
    return a.Nome .. " reprovado", false
end

local function main()
    local notas = {7, 8, 5}
    local soma = 0

    for _, n in ipairs(notas) do
        if n < 6 then
            goto __continue_1
        end
        soma = soma + n
        ::__continue_1::
    end

    local aluno = { Nome = "Ana", Nota = 7.5 }
    local msg, ok = avaliar(aluno)
    print(msg, ok, soma)
end

main()
```

---

## 7. Estratégia de Validação (Quando Implementado)

- **Testes Unitários por Fase:** validar tokens do lexer, estrutura da AST no parser e rejeição de programas inválidos na análise semântica (ex.: soma de `int` com `string`, variável fora de escopo, retorno incompatível).
- **Testes *End-to-End*:** transpilar scripts `.go` de teste, executar os arquivos `.lua` resultantes usando o interpretador `lua` (5.3+) e comparar a saída padrão (`stdout`) com o comportamento esperado em Go.
