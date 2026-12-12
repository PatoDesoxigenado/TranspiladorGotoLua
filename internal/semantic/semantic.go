// Package semantic valida nomes e tipos no subconjunto aceito pelo parser.
package semantic

import (
	"fmt"
	"math"
	"math/big"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/token"
)

const (
	ErrUndefinedName      = "UNDEFINED_NAME"
	ErrShortRedeclaration = "SHORT_REDECLARATION"
	ErrInvalidOperands    = "INVALID_OPERANDS"
	ErrMissingFmtImport   = "MISSING_FMT_IMPORT"
	ErrNotPackage         = "NOT_PACKAGE"
	ErrPackageAsValue     = "PACKAGE_AS_VALUE"
	ErrInvalidInteger     = "INVALID_INTEGER"
	ErrIntegerOverflow    = "INTEGER_OVERFLOW"
	ErrInvalidVarType     = "INVALID_VAR_TYPE"
	ErrVarRedeclaration   = "VAR_REDECLARATION"
	ErrInvalidInitializer = "INVALID_INITIALIZER"
	ErrFloatOverflow      = "FLOAT_OVERFLOW"
)

// Mesmo limite para constantes inteiras sem tipo usado por go/types.
const constantPrecision = 512

const (
	ErrShortDuplicate = "SHORT_DUPLICATE"
	ErrUnusedVariable = "UNUSED_VARIABLE"
	ErrUnusedImport   = "UNUSED_IMPORT"
)

const (
	ErrNonConstant        = "NON_CONSTANT"
	ErrConstRedeclaration = "CONST_REDECLARATION"
	ErrAssignConst        = "ASSIGN_CONST"
	ErrAssignmentArity    = "ASSIGNMENT_ARITY"
	ErrInvalidAssignment  = "INVALID_ASSIGNMENT_TYPE"
	ErrNonBoolCondition   = "NON_BOOL_CONDITION"
	ErrInvalidBranch      = "INVALID_BRANCH"
	ErrFuncRedeclaration  = "FUNC_REDECLARATION"
	ErrInvalidMainDecl    = "INVALID_MAIN_DECL"
	ErrNotFunction        = "NOT_FUNCTION"
	ErrFuncAsValue        = "FUNC_AS_VALUE"
	ErrCallArity          = "CALL_ARITY"
	ErrInvalidArgument    = "INVALID_ARGUMENT_TYPE"
	ErrVoidValue          = "VOID_AS_VALUE"
	ErrInvalidReturn      = "INVALID_RETURN"
	ErrMissingReturn      = "MISSING_RETURN"
)

type valueType string

const (
	invalidType valueType = ""
	intType     valueType = "int"
	stringType  valueType = "string"
	boolType    valueType = "bool"
	floatType   valueType = "float64"
)

type funcSig struct {
	params     []valueType
	returnType valueType
	hasReturn  bool
}

type symbol struct {
	decl   *ast.Ident
	value  operand
	used   bool
	isFunc bool
	sig    *funcSig
}

type scope struct {
	parent  *scope
	symbols map[string]*symbol
}

func newScope(parent *scope) *scope {
	return &scope{
		parent:  parent,
		symbols: make(map[string]*symbol),
	}
}

func (s *scope) lookupLocal(name string) (*symbol, bool) {
	sym, ok := s.symbols[name]
	return sym, ok
}

func (s *scope) lookup(name string) (*symbol, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if sym, ok := cur.symbols[name]; ok {
			return sym, true
		}
	}
	return nil, false
}

func (s *scope) define(decl *ast.Ident, value operand) *symbol {
	sym := &symbol{decl: decl, value: value}
	s.symbols[decl.Name] = sym
	return sym
}

func (s *scope) defineFunc(decl *ast.Ident, sig *funcSig) *symbol {
	sym := &symbol{decl: decl, isFunc: true, sig: sig}
	s.symbols[decl.Name] = sym
	return sym
}

