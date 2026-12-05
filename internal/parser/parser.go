// Package parser analisa a sintaxe do subconjunto Go aceito pelo transpilador.
package parser

import (
	"fmt"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/lexer"
	"TranspiladorGotoLua/internal/token"
)

const ErrUnexpectedToken = "UNEXPECTED_TOKEN"

// Parse usa os tokens do lexer, incluindo os pontos-e-vírgulas inseridos.
// Retorna nil para a árvore em caso de erro léxico ou sintático. A análise
// sintática para no primeiro erro e não valida tipos ou resolução de nomes.
func Parse(file, src string) (*ast.File, []diagnostics.Diagnostic) {
	collector := diagnostics.NewCollector()
	tokens, _ := lexer.New(file, src, collector, nil).Tokenize()
	if collector.HasErrors() {
		return nil, collector.All()
	}
	p := parser{tokens: tokens, collector: collector}
	tree := p.file()
	if p.failed {
		return nil, collector.All()
	}
	return tree, collector.All()
}

type parser struct {
	tokens    []token.Token
	index     int
	collector *diagnostics.Collector
	failed    bool
}

func (p *parser) current() token.Token { return p.tokens[p.index] }

func (p *parser) take() token.Token {
	t := p.current()
	if t.Type != token.EOF {
		p.index++
	}
	return t
}

func (p *parser) accept(kind token.TokenType) bool {
	if p.failed || p.current().Type != kind {
		return false
	}
	p.take()
	return true
}

func (p *parser) expect(kind token.TokenType) token.Token {
	t := p.current()
	if !p.accept(kind) {
		p.unexpected(string(kind))
	}
	return t
}

func (p *parser) expectLiteral(kind token.TokenType, value string) token.Token {
	t := p.current()
	if !p.failed && t.Type == kind && t.Literal == value {
		return p.take()
	}
	p.unexpected(fmt.Sprintf("%q", value))
	return t
}

func (p *parser) unexpected(expected string) {
	if p.failed {
		return
	}
	p.failed = true
	t := p.current()
	found := fmt.Sprintf("%q", t.Literal)
	if t.Type == token.EOF {
		found = "fim do arquivo"
	} else if t.Type == token.SEMICOLON && t.Synthetic {
		found = "';' inserido automaticamente"
	}
	p.collector.AddError(diagnostics.PhaseSyntactic, ErrUnexpectedToken, t.Pos,
		fmt.Sprintf("esperado %s, encontrado %s", expected, found))
}

func (p *parser) file() *ast.File {
	start := p.expect(token.PACKAGE)
	name := p.expectLiteral(token.IDENT, "main")
	p.expect(token.SEMICOLON)
	f := &ast.File{At: start.Pos, Package: ident(name)}
	if p.accept(token.IMPORT) {
		path := p.expectLiteral(token.STRING, "fmt")
		f.Import = &ast.StringLit{At: path.Pos, Value: path.Literal}
		p.expect(token.SEMICOLON)
	}
	f.Main = p.main()
	p.expect(token.SEMICOLON) // o lexer insere ';' também antes de EOF
	p.expect(token.EOF)
	return f
}

func (p *parser) main() *ast.FuncDecl {
	start := p.expect(token.FUNC)
	name := p.expectLiteral(token.IDENT, "main")
	p.expect(token.LPAREN)
	p.expect(token.RPAREN)
	body := p.block()
	return &ast.FuncDecl{At: start.Pos, Name: ident(name), Body: body.Stmts}
}

func (p *parser) block() *ast.BlockStmt {
	open := p.expect(token.LBRACE)
	b := &ast.BlockStmt{At: open.Pos}
	for !p.failed && p.current().Type != token.RBRACE && p.current().Type != token.EOF {
		if p.accept(token.SEMICOLON) {
			continue // instrução vazia
		}
		b.Stmts = append(b.Stmts, p.statement())
		if p.current().Type != token.RBRACE {
			p.expect(token.SEMICOLON)
		}
	}
	p.expect(token.RBRACE)
	return b
}

func (p *parser) ifStmt() *ast.IfStmt {
	start := p.expect(token.IF)
	cond := p.expression(1)
	thenBlock := p.block()
	stmt := &ast.IfStmt{
		At:   start.Pos,
		Cond: cond,
		Then: thenBlock,
	}
	if p.accept(token.ELSE) {
		if p.current().Type == token.IF {
			stmt.Else = p.ifStmt()
		} else {
			stmt.Else = p.block()
		}
	}
	return stmt
}

