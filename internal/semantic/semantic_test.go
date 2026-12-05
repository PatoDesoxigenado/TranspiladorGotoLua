package semantic_test

import (
	goast "go/ast"
	"go/importer"
	goparser "go/parser"
	gotoken "go/token"
	"go/types"
	"strings"
	"testing"

	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/parser"
	"TranspiladorGotoLua/internal/semantic"
)

func TestCheckAgainstGoTypes(t *testing.T) {
	imp := importer.Default()
	for _, tt := range []struct {
		name, body, code, marker string
		hasImport                bool
	}{
		{name: "empty"},
		{name: "literals and names", hasImport: true, body: `x := (1 + 2) * 3 - 4; s := "a" + "b"; fmt.Println(x, s)`},
		{name: "empty call", hasImport: true, body: `fmt.Println()`},
		{name: "unknown name", hasImport: true, body: `fmt.Println(missing)`, code: semantic.ErrUndefinedName, marker: "missing"},
		{name: "self reference", hasImport: true, body: `x := x; fmt.Println(x)`, code: semantic.ErrUndefinedName, marker: "x;"},
		{name: "redeclaration", hasImport: true, body: `x := 1; x := 2; fmt.Println(x)`, code: semantic.ErrShortRedeclaration, marker: "x := 2"},
		{name: "blank declaration", hasImport: true, body: `_ := 1; fmt.Println()`, code: semantic.ErrShortRedeclaration, marker: "_ :="},
		{name: "blank value", hasImport: true, body: `fmt.Println(_)`, code: semantic.ErrUndefinedName, marker: "_"},
		{name: "mixed addition", hasImport: true, body: `fmt.Println(1 + "a")`, code: semantic.ErrInvalidOperands, marker: "+"},
		{name: "string subtraction", hasImport: true, body: `fmt.Println("a" - "b")`, code: semantic.ErrInvalidOperands, marker: "-"},
		{name: "string multiplication", hasImport: true, body: `fmt.Println("a" * "b")`, code: semantic.ErrInvalidOperands, marker: "*"},
		{name: "missing import", body: `fmt.Println(1)`, code: semantic.ErrMissingFmtImport, marker: "fmt"},
		{name: "shadowed import", hasImport: true, body: `fmt := 1; fmt.Println(fmt)`, code: semantic.ErrNotPackage, marker: "fmt.Println"},
		{name: "package as value", hasImport: true, body: `fmt.Println(fmt)`, code: semantic.ErrPackageAsValue, marker: "fmt)"},
		{name: "wide intermediates", hasImport: true, body: `x := (9223372036854775808 * 2) - 18446744073709551615; fmt.Println(x)`},
		{name: "minimum int", hasImport: true, body: `fmt.Println(0 - 9223372036854775808)`},
		{name: "runtime overflow", hasImport: true, body: `x := 9223372036854775807; fmt.Println(x + 1)`},
		{name: "typed declarations", hasImport: true, body: `var i int = 2.0; var s string; var b bool = false; var f float64 = (1 + 2); var g float64 = f; fmt.Println(i, s, b, g, .5)`},
		{name: "fractional int", hasImport: true, body: `var i int = 2.5; fmt.Println(i)`, code: "INVALID_INITIALIZER", marker: "2.5"},
		{name: "integral float overflow for int", hasImport: true, body: `var i int = 9223372036854775808.0; fmt.Println(i)`, code: "INTEGER_OVERFLOW", marker: "922"},
		{name: "float overflow", hasImport: true, body: `var f float64 = 1` + strings.Repeat("0", 309) + `.0; fmt.Println(f)`, code: "FLOAT_OVERFLOW", marker: "100"},
		{name: "invalid bool", hasImport: true, body: `var b bool = 1; fmt.Println(b)`, code: "INVALID_INITIALIZER", marker: "1"},
		{name: "typed int not assignable to float", hasImport: true, body: `i := 1; var f float64 = i; fmt.Println(f, i)`, code: "INVALID_INITIALIZER", marker: "i;"},
		{name: "unsupported type", hasImport: true, body: `var x Missing; fmt.Println(x)`, code: "INVALID_VAR_TYPE", marker: "Missing"},
		{name: "hidden type", hasImport: true, body: `int := 1; var n int; fmt.Println(int, n)`, code: "INVALID_VAR_TYPE", marker: "int;"},
		{name: "var redeclaration", hasImport: true, body: `x := 1; var x int; fmt.Println(x)`, code: "VAR_REDECLARATION", marker: "x int"},
		{name: "constants and simultaneous assignments", hasImport: true, body: `const big = 9223372036854775808; const one int = big - 9223372036854775807; const flag bool = true; const s = "a" + "b"; x := one; y := 2; x, y = y, x; x, x = 3, 4; _, y = x, y; fmt.Println(x, y, flag, s)`},
		{name: "constant assignment", hasImport: true, body: `const x = 1; x = 2; fmt.Println(x)`, code: "ASSIGN_CONST", marker: "x = 2"},
		{name: "nonconstant initializer", hasImport: true, body: `x := 1; const y = x; fmt.Println(x, y)`, code: "NON_CONSTANT", marker: "x;"},
		{name: "undefined assignment target", hasImport: true, body: `x = 1; fmt.Println()`, code: "UNDEFINED_NAME", marker: "x"},
		{name: "assignment mismatch", hasImport: true, body: `x := 1; x = "s"; fmt.Println(x)`, code: "INVALID_ASSIGNMENT_TYPE", marker: `"s"`},
		{name: "assignment arity", hasImport: true, body: `x := 1; x, x = 2; fmt.Println(x)`, code: "ASSIGNMENT_ARITY", marker: "= 2"},
		{name: "typed constant intermediate overflow", hasImport: true, body: `const x int = 9223372036854775807; fmt.Println((x + 1) - 1)`, code: "INTEGER_OVERFLOW", marker: "x +"},
		{name: "typed constant assignment mismatch", hasImport: true, body: `const n int = 1; var f float64; f = n; fmt.Println(f)`, code: "INVALID_ASSIGNMENT_TYPE", marker: "n;"},
		{name: "blank assignment overflow", hasImport: true, body: `const n = 9223372036854775808; _ = n; fmt.Println()`, code: "INTEGER_OVERFLOW", marker: "n;"},
		{name: "self reference in const", hasImport: true, body: `const n = n; fmt.Println(n)`, code: "UNDEFINED_NAME", marker: "n;"},
		{name: "scalar reassignment", hasImport: true, body: `const d float64 = .5; var f float64; f = d; var b bool; b = true; var s string; s = "x"; fmt.Println(f, b, s)`},
		{name: "inferred var and mixed short declaration", hasImport: true, body: `var x = 1; x, y := 2, x; _, _, z := x, y, "s"; fmt.Println(x, y, z)`},
		{name: "short declaration no new variable", hasImport: true, body: `x := 1; x, _ := 2, 3; fmt.Println(x)`, code: "SHORT_REDECLARATION", marker: "x, _"},
		{name: "duplicate short target", hasImport: true, body: `x, x := 1, 2; fmt.Println(x)`, code: "SHORT_DUPLICATE", marker: "x :="},
		{name: "short rhs uses outer scope only", hasImport: true, body: `x, y := 1, x; fmt.Println(x, y)`, code: "UNDEFINED_NAME", marker: "x;"},
		{name: "short assignment type mismatch", hasImport: true, body: `x := 1; x, y := "s", 2; fmt.Println(x, y)`, code: "INVALID_ASSIGNMENT_TYPE", marker: `"s"`},
		{name: "short arity mismatch", hasImport: true, body: `x, y := 1; fmt.Println(x, y)`, code: "ASSIGNMENT_ARITY", marker: ":="},
		{name: "short const redeclaration", hasImport: true, body: `const x = 1; x, y := 2, 3; fmt.Println(x, y)`, code: "ASSIGN_CONST", marker: "x, y"},
		{name: "unused local write only", hasImport: true, body: `var x int; x = 2; fmt.Println()`, code: "UNUSED_VARIABLE", marker: "x int"},
		{name: "unused short variable", body: `x, y := 1, 2; _ = x`, code: "UNUSED_VARIABLE", marker: "y :="},
		{name: "unused const allowed", body: `const n = 1; const unused = 2; var _ = n`},
		{name: "inferred var overflow", hasImport: true, body: `var n = 9223372036854775808; fmt.Println(n)`, code: "INTEGER_OVERFLOW", marker: "922"},
		{name: "numeric inc dec and read counts as use", body: `i := 0; var f float64; i++; f--`},
		{name: "inc constant", body: `const c = 1; c++`, code: "ASSIGN_CONST", marker: "c++"},
		{name: "dec undeclared", body: `missing--`, code: "UNDEFINED_NAME", marker: "missing"},
		{name: "cannot increment boolean", body: `b := false; b++`, code: "INVALID_OPERANDS", marker: "b++"},
		{name: "cannot decrement string", body: `s := ""; s--`, code: "INVALID_OPERANDS", marker: "s--"},
		{name: "cannot increment blank identifier", body: `_++`, code: "UNDEFINED_NAME", marker: "_"},
		{name: "operators", hasImport: true, body: `const n = -7/3; const r = -7%3; const ok = !(n >= 0) && r == -1; var f float64 = 1.0 / 2; fmt.Println(ok, f < 1 && "a" < "b", +n, true != false)`},
		{name: "float remainder", hasImport: true, body: `fmt.Println(3.0 % 2)`, code: "INVALID_OPERANDS", marker: "%"},
		{name: "constant zero divisor", hasImport: true, body: `fmt.Println(1 / 0)`, code: "DIVISION_BY_ZERO", marker: "0"},
		{name: "variable divided by constant zero", hasImport: true, body: `x := 1; fmt.Println(x % 0)`, code: "DIVISION_BY_ZERO", marker: "0"},
		{name: "float variable divided by constant zero", hasImport: true, body: `x := 1.0; fmt.Println(x / 0.0 > 0)`},
		{name: "float constant divided by zero", hasImport: true, body: `fmt.Println(1.0 / 0.0)`, code: "DIVISION_BY_ZERO", marker: "0.0"},
		{name: "invalid logical", hasImport: true, body: `fmt.Println(true && 1)`, code: "INVALID_OPERANDS", marker: "&&"},
		{name: "invalid unary", hasImport: true, body: `fmt.Println(!1)`, code: "INVALID_OPERANDS", marker: "!"},
		{name: "invalid ordering", hasImport: true, body: `fmt.Println(false < true)`, code: "INVALID_OPERANDS", marker: "<"},
		{name: "typed minimum constant division", hasImport: true, body: `const n int = -9223372036854775808; fmt.Println(n / -1)`},
		{name: "declaration overflow", hasImport: true, body: `x := 9223372036854775807 + 1; fmt.Println(x)`, code: "INTEGER_OVERFLOW", marker: "922"},
		{name: "argument underflow", hasImport: true, body: `fmt.Println(0 - 9223372036854775809)`, code: "INTEGER_OVERFLOW", marker: "0 -"},
		{name: "mixed overflow", hasImport: true, body: `x := 1; fmt.Println(x + (9223372036854775807 + 1))`, code: "INTEGER_OVERFLOW", marker: "(922"},
		{name: "precision limit", hasImport: true, body: `fmt.Println(1` + strings.Repeat("0", 154) + ` * 2 * 0)`, code: "INTEGER_OVERFLOW", marker: "*"},
		{name: "if else if else and blocks", hasImport: true, body: `x := 10; if x > 5 { y := 1; x = x + y } else if x == 5 { x = 0 } else { x = -1 }; { z := 2; x = x + z }; fmt.Println(x)`},
		{name: "constant boolean conditions", hasImport: true, body: `const ok = 1 < 2; if ok && !false { fmt.Println(1) } else if false { fmt.Println(2) }`},
		{name: "shadowing across scopes with different types", hasImport: true, body: `x := 1; if x > 0 { x := "sombra"; fmt.Println(x) } else { var x bool = true; fmt.Println(x) }; { const x = 3.5; fmt.Println(x) }; fmt.Println(x)`},
		{name: "shadowing initializer reads outer scope", hasImport: true, body: `x := 10; y := 20; if true { x := x + 5; x2, y := x, y + 1; fmt.Println(x, x2, y) }; fmt.Println(x, y)`},
		{name: "shadowed fmt and int only inside inner block", hasImport: true, body: `{ fmt := 1; int := 2; _, _ = fmt, int }; var n int = 3; fmt.Println(n)`},
		{name: "outer fmt shadows inside inner block", hasImport: true, body: `fmt := 1; _ = fmt; if true { fmt.Println(1) }`, code: semantic.ErrNotPackage, marker: "fmt.Println"},
		{name: "outer shadowed type unavailable inside inner block", body: `int := 1; _ = int; { var n int; _ = n }`, code: semantic.ErrInvalidVarType, marker: "int; _ = n"},
		{name: "non-bool int literal condition", body: `if 1 {}`, code: semantic.ErrNonBoolCondition, marker: "1"},
		{name: "non-bool int variable condition", body: `x := 1; if x {}`, code: semantic.ErrNonBoolCondition, marker: "x {}"},
		{name: "non-bool float condition", body: `if 1.5 {}`, code: semantic.ErrNonBoolCondition, marker: "1.5"},
		{name: "non-bool string condition", body: `if "sim" {}`, code: semantic.ErrNonBoolCondition, marker: `"sim"`},
		{name: "non-bool else if condition", body: `if false {} else if 0 {}`, code: semantic.ErrNonBoolCondition, marker: "0"},
		{name: "variable out of scope after block", hasImport: true, body: `{ inner := 1; _ = inner }; fmt.Println(inner)`, code: semantic.ErrUndefinedName, marker: "inner)"},
		{name: "then variable not visible in else", hasImport: true, body: `if true { a := 1; _ = a } else { fmt.Println(a) }`, code: semantic.ErrUndefinedName, marker: "a)"},
		{name: "then variable not visible in else if condition", body: `if true { a := true; _ = a } else if a {}`, code: semantic.ErrUndefinedName, marker: "a {}"},
		{name: "redeclaration in same inner block", body: `{ x := 1; _ = x; x := 2 }`, code: semantic.ErrShortRedeclaration, marker: "x := 2"},
		{name: "var redeclaration in same inner block", body: `{ x := 1; _ = x; var x int }`, code: semantic.ErrVarRedeclaration, marker: "x int"},
		{name: "const redeclaration in same inner block", body: `{ var x int; _ = x; const x = 1 }`, code: semantic.ErrConstRedeclaration, marker: "x = 1"},
		{name: "unused shadowed variable in inner block", hasImport: true, body: `x := 1; if true { x := 2 }; fmt.Println(x)`, code: semantic.ErrUnusedVariable, marker: "x := 2"},
		{name: "unused outer variable when inner shadow is used", hasImport: true, body: `x := 1; if true { x := 2; fmt.Println(x) }`, code: semantic.ErrUnusedVariable, marker: "x := 1"},
		{name: "assign outer const inside block", body: `const c = 1; if true { c = 2 }`, code: semantic.ErrAssignConst, marker: "c = 2"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := "package main\n"
			if tt.hasImport {
				src += "import \"fmt\"\n"
			}
			src += "func main() {\n"
			bodyOffset := len(src)
			bodyLine := strings.Count(src, "\n") + 1
			src += tt.body + "\n}"
			fs := gotoken.NewFileSet()
			reference, err := goparser.ParseFile(fs, "test.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			config := types.Config{Importer: imp}
			_, goErr := config.Check("main", fs, []*goast.File{reference}, nil)
			if (goErr != nil) != (tt.code != "") {
				t.Fatalf("unexpected go/types result: %v", goErr)
			}
			tree, parseDiags := parser.Parse("test.go", src)
			if tree == nil || len(parseDiags) != 0 {
				t.Fatalf("Parse: %v", parseDiags)
			}
			ds := semantic.Check(tree)
			if tt.code == "" {
				if len(ds) != 0 {
					t.Fatalf("unexpected diagnostics: %v", ds)
				}
				return
			}
			if len(ds) != 1 {
				t.Fatalf("want one diagnostic, got %v", ds)
			}
			i := strings.Index(tt.body, tt.marker)
			wantPos := diagnostics.Position{
				File: "test.go", Line: bodyLine, Column: i + 1, Offset: bodyOffset + i,
			}
			d := ds[0]
			if d.Code != tt.code || d.Phase != diagnostics.PhaseSemantic || d.Severity != diagnostics.SeverityError || d.Pos != wantPos {
				t.Fatalf("got %#v; want %s at %#v", d, tt.code, wantPos)
			}
		})
	}
}