// Check valida uma árvore produzida com sucesso pelo parser.
func Check(file *ast.File) []diagnostics.Diagnostic {
	_, ds := Analyze(file)
	return ds
}

// Analysis contém os valores constantes já convertidos e informações de emissão.
type Analysis struct {
	Integers    map[ast.Expr]int64
	Floats      map[ast.Expr]float64
	Strings     map[ast.Expr]string
	Booleans    map[ast.Expr]bool
	IntegerDiv  map[*ast.BinaryExpr]bool
	ScanTypes   map[*ast.Ident]string
	PrintsFloat bool
}

// Analyze valida e converte constantes numéricas para os tipos de destino.
// Consuma o resultado apenas na ausência de erros.
func Analyze(file *ast.File) (Analysis, []diagnostics.Diagnostic) {
	pkgScope := newScope(nil)
	c := checker{
		hasFmt:   file.Import != nil && file.Import.Value == "fmt",
		pkgScope: pkgScope,
		scope:    pkgScope,
		result: Analysis{
			Integers:   make(map[ast.Expr]int64),
			Floats:     make(map[ast.Expr]float64),
			Strings:    make(map[ast.Expr]string),
			Booleans:   make(map[ast.Expr]bool),
			IntegerDiv: make(map[*ast.BinaryExpr]bool),
			ScanTypes:  make(map[*ast.Ident]string),
		},
		collector: diagnostics.NewCollector(),
	}

	funcs := file.Funcs
	if len(funcs) == 0 && file.Main != nil {
		funcs = []*ast.FuncDecl{file.Main}
	}

	sigs := c.registerFunctions(funcs)
	for i, fn := range funcs {
		c.checkFunc(fn, sigs[i])
	}

	// Evita diagnósticos em cascata quando já houve um erro de tipo ou resolução.
	if !c.collector.HasErrors() {
		if c.hasFmt && !c.fmtUsed {
			c.error(ErrUnusedImport, file.Import.Pos(), `pacote "fmt" importado mas não utilizado`)
		}
		for _, sym := range c.variables {
			if !sym.used {
				c.error(ErrUnusedVariable, sym.decl.Pos(), fmt.Sprintf("variável %q declarada mas não utilizada", sym.decl.Name))
			}
		}
	}
	return c.result, c.collector.All()
}

type checker struct {
	hasFmt        bool
	fmtUsed       bool
	pkgScope      *scope
	scope         *scope
	variables     []*symbol
	loopDepth     int
	hasReturnType bool
	currentReturn valueType
	result        Analysis
	collector     *diagnostics.Collector
}

func (c *checker) error(code string, pos diagnostics.Position, message string) {
	c.collector.AddError(diagnostics.PhaseSemantic, code, pos, message)
}

func (c *checker) registerFunctions(funcs []*ast.FuncDecl) []*funcSig {
	sigs := make([]*funcSig, len(funcs))
	for i, fn := range funcs {
		sig := &funcSig{params: make([]valueType, len(fn.Params))}
		sigs[i] = sig
		name := fn.Name.Name
		if name == "main" && (len(fn.Params) > 0 || fn.ReturnType != nil) {
			c.error(ErrInvalidMainDecl, fn.Name.Pos(), "função main não deve ter parâmetros nem tipo de retorno")
		}
		if name == "_" {
			continue
		}
		if c.hasFmt && name == "fmt" {
			c.error(ErrFuncRedeclaration, fn.Name.Pos(), `nome "fmt" já declarado pela importação`)
			continue
		}
		if _, exists := c.pkgScope.lookupLocal(name); exists {
			c.error(ErrFuncRedeclaration, fn.Name.Pos(), fmt.Sprintf("função já declarada: %q", name))
			continue
		}
		c.pkgScope.defineFunc(fn.Name, sig)
	}
	for i, fn := range funcs {
		sig := sigs[i]
		for j, p := range fn.Params {
			sig.params[j] = c.declaredType(p.Type)
		}
		if fn.ReturnType != nil {
			sig.hasReturn = true
			sig.returnType = c.declaredType(fn.ReturnType)
		}
	}
	return sigs
}

