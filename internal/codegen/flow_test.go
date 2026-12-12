package codegen_test

import (
	"strings"
	"testing"
)

const loopsProgram = `package main
import "fmt"
func main() {
	soma := 0
	for i := 0; i < 10; i++ {
		if i == 3 {
			continue
		}
		if i == 8 {
			break
		}
		soma = soma + i
	}
	fmt.Println(soma)
	i := 100
	for i := 0; i < 3; i++ {
		i := i * 10
		fmt.Println(i)
	}
	fmt.Println(i)
	n := 0
	for n < 5 {
		n++
	}
	fmt.Println(n)
	for {
		n--
		if n < 2 {
			break
		}
	}
	fmt.Println(n)
	vezes := 0
	for j := 0; j < 5; j++ {
		for k := 0; k < 5; k++ {
			if k == 2 {
				continue
			}
			if k == 4 {
				break
			}
			vezes++
		}
		if j == 3 {
			continue
		}
		vezes = vezes + 100
	}
	fmt.Println(vezes)
	var f float64
	for f < 1.0 {
		f = f + 0.25
	}
	fmt.Println(f)
}
`

const functionsProgram = `package main
import "fmt"
func fatorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * fatorial(n-1)
}
func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}
func par(n int) bool {
	if n == 0 {
		return true
	}
	return impar(n - 1)
}
func impar(n int) bool {
	if n == 0 {
		return false
	}
	return par(n - 1)
}
func soma(a, b int) int {
	return a + b
}
func escala(x, k float64) float64 {
	return x * k
}
func saudacao(nome string, vezes int) string {
	s := ""
	for i := 0; i < vezes; i++ {
		s = s + nome
	}
	return s
}
func contar(n int) {
	for i := 0; i < n; i++ {
		if i == 3 {
			return
		}
		fmt.Println("contar", i)
	}
	fmt.Println("fim")
}
func local(end int) int {
	x := end
	if x > 0 {
		x := x * 2
		return x
	}
	return x
}
func main() {
	fmt.Println(fatorial(10), fib(15), par(10), impar(7), par(3))
	fmt.Println(soma(2, 3), soma(soma(1, 2), soma(3, 4)))
	fmt.Println(escala(1.5, 3.0), saudacao("ab", 3)+"!")
	contar(10)
	contar(2)
	fmt.Println(local(4), local(-1))
	x := 5
	fmt.Println(fatorial(x), x)
	soma(1, 2)
}
`

func TestGenerateLoops(t *testing.T) {
	lua, err := generate(t, loopsProgram)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		"while (_locals[2] < 10) do\n",
		"goto __continue_1\n",
		"::__continue_1::\n",
		"_locals[2] = _locals[2] + 1\n",
		"while true do\n",
		"break\n",
	} {
		if !strings.Contains(lua, part) {
			t.Errorf("missing %q in Lua:\n%s", part, lua)
		}
	}
	label := strings.Index(lua, "::__continue_1::")
	post := strings.Index(lua[label:], "_locals[2] = _locals[2] + 1")
	end := strings.Index(lua[label:], "end\n")
	if label < 0 || post < 0 || end < 0 || post > end {
		t.Errorf("continue label must immediately precede the post statement:\n%s", lua)
	}
}

func TestGenerateFunctions(t *testing.T) {
	lua, err := generate(t, functionsProgram)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		"local _fn_1_fatorial, ",
		"_fn_1_fatorial = function(_arg_1)\n",
		"_main = function()\n",
		"_fn_1_fatorial((_locals[1] - 1))",
		"_fn_3_par = function(_arg_1)\n",
		"_fn_4_impar((_locals[1] - 1))",
		"_main()\n",
	} {
		if !strings.Contains(lua, part) {
			t.Errorf("missing %q in Lua:\n%s", part, lua)
		}
	}
	if got := strings.Count(lua, "local _locals = {}\n"); got < 8 {
		t.Errorf("each function needs its own _locals table, got %d:\n%s", got, lua)
	}
	for _, unsafe := range []string{"local end", "_fn_local ", " end = function"} {
		if strings.Contains(lua, unsafe) {
			t.Errorf("unsafe identifier %q in Lua:\n%s", unsafe, lua)
		}
	}
}

func TestGenerateRejectsInvalidFlowAndCalls(t *testing.T) {
	for _, tt := range []struct{ src, message string }{
		{`package main; func main() { break };`, "INVALID_BRANCH"},
		{`package main; func main() { continue };`, "INVALID_BRANCH"},
		{`package main; func main() { for 1 {} };`, "NON_BOOL_CONDITION"},
		{`package main; func f(a int) {}; func main() { f() };`, "CALL_ARITY"},
		{`package main; func f(a int) {}; func main() { f("x") };`, "INVALID_ARGUMENT_TYPE"},
		{`package main; func f() int { }; func main() { f() };`, "MISSING_RETURN"},
		{`package main; func f() { return 1 }; func main() { f() };`, "INVALID_RETURN"},
		{`package main; func f() {}; func main() { x := f(); _ = x };`, "VOID_AS_VALUE"},
		{`package main; func main() { g() };`, "UNDEFINED_NAME"},
	} {
		lua, err := generate(t, tt.src)
		if err == nil || !strings.Contains(err.Error(), tt.message) || lua != "" {
			t.Errorf("%s: got Lua %q, error %v; want rejection mentioning %q", tt.src, lua, err, tt.message)
		}
	}
}

func TestLuaMatchesGoLoopsAndFunctions(t *testing.T) {
	t.Run("Loops", func(t *testing.T) {
		compareGoLua(t, loopsProgram)
	})
	t.Run("Functions", func(t *testing.T) {
		compareGoLua(t, functionsProgram)
	})
}

func TestGenerateAndRunScan(t *testing.T) {
	noScanLua, err := generate(t, "package main\nimport \"fmt\"\nfunc main() { fmt.Println(1) }\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(noScanLua, "_scan") {
		t.Fatalf("não deveria emitir helper _scan sem uso de fmt.Scan/fmt.Scanln:\n%s", noScanLua)
	}

	scanSrc := `package main

import "fmt"

func main() {
	var a int
	var b int
	var f float64
	var ok bool
	var nome string
	fmt.Scan(&a, &b)
	fmt.Scanln(&f, &ok)
	fmt.Scanln(&nome)
	fmt.Println(a, b, f, ok, nome)

	x, y := 99, 88
	fmt.Scanln(&x, &y)
	fmt.Println(x, y)

	var keep int = 7
	fmt.Scan(&keep)
	fmt.Println(keep)
}
`
	lua, err := generate(t, scanSrc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lua, "local function _scan(") {
		t.Fatalf("esperava helper _scan emitido:\n%s", lua)
	}

	stdin := "10\n20 3.5 TRUE\nLua\n42\ninvalido\n"
	compareGoLuaWithStdin(t, scanSrc, stdin)
}