func TestCheckSuppressesDependentErrors(t *testing.T) {
	src := "package main\nimport \"fmt\"\nfunc main() { x := missing + 1; fmt.Println(x * 2, other) }"
	tree, ds := parser.Parse("test.go", src)
	if tree == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	ds = semantic.Check(tree)
	if len(ds) != 2 || ds[0].Code != semantic.ErrUndefinedName || ds[1].Code != semantic.ErrUndefinedName ||
		ds[0].Pos.Offset != strings.Index(src, "missing") || ds[1].Pos.Offset != strings.Index(src, "other") {
		t.Fatalf("unexpected diagnostics: %v", ds)
	}
}

func TestUnusedImportAgainstGoTypes(t *testing.T) {
	src := "package main\nimport \"fmt\"\nfunc main() { var fmt = 1; _ = fmt }\n"
	fs := gotoken.NewFileSet()
	ref, err := goparser.ParseFile(fs, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg := types.Config{Importer: importer.Default()}
	if _, err := cfg.Check("main", fs, []*goast.File{ref}, nil); err == nil || !strings.Contains(err.Error(), "not used") {
		t.Fatalf("go/types did not reject unused import: %v", err)
	}
	tree, ds := parser.Parse("test.go", src)
	if tree == nil || len(ds) != 0 {
		t.Fatalf("Parse: %v", ds)
	}
	ds = semantic.Check(tree)
	if len(ds) != 1 || ds[0].Code != "UNUSED_IMPORT" || ds[0].Phase != diagnostics.PhaseSemantic ||
		ds[0].Severity != diagnostics.SeverityError || ds[0].Pos.Offset != strings.Index(src, `"fmt"`) {
		t.Fatalf("unexpected diagnostics: %v", ds)
	}
}
