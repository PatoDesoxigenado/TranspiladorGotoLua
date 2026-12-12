package parser_test

import (
	goast "go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"strings"
	"testing"

	"TranspiladorGotoLua/internal/ast"
	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/parser"
	"TranspiladorGotoLua/internal/token"
)

func TestProgramAndSemicolons(t *testing.T) {
	for _, src := range []string{
		"package main\nimport \"fmt\"\nfunc main() {\nx := 1 /* newline\n */ fmt.Println(x, \"a\\nb\")\n}",
		`package main; import "fmt"; func main() { x := 1; fmt.Println(x, "a\nb") };`,
	} {
		file, diags := parser.Parse("test.go", src)
		if file == nil || len(diags) != 0 {
			t.Fatalf("Parse: %v", diags)
		}
		if file.Package.Name != "main" || file.Import.Value != "fmt" || file.Main.Name.Name != "main" || len(file.Main.Body) != 2 {
			t.Fatalf("unexpected file: %#v", file)
		}
		decl := file.Main.Body[0].(*ast.ShortDecl)
		call := file.Main.Body[1].(*ast.PrintlnStmt)
		if len(decl.Names) != 1 || len(decl.Values) != 1 || decl.Names[0].Name != "x" || decl.Values[0].(*ast.IntLit).Text != "1" ||
			len(call.Args) != 2 || call.Args[0].(*ast.Ident).Name != "x" || call.Args[1].(*ast.StringLit).Value != "a\nb" {
			t.Fatalf("unexpected body: %#v, %#v", decl, call)
		}
	}
	if file, diags := parser.Parse("test.go", "package main\nfunc main() {}"); file == nil || file.Import != nil || len(diags) != 0 {
		t.Fatalf("unexpected result without import: %v, %v", file, diags)
	}
}

