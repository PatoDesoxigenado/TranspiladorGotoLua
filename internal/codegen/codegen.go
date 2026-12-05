// Package codegen emite Lua para o subconjunto Go aceito pelo parser.
package codegen

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/semantic"
	"TranspiladorGotoLua/internal/token"
)

// Generate valida a árvore do parser e emite um programa Lua 5.3+ com
// inteiros de 64 bits.
// Em caso de erro, não retorna código parcial.
func Generate(file *ast.File) (string, error) {
	if file == nil || file.Main == nil {
		return "", fmt.Errorf("árvore sem função main")
	}
	result, ds := semantic.Analyze(file)
	if len(ds) != 0 {
		return "", fmt.Errorf("%s", ds[0].String())
	}
	e := emitter{locals: make(map[string]binding), constants: result}
	for _, stmt := range file.Main.Body {
		switch s := stmt.(type) {
		case *ast.ShortDecl:
			if len(s.Names) == 1 {
				value, err := e.expr(s.Values[0])
				if err != nil {
					return "", err
				}
				e.declare(s.Names[0].Name, value)
			} else if err := e.writeValues(s.Names, s.Values, true); err != nil {
				return "", err
			}
		case *ast.VarDecl:
			var value binding
			if s.Value != nil {
				var err error
				value, err = e.expr(s.Value)
				if err != nil {
					return "", err
				}
			} else {
				switch s.Type.Name {
				case "int":
					value = binding{text: "0"}
				case "string":
					value = binding{text: `""`, str: true}
				case "bool":
					value = binding{text: "false"}
				case "float64":
					value = binding{text: "0.0"}
				}
			}
			e.declare(s.Name.Name, value)
		case *ast.ConstDecl:
			// As constantes são emitidas já convertidas nos pontos de uso.
		case *ast.AssignStmt:
			if err := e.writeValues(s.Names, s.Values, false); err != nil {
				return "", err
			}
		case *ast.IncDecStmt:
			dest, err := e.expr(s.Name)
			if err != nil {
				return "", err
			}
			op := "+"
			if s.Op == token.DEC {
				op = "-"
			}
			// Lua opera com inteiros quando ambos os operandos são
			// inteiros; um destino float produz um resultado float.
			fmt.Fprintf(&e.body, "  %s = %s %s 1\n", dest.text, dest.text, op)
		case *ast.PrintlnStmt:
			e.needsPrintln = true
			var args []string
			for _, arg := range s.Args {
				value, err := e.expr(arg)
				if err != nil {
					return "", err
				}
				args = append(args, value.text)
			}
			fmt.Fprintf(&e.body, "  _println(%s)\n", strings.Join(args, ", "))
		}
	}
	var out strings.Builder
	if e.needsPrintln {
		if result.PrintsFloat {
			out.WriteString(floatPrintHelper)
		} else {
			out.WriteString("local _println_value = tostring\n")
		}
		out.WriteString(printlnHelper)
	}
	if e.needsIntDiv {
		out.WriteString(intDivHelper)
	}
	if e.needsStringCompare {
		out.WriteString(stringCompareHelper)
	}
	out.WriteString("local function _main()\n")
	if len(e.locals) != 0 {
		out.WriteString("  local _locals = {}\n")
	}
	out.WriteString(e.body.String())
	out.WriteString("end\n_main()\n")
	return out.String(), nil
}

// Lua print separa com tabulações. Aqui, como em fmt.Println, todos os
// argumentos são avaliados antes de escrever, com um espaço entre valores.
const printlnHelper = `local function _println(...)
  for i = 1, select("#", ...) do
    if i > 1 then io.write(" ") end
    io.write(_println_value((select(i, ...))))
  end
  io.write("\n")
end
`

// Lua arredonda // para baixo e dá ao resto o sinal do divisor.
// Go trunca o quociente para zero e dá ao resto o sinal do dividendo.
const intDivHelper = `local function _idiv(a, b, remainder)
  if b == 0 then error("integer divide by zero") end
  local q, r = a // b, a % b
  if r ~= 0 and (a < 0) ~= (b < 0) then
    q, r = q + 1, r - b
  end
  if remainder then return r end
  return q
end
`

// A ordenação Go compara bytes, independentemente da localidade do Lua.
const stringCompareHelper = `local function _strcmp(a, b)
  for i = 1, math.min(#a, #b) do
    local x, y = string.byte(a, i), string.byte(b, i)
    if x ~= y then return x - y end
  end
  return #a - #b
end
`

type binding struct {
	text string
	str  bool
}

type emitter struct {
	locals             map[string]binding
	constants          semantic.Analysis
	body               strings.Builder
	needsPrintln       bool
	needsIntDiv        bool
	needsStringCompare bool
}

func (e *emitter) declare(name string, value binding) {
	if name == "_" {
		fmt.Fprintf(&e.body, "  do local _ = %s end\n", value.text)
		return
	}
	// Índices não colidem com nomes Lua nem consomem um registrador por variável.
	b := e.allocate(name, value.str)
	fmt.Fprintf(&e.body, "  %s = %s\n", b.text, value.text)
}

