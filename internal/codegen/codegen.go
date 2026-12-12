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

	rawFuncs := file.Funcs
	if len(rawFuncs) == 0 {
		rawFuncs = []*ast.FuncDecl{file.Main}
	}

	var funcs []*ast.FuncDecl
	funcMap := make(map[string]funcInfo)
	var predeclaredNames []string
	fnIndex := 0
	for _, fn := range rawFuncs {
		if fn.Name.Name == "_" {
			continue
		}
		funcs = append(funcs, fn)
		luaName := "_main"
		if fn.Name.Name != "main" {
			fnIndex++
			luaName = fmt.Sprintf("_fn_%d_%s", fnIndex, sanitizeIdent(fn.Name.Name))
		}
		funcMap[fn.Name.Name] = funcInfo{
			luaName:    luaName,
			returnsStr: fn.ReturnType != nil && fn.ReturnType.Name == "string",
		}
		predeclaredNames = append(predeclaredNames, luaName)
	}

	mod := &moduleState{
		constants: result,
		funcs:     funcMap,
	}

	predeclare := len(funcs) > 1
	var renderedFuncs []string
	for _, fn := range funcs {
		code, err := emitFunction(mod, fn, funcMap[fn.Name.Name].luaName, predeclare)
		if err != nil {
			return "", err
		}
		renderedFuncs = append(renderedFuncs, code)
	}

	var out strings.Builder
	if mod.needsPrintln {
		if result.PrintsFloat {
			out.WriteString(floatPrintHelper)
		} else {
			out.WriteString("local _println_value = tostring\n")
		}
		out.WriteString(printlnHelper)
	}
	if mod.needsIntDiv {
		out.WriteString(intDivHelper)
	}
	if mod.needsStringCompare {
		out.WriteString(stringCompareHelper)
	}
	if mod.needsScan {
		out.WriteString(scanHelper)
	}
	if predeclare {
		fmt.Fprintf(&out, "local %s\n", strings.Join(predeclaredNames, ", "))
	}
	for _, code := range renderedFuncs {
		out.WriteString(code)
	}
	out.WriteString("_main()\n")
	return out.String(), nil
}