func (p *parser) statement() ast.Stmt {
	switch p.current().Type {
	case token.LBRACE:
		return p.block()
	case token.IF:
		return p.ifStmt()
	case token.CONST:
		start := p.take()
		d := &ast.ConstDecl{At: start.Pos, Name: ident(p.expect(token.IDENT))}
		if p.current().Type == token.IDENT {
			d.Type = ident(p.take())
		}
		p.expect(token.ASSIGN)
		d.Value = p.expression(1)
		return d
	case token.VAR:
		start := p.take()
		d := &ast.VarDecl{
			At:   start.Pos,
			Name: ident(p.expect(token.IDENT)),
		}
		if p.current().Type != token.ASSIGN {
			d.Type = ident(p.expect(token.IDENT))
		}
		if p.accept(token.ASSIGN) {
			d.Value = p.expression(1)
		}
		return d
	}
	name := p.expect(token.IDENT)
	switch p.current().Type {
	case token.INC, token.DEC:
		op := p.take()
		return &ast.IncDecStmt{Name: ident(name), Op: op.Type, OpPos: op.Pos}
	case token.DEFINE, token.ASSIGN, token.COMMA:
		names := []*ast.Ident{ident(name)}
		for p.accept(token.COMMA) {
			names = append(names, ident(p.expect(token.IDENT)))
		}
		op := p.current()
		if p.accept(token.DEFINE) {
			return &ast.ShortDecl{Names: names, Define: op.Pos, Values: p.expressionList()}
		}
		p.expect(token.ASSIGN)
		return &ast.AssignStmt{Names: names, Equal: op.Pos, Values: p.expressionList()}
	}
	if name.Literal != "fmt" || p.current().Type != token.DOT {
		p.unexpected("':='")
		return nil
	}
	p.expect(token.DOT)
	p.expectLiteral(token.IDENT, "Println")
	p.expect(token.LPAREN)
	call := &ast.PrintlnStmt{At: name.Pos}
	for !p.failed && p.current().Type != token.RPAREN {
		call.Args = append(call.Args, p.expression(1))
		if !p.accept(token.COMMA) {
			break
		}
	}
	p.expect(token.RPAREN)
	return call
}

func (p *parser) expressionList() []ast.Expr {
	values := []ast.Expr{p.expression(1)}
	for p.accept(token.COMMA) {
		values = append(values, p.expression(1))
	}
	return values
}

func precedence(kind token.TokenType) int {
	switch kind {
	case token.OR:
		return 1
	case token.AND:
		return 2
	case token.EQ, token.NEQ, token.LT, token.LTE, token.GT, token.GTE:
		return 3
	case token.PLUS, token.MINUS:
		return 4
	case token.ASTERISK, token.SLASH, token.PERCENT:
		return 5
	default:
		return 0
	}
}

func (p *parser) expression(minPrecedence int) ast.Expr {
	left := p.unary()
	for !p.failed && precedence(p.current().Type) >= minPrecedence {
		op := p.take()
		// Excluir a mesma precedência à direita torna o operador associativo à esquerda.
		right := p.expression(precedence(op.Type) + 1)
		left = &ast.BinaryExpr{Left: left, Right: right, Op: op.Type, OpPos: op.Pos}
	}
	return left
}

func (p *parser) unary() ast.Expr {
	if !p.failed {
		switch p.current().Type {
		case token.NOT, token.PLUS, token.MINUS:
			op := p.take()
			return &ast.UnaryExpr{Op: op.Type, OpPos: op.Pos, Value: p.unary()}
		}
	}
	return p.primary()
}

func (p *parser) primary() ast.Expr {
	if p.failed {
		return nil
	}
	t := p.current()
	switch t.Type {
	case token.IDENT:
		p.take()
		return ident(t)
	case token.INT:
		p.take()
		return &ast.IntLit{At: t.Pos, Text: t.Literal}
	case token.FLOAT:
		p.take()
		return &ast.FloatLit{At: t.Pos, Text: t.Literal}
	case token.TRUE, token.FALSE:
		p.take()
		return &ast.BoolLit{At: t.Pos, Value: t.Type == token.TRUE}
	case token.STRING:
		p.take()
		return &ast.StringLit{At: t.Pos, Value: t.Literal}
	case token.LPAREN:
		p.take()
		inner := p.expression(1)
		p.expect(token.RPAREN)
		return &ast.ParenExpr{At: t.Pos, Inner: inner}
	default:
		p.unexpected("expressão")
		return nil
	}
}

func ident(t token.Token) *ast.Ident { return &ast.Ident{At: t.Pos, Name: t.Literal} }
