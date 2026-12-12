package codegen_test

import (
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"TranspiladorGotoLua/internal/codegen"
	"TranspiladorGotoLua/internal/parser"
)

const fixture = `package main
import "fmt"
func main() {
	end := 010
	local := (end + 2) * 3 - 4 - 1
	prefix := "olá"
	ação := prefix + (" \"x\"\\\t" + "\n")
	io := ""
	main := 9223372036854775807
	mainPlus := main + 1
	wide := (9223372036854775808 * 2) - 18446744073709551615
	fmt.Println(local, ação, io, main, mainPlus, wide, 0 - 9223372036854775808)
	fmt.Println()
}
`

func generate(t *testing.T, src string) (string, error) {
	t.Helper()
	tree, ds := parser.Parse("input.go", src)
	if tree == nil || len(ds) != 0 {
		t.Fatalf("parse: %v", ds)
	}
	return codegen.Generate(tree)
}

func TestGenerate(t *testing.T) {
	lua, err := generate(t, fixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"local function", "io.write", " .. ", " = 8\n"} {
		if !strings.Contains(lua, part) {
			t.Errorf("missing %q in Lua:\n%s", part, lua)
		}
	}
	for _, part := range []string{"local end ", "local local ", "ação", "local io ", "\nprint("} {
		if strings.Contains(lua, part) {
			t.Errorf("unsafe output %q in Lua:\n%s", part, lua)
		}
	}
}

func TestGenerateRejectsInvalidInput(t *testing.T) {
	for _, tt := range []struct{ src, message string }{
		{`package main; func main() { fmt.Println(1) };`, "MISSING_FMT_IMPORT"},
		{`package main; func main() { x := 09 };`, "09"},
		{`package main; func main() { x := 9223372036854775808 };`, "9223372036854775808"},
		{`package main; func main() { if 1 {} };`, "NON_BOOL_CONDITION"},
		{`package main; func main() { { x := 1; _ = x }; _ = x };`, "UNDEFINED_NAME"},
	} {
		lua, err := generate(t, tt.src)
		if err == nil || !strings.Contains(err.Error(), tt.message) || lua != "" {
			t.Errorf("got Lua %q, error %v; want rejection mentioning %q", lua, err, tt.message)
		}
	}
}

func TestGenerateTypedValues(t *testing.T) {
	src := `package main
func main() {
	var i int
	var s string
	var b bool
	var f float64
	var rounded float64 = 9007199254740993
	var n float64 = .125
	var j int = 2.0
	_, _, _, _, _, _, _ = i, s, b, f, rounded, n, j
}`
	lua, err := generate(t, src)
	if err != nil {
		t.Fatal(err)
	}
	rounded := strconv.FormatFloat(float64(1<<53), 'g', -1, 64)
	for _, want := range []string{`0`, `""`, `false`, `0.0`, rounded, `0.125`, `2`} {
		if !strings.Contains(lua, " = "+want+"\n") {
			t.Errorf("missing Lua initializer %s:\n%s", want, lua)
		}
	}
}

const conditionalsAndShadowing = `package main
import "fmt"
func main() {
	x := 10
	rotulo := "inicial"
	if x < 5 {
		rotulo = "menor"
	} else if x == 10 {
		x := x + 90
		rotulo := "sombra:" + rotulo
		if x == 100 {
			var x string = "aninhado"
			fmt.Println(x, rotulo)
		}
		x = x + 1
		fmt.Println(x, rotulo)
	} else {
		rotulo = "outro"
	}
	{
		x, novo := "bloco", x+5
		fmt.Println(x, novo)
	}
	if false {
		fmt.Println("nunca")
	} else {
		const x = 77
		fmt.Println(x)
	}
	fmt.Println(x, rotulo)
}
`