func (c *checker) checkFunc(fn *ast.FuncDecl, sig *funcSig) {
	c.hasReturnType = sig.hasReturn
	c.currentReturn = sig.returnType
	c.loopDepth = 0
	c.withScope(func() {
		for i, p := range fn.Params {
			if p.Name.Name == "_" {
				continue
			}
			if _, exists := c.scope.lookupLocal(p.Name.Name); exists {
				c.error(ErrVarRedeclaration, p.Name.Pos(), fmt.Sprintf("nome já declarado: %q", p.Name.Name))
				continue
			}
			c.scope.define(p.Name, operand{typ: sig.params[i], typed: true})
		}
		c.stmts(fn.Body)
	})
	if sig.hasReturn && sig.returnType != invalidType && !isTerminatingList(fn.Body) {
		c.error(ErrMissingReturn, fn.Name.Pos(), fmt.Sprintf("função %q exige instrução de retorno final", fn.Name.Name))
	}
}

func isTerminatingList(stmts []ast.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	return isTerminating(stmts[len(stmts)-1])
}

func isTerminating(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BlockStmt:
		return isTerminatingList(s.Stmts)
	case *ast.IfStmt:
		return s.Else != nil && isTerminating(s.Then) && isTerminating(s.Else)
	case *ast.ForStmt:
		return s.Cond == nil && !hasLoopBreak(s.Body)
	default:
		return false
	}
}

func hasLoopBreak(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.BranchStmt:
		return s.Kind == token.BREAK
	case *ast.BlockStmt:
		for _, inner := range s.Stmts {
			if hasLoopBreak(inner) {
				return true
			}
		}
		return false
	case *ast.IfStmt:
		if hasLoopBreak(s.Then) {
			return true
		}
		return s.Else != nil && hasLoopBreak(s.Else)
	default:
		return false
	}
}

func (c *checker) withScope(fn func()) {
	prev := c.scope
	c.scope = newScope(prev)
	fn()
	c.scope = prev
}

func (c *checker) stmts(list []ast.Stmt) {
	for _, s := range list {
		c.stmt(s)
	}
}

func (c *checker) stmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		c.block(s)
	case *ast.IfStmt:
		c.ifStmt(s)
	case *ast.ForStmt:
		c.forStmt(s)
	case *ast.BranchStmt:
		c.branchStmt(s)
	case *ast.ReturnStmt:
		c.returnStmt(s)
	case *ast.CallStmt:
		c.call(s.Call, false)
	case *ast.ShortDecl:
		c.shortDecl(s)
	case *ast.VarDecl:
		c.varDecl(s)
	case *ast.ConstDecl:
		c.constDecl(s)
	case *ast.AssignStmt:
		c.assignment(s)
	case *ast.IncDecStmt:
		c.incDec(s)
	case *ast.PrintlnStmt:
		c.println(s)
	case *ast.ScanStmt:
		c.scan(s)
	}
}

func (c *checker) block(b *ast.BlockStmt) {
	c.withScope(func() {
		c.stmts(b.Stmts)
	})
}

func (c *checker) ifStmt(s *ast.IfStmt) {
	c.checkBoolCondition(s.Cond)
	c.block(s.Then)
	if s.Else != nil {
		c.stmt(s.Else)
	}
}

func (c *checker) forStmt(s *ast.ForStmt) {
	c.withScope(func() {
		if s.Init != nil {
			c.stmt(s.Init)
		}
		if s.Cond != nil {
			c.checkBoolCondition(s.Cond)
		}
		if s.Post != nil {
			c.stmt(s.Post)
		}
		c.loopDepth++
		c.block(s.Body)
		c.loopDepth--
	})
}