func TestExpressionGrouping(t *testing.T) {
	for _, expr := range []string{"1 + 2 * 3", "10 - 3 - 2", "(x + 2) * (3 - 4)", "1 * 2 * 3 + 4 - 5", "1 +\n2", "!x || y && -1 + +2*3/4%5 <= 6", "1 == 2 != 3 < 4 >= 5 > 6"} {
		t.Run(expr, func(t *testing.T) {
			src := "package main\nfunc main() { x := " + expr + " }"
			file, diags := parser.Parse("test.go", src)
			if file == nil || len(diags) != 0 {
				t.Fatalf("Parse: %v", diags)
			}
			reference, err := goparser.ParseFile(gotoken.NewFileSet(), "test.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			want := goShape(reference.Decls[0].(*goast.FuncDecl).Body.List[0].(*goast.AssignStmt).Rhs[0])
			got := shape(file.Main.Body[0].(*ast.ShortDecl).Values[0])
			if got != want {
				t.Fatalf("grouping: got %s; want %s", got, want)
			}
		})
	}
}

func TestRejectsUnsupportedOrMalformedSyntax(t *testing.T) {
	for _, tt := range []struct {
		src       string
		phase     diagnostics.Phase
		line, col int
	}{
		{"package other\nfunc main() {}", diagnostics.PhaseSyntactic, 1, 9},
		{"package main\nimport \"os\"\nfunc main() {}", diagnostics.PhaseSyntactic, 2, 8},
		{"package main\nfunc main() { x, := 1, 2 }", diagnostics.PhaseSyntactic, 2, 18},
		{"package main\nfunc main() { x := y++ }", diagnostics.PhaseSyntactic, 2, 21},
		{"package main\nfunc main() { var x }", diagnostics.PhaseSyntactic, 2, 21},
		{"package main\nfunc main() { x := 1 / }", diagnostics.PhaseSyntactic, 2, 24},
		{"package main\nfunc main() { fmt.Printf(x) }", diagnostics.PhaseSyntactic, 2, 19},
		{"package main\nfunc main() { fmt.Println(x\n) }", diagnostics.PhaseSyntactic, 2, 28},
		{"package main\nfunc main() { x := 1 y := 2 }", diagnostics.PhaseSyntactic, 2, 22},
		{"package main\nfunc main() { x := \"\\q\" }", diagnostics.PhaseLexical, 2, 21},
		{"package main\nfunc main() {\n", diagnostics.PhaseSyntactic, 3, 1},
		{"package main\nfunc f(x) {}\nfunc main() {}", diagnostics.PhaseSyntactic, 2, 9},
		{"package main\nfunc f() (int, bool) {}\nfunc main() {}", diagnostics.PhaseSyntactic, 2, 10},
		{"package main\nfunc main() { return 1, 2 }", diagnostics.PhaseSyntactic, 2, 23},
		{"package main\nfunc main() {\nfor x < 10\n{\n}\n}", diagnostics.PhaseSyntactic, 3, 11},
		{"package main\nfunc main() {\nfor i := 0; i < 10; i++\n{\n}\n}", diagnostics.PhaseSyntactic, 3, 24},
		{"package main\nfunc main() { for i := 0; i < 10; j := 1 {} }", diagnostics.PhaseSyntactic, 2, 37},
		{"package main\nfunc main() { for var i int = 0; i < 10; i++ {} }", diagnostics.PhaseSyntactic, 2, 19},
		{"package main\nfunc main() { for (i := 0; i < 10; i++) {} }", diagnostics.PhaseSyntactic, 2, 22},
		{"package main\nfunc main() {\nif x > 0\n{\n}\n}", diagnostics.PhaseSyntactic, 3, 9},
		{"package main\nfunc main() {\nif true {\n}\nelse {\n}\n}", diagnostics.PhaseSyntactic, 5, 1},
		{"package main\nfunc main() { if { } }", diagnostics.PhaseSyntactic, 2, 18},
		{"package main\nfunc main() { if true {} else x = 1 }", diagnostics.PhaseSyntactic, 2, 31},
		{"package main\nfunc main() { if true {} x := 1 }", diagnostics.PhaseSyntactic, 2, 26},
	} {
		t.Run(tt.src, func(t *testing.T) {
			file, diags := parser.Parse("test.go", tt.src)
			if file != nil || len(diags) != 1 {
				t.Fatalf("got file %v and diagnostics %v", file, diags)
			}
			d := diags[0]
			lineStart := 0
			for line := 1; line < tt.line; line++ {
				lineStart += strings.IndexByte(tt.src[lineStart:], '\n') + 1
			}
			want := diagnostics.Position{File: "test.go", Line: tt.line, Column: tt.col, Offset: lineStart + tt.col - 1}
			if d.Phase != tt.phase || d.Severity != diagnostics.SeverityError || d.Pos != want {
				t.Fatalf("got %#v; want %s at %#v", d, tt.phase, want)
			}
		})
	}
}

func TestIncDecStatements(t *testing.T) {
	file, ds := parser.Parse("test.go", "package main\nfunc main() {\ni++\nf--\n}")
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	inc, dec := file.Main.Body[0].(*ast.IncDecStmt), file.Main.Body[1].(*ast.IncDecStmt)
	if inc.Name.Name != "i" || inc.Op != token.INC || inc.OpPos.Column != 2 ||
		dec.Name.Name != "f" || dec.Op != token.DEC || dec.Pos().Line != 4 {
		t.Fatalf("unexpected statements: %#v %#v", inc, dec)
	}
}

func TestConstAndAssignment(t *testing.T) {
	file, ds := parser.Parse("test.go", "package main\nfunc main() {\nconst n = 1\nconst s string = \"a\"\na, b = b, a\n}")
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	n := file.Main.Body[0].(*ast.ConstDecl)
	s := file.Main.Body[1].(*ast.ConstDecl)
	a := file.Main.Body[2].(*ast.AssignStmt)
	if n.Type != nil || n.Name.Name != "n" || s.Type.Name != "string" ||
		len(a.Names) != 2 || a.Names[1].Name != "b" || len(a.Values) != 2 || a.Values[0].(*ast.Ident).Name != "b" {
		t.Fatalf("unexpected AST: %#v %#v %#v", n, s, a)
	}
}

func TestTypedVarAndLiterals(t *testing.T) {
	file, ds := parser.Parse("test.go", "package main\nfunc main() {\nvar x int\nvar f float64 = .5\nvar b bool = true\nvar i = 1\na, c := i, 2\n}")
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	x := file.Main.Body[0].(*ast.VarDecl)
	f := file.Main.Body[1].(*ast.VarDecl)
	b := file.Main.Body[2].(*ast.VarDecl)
	i := file.Main.Body[3].(*ast.VarDecl)
	d := file.Main.Body[4].(*ast.ShortDecl)
	if x.Type.Name != "int" || x.Value != nil || x.Pos().Line != 3 ||
		f.Value.(*ast.FloatLit).Text != ".5" || !b.Value.(*ast.BoolLit).Value || i.Type != nil || i.Value.(*ast.IntLit).Text != "1" {
		t.Fatalf("unexpected declarations: %#v %#v %#v", x, f, b)
	}
	if len(d.Names) != 2 || len(d.Values) != 2 || d.Names[1].Name != "c" || d.Values[0].(*ast.Ident).Name != "i" {
		t.Fatalf("unexpected short declaration: %#v", d)
	}
}

func TestBlocksAndConditionals(t *testing.T) {
	src := `package main
func main() {
	{
		{}
		x := 1
		_ = x
	}
	if a > 0 {
		y = 1
	} else if a < 0 {
		y = -1
	} else
	{
		if ok {
			y = 2
		} else
		if alt {
			y = 3
		}
	}
}`
	file, ds := parser.Parse("test.go", src)
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	if len(file.Main.Body) != 2 {
		t.Fatalf("len(Body) = %d, want 2", len(file.Main.Body))
	}
	blk := file.Main.Body[0].(*ast.BlockStmt)
	if len(blk.Stmts) != 3 {
		t.Fatalf("len(blk.Stmts) = %d, want 3", len(blk.Stmts))
	}
	if innerBlk := blk.Stmts[0].(*ast.BlockStmt); len(innerBlk.Stmts) != 0 {
		t.Fatalf("expected empty inner block, got %#v", innerBlk)
	}

	topIf := file.Main.Body[1].(*ast.IfStmt)
	elseIf := topIf.Else.(*ast.IfStmt)
	elseBlk := elseIf.Else.(*ast.BlockStmt)
	nestedIf := elseBlk.Stmts[0].(*ast.IfStmt)
	nestedElseIf := nestedIf.Else.(*ast.IfStmt)
	if len(topIf.Then.Stmts) != 1 || len(elseIf.Then.Stmts) != 1 || len(nestedElseIf.Then.Stmts) != 1 || nestedElseIf.Else != nil {
		t.Fatalf("unexpected conditional AST: %#v", topIf)
	}
}

func TestForLoopsAndBranches(t *testing.T) {
	src := `package main
func main() {
	for i := 0; i < 10; i++ {
		if i == 2 {
			continue
		}
		break
	}
	for x > 0 {
		x--
	}
	for {
		break
	}
	for prep(); check(x); step(x) {
	}
}`
	file, ds := parser.Parse("test.go", src)
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	if len(file.Main.Body) != 4 {
		t.Fatalf("len(Body) = %d, want 4", len(file.Main.Body))
	}

	classic := file.Main.Body[0].(*ast.ForStmt)
	if classic.Init == nil || classic.Cond == nil || classic.Post == nil || len(classic.Body.Stmts) != 2 {
		t.Fatalf("unexpected classic for: %#v", classic)
	}
	if cont := classic.Body.Stmts[0].(*ast.IfStmt).Then.Stmts[0].(*ast.BranchStmt); cont.Kind != token.CONTINUE {
		t.Fatalf("expected continue, got %#v", cont)
	}
	if brk := classic.Body.Stmts[1].(*ast.BranchStmt); brk.Kind != token.BREAK {
		t.Fatalf("expected break, got %#v", brk)
	}

	condLoop := file.Main.Body[1].(*ast.ForStmt)
	if condLoop.Init != nil || condLoop.Cond == nil || condLoop.Post != nil {
		t.Fatalf("unexpected conditional for: %#v", condLoop)
	}

	infLoop := file.Main.Body[2].(*ast.ForStmt)
	if infLoop.Init != nil || infLoop.Cond != nil || infLoop.Post != nil {
		t.Fatalf("unexpected infinite for: %#v", infLoop)
	}

	callLoop := file.Main.Body[3].(*ast.ForStmt)
	if _, ok := callLoop.Init.(*ast.CallStmt); !ok {
		t.Fatalf("expected CallStmt init, got %#v", callLoop.Init)
	}
	if _, ok := callLoop.Cond.(*ast.CallExpr); !ok {
		t.Fatalf("expected CallExpr cond, got %#v", callLoop.Cond)
	}
	if _, ok := callLoop.Post.(*ast.CallStmt); !ok {
		t.Fatalf("expected CallStmt post, got %#v", callLoop.Post)
	}
}

func TestFunctionsReturnsAndCalls(t *testing.T) {
	src := `package main

func somar(a, b int, escala float64) float64 {
	return float64_id(escala) + 0.0
}

func main() {
	logar("inicio")
	r := somar(1, 2, 3.5)
	_ = r
	if true {
		return
	}
}

func logar(msg string) {
	return
}
`
	file, ds := parser.Parse("test.go", src)
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	if len(file.Funcs) != 3 || file.Main != file.Funcs[1] {
		t.Fatalf("unexpected Funcs: len=%d main=%#v", len(file.Funcs), file.Main)
	}
	somar := file.Funcs[0]
	if len(somar.Params) != 3 || somar.Params[0].Name.Name != "a" || somar.Params[0].Type.Name != "int" ||
		somar.Params[1].Name.Name != "b" || somar.Params[1].Type.Name != "int" ||
		somar.Params[2].Name.Name != "escala" || somar.Params[2].Type.Name != "float64" ||
		somar.ReturnType == nil || somar.ReturnType.Name != "float64" {
		t.Fatalf("unexpected signature for somar: %#v", somar)
	}
	if ret := somar.Body[0].(*ast.ReturnStmt); ret.Value == nil {
		t.Fatalf("expected non-nil return value: %#v", ret)
	}
	if callStmt, ok := file.Main.Body[0].(*ast.CallStmt); !ok || callStmt.Call.Callee.Name != "logar" || len(callStmt.Call.Args) != 1 {
		t.Fatalf("unexpected CallStmt: %#v", file.Main.Body[0])
	}
	if logar := file.Funcs[2]; logar.ReturnType != nil || logar.Body[0].(*ast.ReturnStmt).Value != nil {
		t.Fatalf("unexpected void function AST: %#v", logar)
	}
}

func TestScanStatements(t *testing.T) {
	file, ds := parser.Parse("test.go", "package main\nimport \"fmt\"\nfunc main() {\nfmt.Scan(&a)\nfmt.Scanln(&a, &b)\nfmt.Scanln()\n}")
	if file == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	if len(file.Main.Body) != 3 {
		t.Fatalf("unexpected body len: %d", len(file.Main.Body))
	}
	s1 := file.Main.Body[0].(*ast.ScanStmt)
	s2 := file.Main.Body[1].(*ast.ScanStmt)
	s3 := file.Main.Body[2].(*ast.ScanStmt)
	if s1.Line || len(s1.Targets) != 1 || s1.Targets[0].Name != "a" ||
		!s2.Line || len(s2.Targets) != 2 || s2.Targets[0].Name != "a" || s2.Targets[1].Name != "b" ||
		!s3.Line || len(s3.Targets) != 0 {
		t.Fatalf("unexpected scan statements: %#v, %#v, %#v", s1, s2, s3)
	}

	for _, bad := range []string{
		"package main\nimport \"fmt\"\nfunc main() { fmt.Scan(x) }",
		"package main\nimport \"fmt\"\nfunc main() { fmt.Scan(&1) }",
		"package main\nimport \"fmt\"\nfunc main() { x := fmt.Scan(&a) }",
	} {
		if f, errDs := parser.Parse("bad.go", bad); f != nil || len(errDs) == 0 {
			t.Fatalf("expected syntax error for %q, got file=%v diags=%v", bad, f, errDs)
		}
	}
}

func shape(expr ast.Expr) string {
	switch node := expr.(type) {
	case *ast.IntLit:
		return node.Text
	case *ast.Ident:
		return node.Name
	case *ast.BinaryExpr:
		return "[" + string(node.Op) + " " + shape(node.Left) + " " + shape(node.Right) + "]"
	case *ast.ParenExpr:
		return "(" + shape(node.Inner) + ")"
	case *ast.UnaryExpr:
		return "[" + string(node.Op) + " " + shape(node.Value) + "]"
	default:
		panic("unexpected expression")
	}
}

func goShape(expr goast.Expr) string {
	switch node := expr.(type) {
	case *goast.BasicLit:
		return node.Value
	case *goast.Ident:
		return node.Name
	case *goast.BinaryExpr:
		return "[" + node.Op.String() + " " + goShape(node.X) + " " + goShape(node.Y) + "]"
	case *goast.ParenExpr:
		return "(" + goShape(node.X) + ")"
	case *goast.UnaryExpr:
		return "[" + node.Op.String() + " " + goShape(node.X) + "]"
	default:
		panic("unexpected Go expression")
	}
}