func TestGenerateConditionalsAndBlocks(t *testing.T) {
	lua, err := generate(t, conditionalsAndShadowing)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		"local _locals = {}\n",
		"  if (_locals[1] < 5) then\n",
		"  elseif (_locals[1] == 10) then\n",
		"  else\n",
		"  do\n",
		"  end\n",
	} {
		if !strings.Contains(lua, part) {
			t.Errorf("missing %q in Lua:\n%s", part, lua)
		}
	}

	onlyInnerVar := `package main
import "fmt"
func main() {
	if true {
		x := 42
		fmt.Println(x)
	}
}
`
	innerLua, err := generate(t, onlyInnerVar)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(innerLua, "  local _locals = {}\n") {
		t.Fatalf("expected _locals table when variable is declared only inside inner block:\n%s", innerLua)
	}
}

func TestLuaMatchesGo(t *testing.T) {
	t.Run("Scalar", func(t *testing.T) {
		compareGoLua(t, fixture)
	})
	t.Run("ConditionalsAndShadowing", func(t *testing.T) {
		compareGoLua(t, conditionalsAndShadowing)
	})
}

func TestFloatPrintMatchesGo(t *testing.T) {
	src := `package main
import "fmt"
func main() {
	var zero float64
	negZero := -zero
	one := 1.0
	fmt.Println(zero, negZero, one/zero, -one/zero, zero/zero)
	fmt.Println("001", true, 1, 1.0, 1000000, 1000000.0, -1000000.0, 999999.9999999999, 0.0001, 0.00009999999999999999, 0.00001)
	var rounded float64 = 9007199254740993
	fmt.Println(rounded, 9007199254740993, 1.0000000000000002, 0.10000000000000002, 0.1)
	fmt.Println(0.` + strings.Repeat("0", 323) + `5, 17976931348623157` + strings.Repeat("0", 292) + `.0)
`
	// Powers of two have asymmetric rounding intervals, notably across the
	// normal/subnormal boundary. Construct them at runtime in both languages.
	for range 1075 {
		src += "one = one / 2; fmt.Println(one)\n"
	}
	rng := rand.New(rand.NewPCG(7, 19))
	for range 1024 {
		f := math.Float64frombits(rng.Uint64())
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		literal := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(literal, ".") {
			literal += ".0"
		}
		src += "fmt.Println(" + literal + ")\n"
	}
	compareGoLua(t, src+"}\n")
}

func compareGoLua(t *testing.T, src string) {
	t.Helper()
	compareGoLuaWithStdin(t, src, "")
}

func compareGoLuaWithStdin(t *testing.T, src, stdin string) {
	t.Helper()
	lua, err := generate(t, src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	goFile, luaFile := filepath.Join(dir, "main.go"), filepath.Join(dir, "main.lua")
	for path, text := range map[string]string{goFile: src, luaFile: lua} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(t *testing.T, name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		if stdin != "" {
			cmd.Stdin = strings.NewReader(stdin)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	want := run(t, "go", "run", goFile)
	for _, version := range []string{"5.3", "5.4"} {
		t.Run("Lua"+version, func(t *testing.T) {
			name := "lua" + version
			path, err := exec.LookPath(name)
			if err != nil {
				if os.Getenv("GOTOLUA_REQUIRE_LUA") == "1" {
					t.Fatalf("%s required: %v", name, err)
				}
				t.Skipf("%s unavailable; Go/Lua %s comparison not run", name, version)
			}
			t.Logf("Lua interpreter: %s", path)
			run(t, path, "-e", `assert(_VERSION == "Lua `+version+`" and tostring(math.maxinteger) == "9223372036854775807")`)
			if got := run(t, path, luaFile); got != want {
				for i, line := range strings.Split(want, "\n") {
					actual, rest, _ := strings.Cut(got, "\n")
					if actual != line {
						t.Fatalf("stdout line %d: Lua %q; Go %q", i+1, actual, line)
					}
					got = rest
				}
				t.Fatalf("stdout differs after matching lines; extra Lua output: %q", got)
			}
		})
	}
}