func (c *checker) branchStmt(s *ast.BranchStmt) {
	if c.loopDepth == 0 {
		c.error(ErrInvalidBranch, s.Pos(), fmt.Sprintf("%s fora de um laço for", s.Kind))
	}
}

func (c *checker) returnStmt(s *ast.ReturnStmt) {
	if !c.hasReturnType {
		if s.Value != nil {
			c.expr(s.Value)
			c.error(ErrInvalidReturn, s.Value.Pos(), "função sem retorno não pode retornar um valor")
		}
		return
	}
	if s.Value == nil {
		c.error(ErrInvalidReturn, s.Pos(), fmt.Sprintf("retorno exige valor de tipo %s", c.currentReturn))
		return
	}
	value := c.expr(s.Value)
	c.convert(s.Value, value, c.currentReturn, ErrInvalidReturn)
}

func (c *checker) call(n *ast.CallExpr, asValue bool) operand {
	argVals := make([]operand, len(n.Args))
	for i, arg := range n.Args {
		argVals[i] = c.expr(arg)
	}

	sym, ok := c.scope.lookup(n.Callee.Name)
	if !ok {
		switch {
		case n.Callee.Name == "_":
			c.error(ErrUndefinedName, n.Callee.Pos(), "o identificador em branco não pode ser usado como valor")
		case n.Callee.Name == "fmt" && c.hasFmt:
			c.error(ErrPackageAsValue, n.Callee.Pos(), "o pacote fmt não pode ser chamado diretamente")
		default:
			c.error(ErrUndefinedName, n.Callee.Pos(), fmt.Sprintf("nome não declarado: %q", n.Callee.Name))
		}
		return operand{}
	}

	if !sym.isFunc {
		if !sym.value.constant {
			sym.used = true
		}
		c.error(ErrNotFunction, n.Callee.Pos(), fmt.Sprintf("%q não é uma função", n.Callee.Name))
		return operand{}
	}

	if len(n.Args) != len(sym.sig.params) {
		c.error(ErrCallArity, n.Pos(), fmt.Sprintf("função %q espera %d argumentos, recebeu %d", n.Callee.Name, len(sym.sig.params), len(n.Args)))
		return operand{}
	}

	for i, arg := range n.Args {
		c.convert(arg, argVals[i], sym.sig.params[i], ErrInvalidArgument)
	}

	if !sym.sig.hasReturn {
		if asValue {
			c.error(ErrVoidValue, n.Pos(), fmt.Sprintf("chamada a %q não produz valor", n.Callee.Name))
		}
		return operand{}
	}
	return operand{typ: sym.sig.returnType, typed: true}
}

func (c *checker) checkBoolCondition(cond ast.Expr) {
	value := c.expr(cond)
	if value.typ == invalidType {
		return
	}
	if value.typ != boolType {
		c.error(ErrNonBoolCondition, cond.Pos(), fmt.Sprintf("condição deve ser bool, não %s", value.typ))
		return
	}
	c.assign(cond, value, boolType)
}

