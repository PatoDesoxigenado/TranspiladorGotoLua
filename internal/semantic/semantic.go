// Package semantic valida nomes e tipos no subconjunto aceito pelo parser.
package semantic

import (
	"fmt"
	"math"
	"math/big"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/diagnostics"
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
)

type valueType string

const (
	invalidType valueType = ""
	intType     valueType = "int"
	stringType  valueType = "string"
	boolType    valueType = "bool"
	floatType   valueType = "float64"
)

type symbol struct {
	decl  *ast.Ident
	value operand
	used  bool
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
	PrintsFloat bool
}

// Analyze valida e converte constantes numéricas para os tipos de destino.
// Consuma o resultado apenas na ausência de erros.
func Analyze(file *ast.File) (Analysis, []diagnostics.Diagnostic) {
	c := checker{
		hasFmt: file.Import != nil && file.Import.Value == "fmt",
		scope:  newScope(nil),
		result: Analysis{
			Integers:   make(map[ast.Expr]int64),
			Floats:     make(map[ast.Expr]float64),
			Strings:    make(map[ast.Expr]string),
			Booleans:   make(map[ast.Expr]bool),
			IntegerDiv: make(map[*ast.BinaryExpr]bool),
		},
		collector: diagnostics.NewCollector(),
	}
	c.stmts(file.Main.Body)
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
	hasFmt    bool
	fmtUsed   bool
	scope     *scope
	variables []*symbol
	result    Analysis
	collector *diagnostics.Collector
}

func (c *checker) error(code string, pos diagnostics.Position, message string) {
	c.collector.AddError(diagnostics.PhaseSemantic, code, pos, message)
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
	case *ast.ParenExpr:
		return c.expr(n.Inner)
	case *ast.UnaryExpr:
		return c.unary(n)
	case *ast.BinaryExpr:
		return c.binary(n)
	}
	return operand{}
}