func sanitizeIdent(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func emitFunction(mod *moduleState, fn *ast.FuncDecl, luaName string, predeclare bool) (string, error) {
	e := emitter{
		mod:    mod,
		scope:  newEmitScope(nil),
		indent: 1,
	}

	var paramNames []string
	var paramCopies strings.Builder
	for i, p := range fn.Params {
		argName := fmt.Sprintf("_arg_%d", i+1)
		paramNames = append(paramNames, argName)
		if p.Name.Name != "_" {
			dest := e.allocate(p.Name.Name, p.Type.Name == "string")
			fmt.Fprintf(&paramCopies, "  %s = %s\n", dest.text, argName)
		}
	}

	if err := e.stmts(fn.Body); err != nil {
		return "", err
	}

	var fnOut strings.Builder
	sig := strings.Join(paramNames, ", ")
	if predeclare {
		fmt.Fprintf(&fnOut, "%s = function(%s)\n", luaName, sig)
	} else {
		fmt.Fprintf(&fnOut, "local function %s(%s)\n", luaName, sig)
	}
	if e.nextSlot != 0 {
		fnOut.WriteString("  local _locals = {}\n")
	}
	fnOut.WriteString(paramCopies.String())
	fnOut.WriteString(e.body.String())
	fnOut.WriteString("end\n")
	return fnOut.String(), nil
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

const scanHelper = `local _scan_buf = nil
local function _scan_peek()
  if _scan_buf == nil then
    _scan_buf = io.read(1) or false
  end
  if _scan_buf == false then return nil end
  return _scan_buf
end
local function _scan_getc()
  local c = _scan_peek()
  _scan_buf = nil
  return c
end
local function _scan_token(stop_nl)
  while true do
    local c = _scan_peek()
    if not c then return nil end
    if stop_nl and c == "\n" then return nil end
    if c == " " or c == "\t" or c == "\r" or c == "\n" or c == "\v" or c == "\f" then
      _scan_getc()
    else
      break
    end
  end
  local parts = {}
  while true do
    local c = _scan_peek()
    if not c or c == " " or c == "\t" or c == "\r" or c == "\n" or c == "\v" or c == "\f" then
      break
    end
    parts[#parts + 1] = _scan_getc()
  end
  return table.concat(parts)
end
local function _scan_parse(kind, raw)
  if kind == "int" then
    if raw:match("^[+-]?%d+$") then return math.tointeger(raw) end
    return nil
  elseif kind == "float64" then
    if raw:match("^[+-]?0[xX]") then return nil end
    local n = tonumber(raw)
    if n ~= nil then return n + 0.0 end
    return nil
  elseif kind == "bool" then
    if raw == "1" or raw == "t" or raw == "T" or raw == "true" or raw == "TRUE" or raw == "True" then return true end
    if raw == "0" or raw == "f" or raw == "F" or raw == "false" or raw == "FALSE" or raw == "False" then return false end
    return nil
  end
  return raw
end
local function _scan(stop_nl, kinds, vals)
  local out = {}
  for i = 1, #vals do out[i] = vals[i] end
  for i = 1, #kinds do
    local raw = _scan_token(stop_nl)
    if not raw then break end
    local parsed = _scan_parse(kinds[i], raw)
    if parsed == nil then break end
    out[i] = parsed
  end
  if stop_nl then
    while true do
      local c = _scan_peek()
      if not c then break end
      if c == "\n" then
        _scan_getc()
        break
      end
      if c == " " or c == "\t" or c == "\r" then
        _scan_getc()
      else
        break
      end
    end
  end
  return out
end
`

type funcInfo struct {
	luaName    string
	returnsStr bool
}

type moduleState struct {
	constants          semantic.Analysis
	funcs              map[string]funcInfo
	needsPrintln       bool
	needsIntDiv        bool
	needsStringCompare bool
	needsScan          bool
	nextLabel          int
}

type binding struct {
	text string
	str  bool
}

type emitScope struct {
	parent *emitScope
	vars   map[string]binding
}

func newEmitScope(parent *emitScope) *emitScope {
	return &emitScope{
		parent: parent,
		vars:   make(map[string]binding),
	}
}

func (s *emitScope) lookup(name string) (binding, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if b, ok := cur.vars[name]; ok {
			return b, true
		}
	}
	return binding{}, false
}

type emitter struct {
	mod           *moduleState
	scope         *emitScope
	nextSlot      int
	indent        int
	continueLabel string
	body          strings.Builder
}

func (e *emitter) pad() string {
	return strings.Repeat("  ", e.indent)
}

func (e *emitter) withBlockScope(fn func() error) error {
	prev := e.scope
	e.scope = newEmitScope(prev)
	e.indent++
	err := fn()
	e.indent--
	e.scope = prev
	return err
}

func (e *emitter) stmts(list []ast.Stmt) error {
	for i, stmt := range list {
		if ret, ok := stmt.(*ast.ReturnStmt); ok {
			if err := e.returnStmt(ret, i < len(list)-1); err != nil {
				return err
			}
			continue
		}
		if err := e.stmt(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (e *emitter) stmt(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		fmt.Fprintf(&e.body, "%sdo\n", e.pad())
		if err := e.withBlockScope(func() error {
			return e.stmts(s.Stmts)
		}); err != nil {
			return err
		}
		fmt.Fprintf(&e.body, "%send\n", e.pad())
	case *ast.IfStmt:
		return e.ifStmt(s)
	case *ast.ForStmt:
		return e.forStmt(s)
	case *ast.BranchStmt:
		if s.Kind == token.BREAK {
			fmt.Fprintf(&e.body, "%sbreak\n", e.pad())
		} else {
			fmt.Fprintf(&e.body, "%sgoto %s\n", e.pad(), e.continueLabel)
		}
	case *ast.ReturnStmt:
		return e.returnStmt(s, false)
	case *ast.CallStmt:
		call, err := e.callExpr(s.Call)
		if err != nil {
			return err
		}
		fmt.Fprintf(&e.body, "%s%s\n", e.pad(), call.text)
	case *ast.ShortDecl:
		if len(s.Names) == 1 {
			value, err := e.expr(s.Values[0])
			if err != nil {
				return err
			}
			e.declare(s.Names[0].Name, value)
		} else if err := e.writeValues(s.Names, s.Values, true); err != nil {
			return err
		}
	case *ast.VarDecl:
		var value binding
		if s.Value != nil {
			var err error
			value, err = e.expr(s.Value)
			if err != nil {
				return err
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
			return err
		}
	case *ast.IncDecStmt:
		dest, err := e.expr(s.Name)
		if err != nil {
			return err
		}
		op := "+"
		if s.Op == token.DEC {
			op = "-"
		}
		// Lua opera com inteiros quando ambos os operandos são
		// inteiros; um destino float produz um resultado float.
		fmt.Fprintf(&e.body, "%s%s = %s %s 1\n", e.pad(), dest.text, dest.text, op)
	case *ast.PrintlnStmt:
		e.mod.needsPrintln = true
		var args []string
		for _, arg := range s.Args {
			value, err := e.expr(arg)
			if err != nil {
				return err
			}
			args = append(args, value.text)
		}
		fmt.Fprintf(&e.body, "%s_println(%s)\n", e.pad(), strings.Join(args, ", "))
	case *ast.ScanStmt:
		e.mod.needsScan = true
		if len(s.Targets) == 0 {
			fmt.Fprintf(&e.body, "%s_scan(%t, {}, {})\n", e.pad(), s.Line)
			return nil
		}
		var kinds, currentVals, dests []string
		for _, target := range s.Targets {
			dest, ok := e.scope.lookup(target.Name)
			if !ok {
				return fmt.Errorf("%s: sem destino Lua para %q", target.Pos(), target.Name)
			}
			typName, ok := e.mod.constants.ScanTypes[target]
			if !ok {
				return fmt.Errorf("%s: sem tipo para %q em fmt.Scan", target.Pos(), target.Name)
			}
			kinds = append(kinds, quote(typName))
			currentVals = append(currentVals, dest.text)
			dests = append(dests, dest.text)
		}
		pad := e.pad()
		innerPad := pad + "  "
		fmt.Fprintf(&e.body, "%sdo\n", pad)
		fmt.Fprintf(&e.body, "%slocal _s = _scan(%t, {%s}, {%s})\n",
			innerPad, s.Line, strings.Join(kinds, ", "), strings.Join(currentVals, ", "))
		for i, destText := range dests {
			fmt.Fprintf(&e.body, "%s%s = _s[%d]\n", innerPad, destText, i+1)
		}
		fmt.Fprintf(&e.body, "%send\n", pad)
	default:
		return fmt.Errorf("instrução sem suporte: %T", stmt)
	}
	return nil
}

func (e *emitter) returnStmt(s *ast.ReturnStmt, wrapDo bool) error {
	if s.Value == nil {
		if wrapDo {
			fmt.Fprintf(&e.body, "%sdo return end\n", e.pad())
		} else {
			fmt.Fprintf(&e.body, "%sreturn\n", e.pad())
		}
		return nil
	}
	val, err := e.expr(s.Value)
	if err != nil {
		return err
	}
	if wrapDo {
		fmt.Fprintf(&e.body, "%sdo return %s end\n", e.pad(), val.text)
	} else {
		fmt.Fprintf(&e.body, "%sreturn %s\n", e.pad(), val.text)
	}
	return nil
}

func (e *emitter) ifStmt(s *ast.IfStmt) error {
	keyword := "if"
	for cur := s; ; {
		cond, err := e.expr(cur.Cond)
		if err != nil {
			return err
		}
		fmt.Fprintf(&e.body, "%s%s %s then\n", e.pad(), keyword, cond.text)
		if err := e.withBlockScope(func() error {
			return e.stmts(cur.Then.Stmts)
		}); err != nil {
			return err
		}
		switch next := cur.Else.(type) {
		case nil:
			fmt.Fprintf(&e.body, "%send\n", e.pad())
			return nil
		case *ast.IfStmt:
			keyword = "elseif"
			cur = next
		case *ast.BlockStmt:
			fmt.Fprintf(&e.body, "%selse\n", e.pad())
			if err := e.withBlockScope(func() error {
				return e.stmts(next.Stmts)
			}); err != nil {
				return err
			}
			fmt.Fprintf(&e.body, "%send\n", e.pad())
			return nil
		default:
			return fmt.Errorf("ramo else sem suporte: %T", cur.Else)
		}
	}
}

func (e *emitter) forStmt(s *ast.ForStmt) error {
	prevScope := e.scope
	e.scope = newEmitScope(prevScope)
	defer func() { e.scope = prevScope }()

	if s.Init != nil {
		fmt.Fprintf(&e.body, "%sdo\n", e.pad())
		e.indent++
		if err := e.stmt(s.Init); err != nil {
			return err
		}
	}

	condText := "true"
	if s.Cond != nil {
		cond, err := e.expr(s.Cond)
		if err != nil {
			return err
		}
		condText = cond.text
	}

	fmt.Fprintf(&e.body, "%swhile %s do\n", e.pad(), condText)

	needsContinueLabel := hasLoopContinue(s.Body)
	wrapBodyDo := needsContinueLabel || s.Post != nil

	prevLabel := e.continueLabel
	var label string
	if needsContinueLabel {
		e.mod.nextLabel++
		label = fmt.Sprintf("__continue_%d", e.mod.nextLabel)
		e.continueLabel = label
	}

	if wrapBodyDo {
		e.indent++
		fmt.Fprintf(&e.body, "%sdo\n", e.pad())
		err := e.withBlockScope(func() error {
			return e.stmts(s.Body.Stmts)
		})
		fmt.Fprintf(&e.body, "%send\n", e.pad())
		e.indent--
		if err != nil {
			e.continueLabel = prevLabel
			return err
		}
	} else {
		if err := e.withBlockScope(func() error {
			return e.stmts(s.Body.Stmts)
		}); err != nil {
			e.continueLabel = prevLabel
			return err
		}
	}

	e.continueLabel = prevLabel

	e.indent++
	if needsContinueLabel {
		fmt.Fprintf(&e.body, "%s::%s::\n", e.pad(), label)
	}
	if s.Post != nil {
		if err := e.stmt(s.Post); err != nil {
			return err
		}
	}
	e.indent--

	fmt.Fprintf(&e.body, "%send\n", e.pad())

	if s.Init != nil {
		e.indent--
		fmt.Fprintf(&e.body, "%send\n", e.pad())
	}
	return nil
}

func hasLoopContinue(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.BranchStmt:
		return s.Kind == token.CONTINUE
	case *ast.BlockStmt:
		for _, inner := range s.Stmts {
			if hasLoopContinue(inner) {
				return true
			}
		}
		return false
	case *ast.IfStmt:
		if hasLoopContinue(s.Then) {
			return true
		}
		return s.Else != nil && hasLoopContinue(s.Else)
	default:
		return false
	}
}

func (e *emitter) callExpr(n *ast.CallExpr) (binding, error) {
	fn, ok := e.mod.funcs[n.Callee.Name]
	if !ok {
		return binding{}, fmt.Errorf("%s: função Lua desconhecida %q", n.Pos(), n.Callee.Name)
	}
	var args []string
	for _, arg := range n.Args {
		val, err := e.expr(arg)
		if err != nil {
			return binding{}, err
		}
		args = append(args, val.text)
	}
	return binding{
		text: fmt.Sprintf("%s(%s)", fn.luaName, strings.Join(args, ", ")),
		str:  fn.returnsStr,
	}, nil
}

func (e *emitter) declare(name string, value binding) {
	if name == "_" {
		fmt.Fprintf(&e.body, "%sdo local _ = %s end\n", e.pad(), value.text)
		return
	}
	// Índices não colidem com nomes Lua nem consomem um registrador por variável.
	b := e.allocate(name, value.str)
	fmt.Fprintf(&e.body, "%s%s = %s\n", e.pad(), b.text, value.text)
}

func (e *emitter) allocate(name string, str bool) binding {
	e.nextSlot++
	b := binding{text: fmt.Sprintf("_locals[%d]", e.nextSlot), str: str}
	e.scope.vars[name] = b
	return b
}

func (e *emitter) writeValues(names []*ast.Ident, values []ast.Expr, define bool) error {
	// Go avalia todos os valores antes de gravar os destinos da esquerda
	// para a direita, inclusive quando o mesmo destino aparece duas vezes.
	pad := e.pad()
	innerPad := pad + "  "
	fmt.Fprintf(&e.body, "%sdo\n%slocal _rhs = {}\n", pad, innerPad)
	stringsByIndex := make([]bool, len(values))
	for i, rhs := range values {
		value, err := e.expr(rhs)
		if err != nil {
			return err
		}
		fmt.Fprintf(&e.body, "%s_rhs[%d] = %s\n", innerPad, i+1, value.text)
		stringsByIndex[i] = value.str
	}
	for i, name := range names {
		if name.Name != "_" {
			var dest binding
			var exists bool
			if define {
				dest, exists = e.scope.vars[name.Name]
				if !exists {
					dest = e.allocate(name.Name, stringsByIndex[i])
				}
			} else {
				dest, exists = e.scope.lookup(name.Name)
				if !exists {
					return fmt.Errorf("%s: sem destino Lua para %q", name.Pos(), name.Name)
				}
			}
			fmt.Fprintf(&e.body, "%s%s = _rhs[%d]\n", innerPad, dest.text, i+1)
		}
	}
	fmt.Fprintf(&e.body, "%send\n", pad)
	return nil
}

func (e *emitter) expr(expr ast.Expr) (binding, error) {
	if value, ok := e.mod.constants.Integers[expr]; ok {
		if value == math.MinInt64 {
			// O numeral decimal positivo 2^63 seria lido como float
			// pelo Lua antes de aplicar o sinal unário.
			return binding{text: "(-9223372036854775807 - 1)"}, nil
		}
		return binding{text: strconv.FormatInt(value, 10)}, nil
	}
	if value, ok := e.mod.constants.Floats[expr]; ok {
		text := strconv.FormatFloat(value, 'g', -1, 64)
		if !strings.ContainsAny(text, ".eE") {
			text += ".0"
		}
		return binding{text: text}, nil
	}
	if value, ok := e.mod.constants.Strings[expr]; ok {
		return binding{text: quote(value), str: true}, nil
	}
	if value, ok := e.mod.constants.Booleans[expr]; ok {
		return binding{text: strconv.FormatBool(value)}, nil
	}
	switch n := expr.(type) {
	case *ast.StringLit:
		return binding{text: quote(n.Value), str: true}, nil
	case *ast.BoolLit:
		return binding{text: strconv.FormatBool(n.Value)}, nil
	case *ast.Ident:
		if b, ok := e.scope.lookup(n.Name); ok {
			return b, nil
		}
		return binding{}, fmt.Errorf("%s: sem valor Lua para %q", n.Pos(), n.Name)
	case *ast.CallExpr:
		return e.callExpr(n)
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
			if e.mod.constants.IntegerDiv[n] {
				e.mod.needsIntDiv = true
				return binding{text: fmt.Sprintf("_idiv(%s, %s, %t)", left.text, right.text, n.Op == token.PERCENT)}, nil
			}
		case token.LT, token.LTE, token.GT, token.GTE:
			if left.str {
				e.mod.needsStringCompare = true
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
