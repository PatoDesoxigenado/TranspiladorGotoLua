// Package ast define a árvore sintática do subconjunto Go aceito pelo parser.
package ast

import (
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/token"
)

// Node expõe a posição inicial de um nó no código-fonte.
type Node interface {
	Pos() diagnostics.Position
}

type Stmt interface {
	Node
	stmt()
}

type Expr interface {
	Node
	expr()
}

type File struct {
	At      diagnostics.Position
	Package *Ident
	Import  *StringLit // nil quando não há importação
	Funcs   []*FuncDecl
	Main    *FuncDecl
}

type Param struct {
	Name *Ident
	Type *Ident
}

type FuncDecl struct {
	At         diagnostics.Position
	Name       *Ident
	Params     []Param
	ReturnType *Ident
	Body       []Stmt
}

type ShortDecl struct {
	Names  []*Ident
	Define diagnostics.Position
	Values []Expr
}

type VarDecl struct {
	At    diagnostics.Position
	Name  *Ident
	Type  *Ident // nil para tipo inferido do inicializador
	Value Expr   // nil para inicialização com o valor zero
}

type ConstDecl struct {
	At    diagnostics.Position
	Name  *Ident
	Type  *Ident // nil para uma constante sem tipo explícito
	Value Expr
}

type AssignStmt struct {
	Names  []*Ident
	Equal  diagnostics.Position
	Values []Expr
}

type IncDecStmt struct {
	Name  *Ident
	Op    token.TokenType
	OpPos diagnostics.Position
}

type PrintlnStmt struct {
	At   diagnostics.Position
	Args []Expr
}

type ScanStmt struct {
	At      diagnostics.Position
	Line    bool // true para fmt.Scanln, false para fmt.Scan
	Targets []*Ident
}

type BlockStmt struct {
	At    diagnostics.Position
	Stmts []Stmt
}

type IfStmt struct {
	At   diagnostics.Position
	Cond Expr
	Then *BlockStmt
	Else Stmt
}

type ForStmt struct {
	At   diagnostics.Position
	Init Stmt
	Cond Expr
	Post Stmt
	Body *BlockStmt
}

type BranchStmt struct {
	At   diagnostics.Position
	Kind token.TokenType
}

type ReturnStmt struct {
	At    diagnostics.Position
	Value Expr
}

type CallExpr struct {
	Callee *Ident
	LParen diagnostics.Position
	Args   []Expr
}

type CallStmt struct {
	Call *CallExpr
}

type Ident struct {
	At   diagnostics.Position
	Name string
}

type IntLit struct {
	At   diagnostics.Position
	Text string // grafia original, sem limite de tamanho numérico
}

type StringLit struct {
	At    diagnostics.Position
	Value string // conteúdo decodificado pelo lexer
}

type BoolLit struct {
	At    diagnostics.Position
	Value bool
}

type FloatLit struct {
	At   diagnostics.Position
	Text string
}

type BinaryExpr struct {
	Left, Right Expr
	Op          token.TokenType
	OpPos       diagnostics.Position
}

type UnaryExpr struct {
	Op    token.TokenType
	OpPos diagnostics.Position
	Value Expr
}

type ParenExpr struct {
	At    diagnostics.Position
	Inner Expr
}

func (n *File) Pos() diagnostics.Position        { return n.At }
func (n *FuncDecl) Pos() diagnostics.Position    { return n.At }
func (n *ShortDecl) Pos() diagnostics.Position   { return n.Names[0].Pos() }
func (n *VarDecl) Pos() diagnostics.Position     { return n.At }
func (n *ConstDecl) Pos() diagnostics.Position   { return n.At }
func (n *AssignStmt) Pos() diagnostics.Position  { return n.Names[0].Pos() }
func (n *IncDecStmt) Pos() diagnostics.Position  { return n.Name.Pos() }
func (n *PrintlnStmt) Pos() diagnostics.Position { return n.At }
func (n *ScanStmt) Pos() diagnostics.Position    { return n.At }
func (n *BlockStmt) Pos() diagnostics.Position   { return n.At }
func (n *IfStmt) Pos() diagnostics.Position      { return n.At }
func (n *ForStmt) Pos() diagnostics.Position     { return n.At }
func (n *BranchStmt) Pos() diagnostics.Position  { return n.At }
func (n *ReturnStmt) Pos() diagnostics.Position  { return n.At }
func (n *CallStmt) Pos() diagnostics.Position    { return n.Call.Pos() }
func (n *CallExpr) Pos() diagnostics.Position    { return n.Callee.Pos() }
func (n *Ident) Pos() diagnostics.Position       { return n.At }
func (n *IntLit) Pos() diagnostics.Position      { return n.At }
func (n *StringLit) Pos() diagnostics.Position   { return n.At }
func (n *BoolLit) Pos() diagnostics.Position     { return n.At }
func (n *FloatLit) Pos() diagnostics.Position    { return n.At }
func (n *BinaryExpr) Pos() diagnostics.Position  { return n.Left.Pos() }
func (n *UnaryExpr) Pos() diagnostics.Position   { return n.OpPos }
func (n *ParenExpr) Pos() diagnostics.Position   { return n.At }

func (*ShortDecl) stmt()   {}
func (*VarDecl) stmt()     {}
func (*ConstDecl) stmt()   {}
func (*AssignStmt) stmt()  {}
func (*IncDecStmt) stmt()  {}
func (*PrintlnStmt) stmt() {}
func (*ScanStmt) stmt()    {}
func (*BlockStmt) stmt()   {}
func (*IfStmt) stmt()      {}
func (*ForStmt) stmt()     {}
func (*BranchStmt) stmt()  {}
func (*ReturnStmt) stmt()  {}
func (*CallStmt) stmt()    {}

func (*Ident) expr()      {}
func (*IntLit) expr()     {}
func (*StringLit) expr()  {}
func (*BoolLit) expr()    {}
func (*FloatLit) expr()   {}
func (*BinaryExpr) expr() {}
func (*UnaryExpr) expr()  {}
func (*ParenExpr) expr()  {}
func (*CallExpr) expr()   {}