func (c *checker) shortDecl(s *ast.ShortDecl) {
	if len(s.Names) != len(s.Values) {
		c.reportArity(s.Define, len(s.Names), len(s.Values))
		// Registre os novos nomes sem tipo para evitar erros subsequentes
		// de nome não declarado decorrentes apenas da aridade inválida.
		for _, name := range s.Names {
			if _, exists := c.scope.lookupLocal(name.Name); name.Name != "_" && !exists {
				c.declareVariable(name, invalidType)
			}
		}
		return
	}
	seen := make(map[string]bool)
	newTypes := make(map[*ast.Ident]valueType)
	badTarget := false
	for i, name := range s.Names {
		rhs := s.Values[i]
		value := c.expr(rhs)
		if name.Name == "_" {
			c.assign(rhs, value, value.typ)
			continue
		}
		if seen[name.Name] {
			c.error(ErrShortDuplicate, name.Pos(), fmt.Sprintf("nome repetido na declaração curta: %q", name.Name))
			badTarget = true
			continue
		}
		seen[name.Name] = true
		if existing, exists := c.scope.lookupLocal(name.Name); exists {
			if existing.value.constant {
				c.error(ErrAssignConst, name.Pos(), fmt.Sprintf("não é possível atribuir à constante %q", name.Name))
				badTarget = true
			} else {
				c.convert(rhs, value, existing.value.typ, ErrInvalidAssignment)
			}
			continue
		}
		newTypes[name] = c.assign(rhs, value, value.typ)
	}
	if len(newTypes) == 0 && !badTarget {
		c.error(ErrShortRedeclaration, s.Pos(), "a declaração curta não introduz uma variável nova")
	}
	// Todos os inicializadores enxergam apenas os nomes anteriores.
	for _, name := range s.Names {
		if typ, ok := newTypes[name]; ok {
			c.declareVariable(name, typ)
		}
	}
}

func (c *checker) declareVariable(name *ast.Ident, typ valueType) {
	sym := c.scope.define(name, operand{typ: typ, typed: true})
	c.variables = append(c.variables, sym)
}

func (c *checker) varDecl(s *ast.VarDecl) {
	name, typ := s.Name.Name, invalidType
	if s.Type != nil {
		typ = c.declaredType(s.Type)
	}
	_, exists := c.scope.lookupLocal(name)
	if exists {
		c.error(ErrVarRedeclaration, s.Name.Pos(), fmt.Sprintf("nome já declarado: %q", name))
	}
	if s.Value != nil {
		value := c.expr(s.Value)
		if s.Type == nil {
			typ = value.typ
		}
		typ = c.assign(s.Value, value, typ)
	}
	if name != "_" && !exists {
		c.declareVariable(s.Name, typ)
	}
}

func (c *checker) declaredType(name *ast.Ident) valueType {
	typ := valueType(name.Name)
	_, shadowed := c.scope.lookup(name.Name)
	switch typ {
	case intType, floatType, boolType, stringType:
	default:
		typ = invalidType
	}
	if shadowed || typ == invalidType {
		c.error(ErrInvalidVarType, name.Pos(), fmt.Sprintf("tipo indisponível: %q", name.Name))
		return invalidType
	}
	return typ
}

func (c *checker) constDecl(s *ast.ConstDecl) {
	name := s.Name.Name
	_, exists := c.scope.lookupLocal(name)
	if exists {
		c.error(ErrConstRedeclaration, s.Name.Pos(), fmt.Sprintf("nome já declarado: %q", name))
	}
	value := c.expr(s.Value)
	if value.typ != invalidType && !value.constant {
		c.error(ErrNonConstant, s.Value.Pos(), "inicializador deve ser uma expressão constante")
		value = operand{}
	}
	if s.Type != nil {
		switch c.assign(s.Value, value, c.declaredType(s.Type)) {
		case intType:
			value = operand{typ: intType, typed: true, constant: true,
				integer: big.NewInt(c.result.Integers[s.Value])}
		case floatType:
			value = operand{typ: floatType, typed: true, constant: true,
				decimal: new(big.Rat).SetFloat64(c.result.Floats[s.Value])}
		case stringType, boolType:
			value.typed = true
		default:
			value = operand{}
		}
	}
	if name != "_" && !exists {
		c.scope.define(s.Name, value)
	}
}

func (c *checker) reportArity(pos diagnostics.Position, targets, values int) {
	c.error(ErrAssignmentArity, pos, fmt.Sprintf("%d destinos para %d valores", targets, values))
}