func (e *emitter) allocate(name string, str bool) binding {
	b := binding{text: fmt.Sprintf("_locals[%d]", len(e.locals)+1), str: str}
	e.locals[name] = b
	return b
}

func (e *emitter) writeValues(names []*ast.Ident, values []ast.Expr, define bool) error {
	// Go avalia todos os valores antes de gravar os destinos da esquerda
	// para a direita, inclusive quando o mesmo destino aparece duas vezes.
	e.body.WriteString("  do\n    local _rhs = {}\n")
	stringsByIndex := make([]bool, len(values))
	for i, rhs := range values {
		value, err := e.expr(rhs)
		if err != nil {
			return err
		}
		fmt.Fprintf(&e.body, "    _rhs[%d] = %s\n", i+1, value.text)
		stringsByIndex[i] = value.str
	}
	for i, name := range names {
		if name.Name != "_" {
			dest, exists := e.locals[name.Name]
			if !exists {
				if !define {
					return fmt.Errorf("%s: sem destino Lua para %q", name.Pos(), name.Name)
				}
				dest = e.allocate(name.Name, stringsByIndex[i])
			}
			fmt.Fprintf(&e.body, "    %s = _rhs[%d]\n", dest.text, i+1)
		}
	}
	e.body.WriteString("  end\n")
	return nil
}

func (e *emitter) expr(expr ast.Expr) (binding, error) {
	if value, ok := e.constants.Integers[expr]; ok {
		if value == math.MinInt64 {
			// O numeral decimal positivo 2^63 seria lido como float
			// pelo Lua antes de aplicar o sinal unário.
			return binding{text: "(-9223372036854775807 - 1)"}, nil
		}
		return binding{text: strconv.FormatInt(value, 10)}, nil
	}
	if value, ok := e.constants.Floats[expr]; ok {
		text := strconv.FormatFloat(value, 'g', -1, 64)
		if !strings.ContainsAny(text, ".eE") {
			text += ".0"
		}
		return binding{text: text}, nil
	}
	if value, ok := e.constants.Strings[expr]; ok {
		return binding{text: quote(value), str: true}, nil
	}
	if value, ok := e.constants.Booleans[expr]; ok {
		return binding{text: strconv.FormatBool(value)}, nil
	}
	switch n := expr.(type) {
	case *ast.StringLit:
		return binding{text: quote(n.Value), str: true}, nil
	case *ast.BoolLit:
		return binding{text: strconv.FormatBool(n.Value)}, nil
	case *ast.Ident:
		if b, ok := e.locals[n.Name]; ok {
			return b, nil
		}
		return binding{}, fmt.Errorf("%s: sem valor Lua para %q", n.Pos(), n.Name)
	case *ast.ParenExpr:
		inner, err := e.expr(n.Inner)
		inner.text = "(" + inner.text + ")"
		return inner, err
	case *ast.UnaryExpr:
		value, err := e.expr(n.Value)
		if err != nil {
			return binding{}, err
		}
		switch n.Op {
		case token.NOT:
			return binding{text: "(not " + value.text + ")"}, nil
		case token.MINUS:
			return binding{text: "(- " + value.text + ")"}, nil
		default:
			return binding{text: "(" + value.text + ")"}, nil
		}
	case *ast.BinaryExpr:
		left, err := e.expr(n.Left)
		if err != nil {
			return binding{}, err
		}
		right, err := e.expr(n.Right)
		if err != nil {
			return binding{}, err
		}
		op := string(n.Op)
		switch n.Op {
		case token.PLUS:
			if left.str {
				return binding{text: "(" + left.text + " .. " + right.text + ")", str: true}, nil
			}
		case token.AND:
			op = "and"
		case token.OR:
			op = "or"
		case token.NEQ:
			op = "~="
		case token.SLASH, token.PERCENT:
			if e.constants.IntegerDiv[n] {
				e.needsIntDiv = true
				return binding{text: fmt.Sprintf("_idiv(%s, %s, %t)", left.text, right.text, n.Op == token.PERCENT)}, nil
			}
		case token.LT, token.LTE, token.GT, token.GTE:
			if left.str {
				e.needsStringCompare = true
				return binding{text: fmt.Sprintf("(_strcmp(%s, %s) %s 0)", left.text, right.text, op)}, nil
			}
		}
		return binding{text: "(" + left.text + " " + op + " " + right.text + ")"}, nil
	default:
		return binding{}, fmt.Errorf("expressão sem suporte: %T", expr)
	}
}

// Escapes decimais Lua de três dígitos preservam bytes (incluindo UTF-8)
// e não consomem um dígito ASCII subsequente.
func quote(value string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < ' ' || c >= 127:
			fmt.Fprintf(&b, "\\%03d", c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