func (c *checker) assignment(s *ast.AssignStmt) {
	if len(s.Names) != len(s.Values) {
		c.reportArity(s.Equal, len(s.Names), len(s.Values))
		return
	}
	for i, name := range s.Names {
		rhs := s.Values[i]
		value := c.expr(rhs)
		if name.Name == "_" {
			c.assign(rhs, value, value.typ)
			continue
		}
		dest, ok := c.scope.lookup(name.Name)
		if !ok {
			c.error(ErrUndefinedName, name.Pos(), fmt.Sprintf("destino não é uma variável declarada: %q", name.Name))
		} else if dest.isFunc {
			c.error(ErrInvalidAssignment, name.Pos(), fmt.Sprintf("não é possível atribuir à função %q", name.Name))
		} else if dest.value.constant {
			c.error(ErrAssignConst, name.Pos(), fmt.Sprintf("não é possível atribuir à constante %q", name.Name))
		} else {
			c.convert(rhs, value, dest.value.typ, ErrInvalidAssignment)
		}
	}
}

func (c *checker) incDec(s *ast.IncDecStmt) {
	// ++ e -- leem o valor anterior antes de gravar o novo valor.
	value := c.expr(s.Name)
	switch {
	case value.typ == invalidType:
		return
	case !isNumeric(value.typ):
		c.error(ErrInvalidOperands, s.Pos(), fmt.Sprintf("operador %s exige variável numérica, não %s", s.Op, value.typ))
	case value.constant:
		c.error(ErrAssignConst, s.Pos(), fmt.Sprintf("não é possível alterar a constante %q", s.Name.Name))
	}
}

func (c *checker) println(s *ast.PrintlnStmt) {
	if _, shadowed := c.scope.lookup("fmt"); shadowed {
		c.error(ErrNotPackage, s.Pos(), "fmt é uma variável local, não um pacote")
	} else if !c.hasFmt {
		c.error(ErrMissingFmtImport, s.Pos(), `fmt.Println requer import "fmt"`)
	} else {
		c.fmtUsed = true
	}
	for _, arg := range s.Args {
		value := c.expr(arg)
		if c.assign(arg, value, value.typ) == floatType {
			c.result.PrintsFloat = true
		}
	}
}

func (c *checker) scan(s *ast.ScanStmt) {
	scanName := "Scan"
	if s.Line {
		scanName = "Scanln"
	}
	if _, shadowed := c.scope.lookup("fmt"); shadowed {
		c.error(ErrNotPackage, s.Pos(), "fmt é uma variável local, não um pacote")
	} else if !c.hasFmt {
		c.error(ErrMissingFmtImport, s.Pos(), fmt.Sprintf(`fmt.%s requer import "fmt"`, scanName))
	} else {
		c.fmtUsed = true
	}
	for _, target := range s.Targets {
		if target.Name == "_" {
			c.error(ErrUndefinedName, target.Pos(), "o identificador em branco não pode ser usado como destino de leitura")
			continue
		}
		dest, ok := c.scope.lookup(target.Name)
		if !ok {
			c.error(ErrUndefinedName, target.Pos(), fmt.Sprintf("destino não é uma variável declarada: %q", target.Name))
			continue
		}
		if dest.isFunc {
			c.error(ErrInvalidAssignment, target.Pos(), fmt.Sprintf("não é possível atribuir à função %q", target.Name))
			continue
		}
		if dest.value.constant {
			c.error(ErrAssignConst, target.Pos(), fmt.Sprintf("não é possível atribuir à constante %q", target.Name))
			continue
		}
		dest.used = true
		c.result.ScanTypes[target] = string(dest.value.typ)
	}
}

type operand struct {
	typed    bool
	constant bool
	typ      valueType
	integer  *big.Int // nil para valores que não são constantes inteiras
	decimal  *big.Rat // nil para valores que não são constantes decimais
	str      string
	boolean  bool
}

func (c *checker) assign(e ast.Expr, value operand, target valueType) valueType {
	return c.convert(e, value, target, ErrInvalidInitializer)
}

func (c *checker) convert(e ast.Expr, value operand, target valueType, code string) valueType {
	if value.typ == invalidType || target == invalidType {
		return invalidType
	}
	switch {
	case value.typed && value.typ != target:
		// Só constantes sem tipo admitem conversão implícita de tipo.
	case target == intType:
		if value.decimal != nil && value.decimal.IsInt() {
			value = operand{typ: intType, integer: value.decimal.Num()}
		}
		if value.typ == intType {
			return c.asInt64(e, value)
		}
	case target == floatType:
		decimal := value.decimal
		if value.integer != nil {
			decimal = new(big.Rat).SetInt(value.integer)
		}
		if decimal != nil {
			f, _ := decimal.Float64()
			if math.IsInf(f, 0) {
				c.error(ErrFloatOverflow, e.Pos(), "constante fora do intervalo de float64")
				return invalidType
			}
			c.result.Floats[e] = f
			return floatType
		}
	}
	if value.typ == target {
		if value.constant {
			switch target {
			case stringType:
				c.result.Strings[e] = value.str
			case boolType:
				c.result.Booleans[e] = value.boolean
			}
		}
		return target
	}
	c.error(code, e.Pos(), fmt.Sprintf("valor de tipo %s não pode ser atribuído a %s", value.typ, target))
	return invalidType
}

func (c *checker) asInt64(e ast.Expr, value operand) valueType {
	if value.integer != nil {
		if !value.integer.IsInt64() {
			c.error(ErrIntegerOverflow, e.Pos(),
				fmt.Sprintf("constante inteira %s fora do intervalo de int de 64 bits", value.integer))
			return invalidType
		}
		c.result.Integers[e] = value.integer.Int64()
	}
	return value.typ
}

func (c *checker) intConstant(value *big.Int, pos diagnostics.Position) operand {
	if value.BitLen() > constantPrecision {
		c.error(ErrIntegerOverflow, pos, "constante inteira excede a precisão de 512 bits")
		return operand{}
	}
	return operand{typ: intType, integer: value, constant: true}
}

func (c *checker) expr(e ast.Expr) operand {
	switch n := e.(type) {
	case *ast.IntLit:
		value, ok := new(big.Int).SetString(n.Text, 0)
		if !ok {
			c.error(ErrInvalidInteger, n.Pos(), fmt.Sprintf("literal inteiro %q inválido", n.Text))
			return operand{}
		}
		return c.intConstant(value, n.Pos())
	case *ast.StringLit:
		return operand{typ: stringType, constant: true, str: n.Value}
	case *ast.BoolLit:
		return operand{typ: boolType, constant: true, boolean: n.Value}
	case *ast.FloatLit:
		value, ok := new(big.Rat).SetString(n.Text)
		if !ok {
			c.error(ErrInvalidInitializer, n.Pos(), fmt.Sprintf("literal decimal inválido: %q", n.Text))
			return operand{}
		}
		return operand{typ: floatType, decimal: value, constant: true}
	case *ast.Ident:
		if sym, ok := c.scope.lookup(n.Name); ok {
			if sym.isFunc {
				c.error(ErrFuncAsValue, n.Pos(), fmt.Sprintf("a função %q deve ser chamada", n.Name))
				return operand{}
			}
			if !sym.value.constant {
				sym.used = true
			}
			return sym.value
		}
		switch {
		case n.Name == "_":
			c.error(ErrUndefinedName, n.Pos(), "o identificador em branco não pode ser usado como valor")
		case n.Name == "fmt" && c.hasFmt:
			c.error(ErrPackageAsValue, n.Pos(), "o pacote fmt não pode ser usado como valor")
		default:
			c.error(ErrUndefinedName, n.Pos(), fmt.Sprintf("nome não declarado: %q", n.Name))
		}
	case *ast.CallExpr:
		return c.call(n, true)
	case *ast.ParenExpr:
		return c.expr(n.Inner)
	case *ast.UnaryExpr:
		return c.unary(n)
	case *ast.BinaryExpr:
		return c.binary(n)
	}
	return operand{}
}
