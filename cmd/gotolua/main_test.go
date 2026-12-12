package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCLIModes(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "transpilacao.go")
	for _, tc := range []struct {
		name, flag, want string
	}{
		{name: "default", want: "POS"},
		{name: "quiet lex", flag: "-lex=false"},
		{name: "emit", flag: "-emit-lua", want: "local function"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := []string{"-log-level=error"}
			if tc.flag != "" {
				args = append(args, tc.flag)
			}
			if code := run(append(args, path), &stdout, &stderr); code != 0 ||
				(tc.want == "" && stdout.Len() != 0) || !strings.HasPrefix(stdout.String(), tc.want) || stderr.Len() != 0 {
				t.Fatalf("stdout=%q stderr=%q exit=%d", stdout.String(), stderr.String(), code)
			}
		})
	}
}

func TestCLIInvalidLua(t *testing.T) {
	for _, tc := range []struct{ phase, body string }{
		{"LEXICAL", `x := "\q"`},
		{"SYNTACTIC", `x := 1 / )`},
		{"SEMANTIC", `fmt.Println(1)`},
		{"literal inteiro", `x := 09`},
		{"INTEGER_OVERFLOW", `x := 9223372036854775807 + 1`},
		{"ASSIGN_CONST", "const x = 1; x = 2"},
		{"UNUSED_VARIABLE", "var unused = 1"},
		{"NON_BOOL_CONDITION", "if 1 {}"},
	} {
		t.Run(tc.phase, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.go")
			src := "package main\nfunc main() {\nvalid := 1; _ = valid\n" + tc.body + "\n}\n"
			if err := os.WriteFile(path, []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := run([]string{"-emit-lua", path}, &stdout, &stderr); code != 1 || stdout.Len() != 0 ||
				!strings.Contains(stderr.String(), tc.phase) || !strings.Contains(stderr.String(), "invalid.go:4:") {
				t.Fatalf("stdout=%q stderr=%q exit=%d", stdout.String(), stderr.String(), code)
			}
		})
	}
}

func TestCLIEndToEnd(t *testing.T) {
	dir := t.TempDir()
	cliName := "gotolua"
	if runtime.GOOS == "windows" {
		cliName += ".exe"
	}
	cli, luaFile := filepath.Join(dir, cliName), filepath.Join(dir, "program.lua")
	source := filepath.Join("..", "..", "testdata", "transpilacao.go")
	runCommand(t, "go", "build", "-o", cli, ".")
	want := runCommand(t, "go", "run", source)
	lua := runCommand(t, cli, "-emit-lua", source)
	if err := os.WriteFile(luaFile, lua, 0600); err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"5.3", "5.4"} {
		t.Run("Lua"+version, func(t *testing.T) {
			name := "lua" + version
			path, err := exec.LookPath(name)
			if err != nil {
				if os.Getenv("GOTOLUA_REQUIRE_LUA") == "1" {
					t.Fatalf("%s obrigatório: %v", name, err)
				}
				t.Skipf("%s não instalado; comparação Go/Lua %s não executada", name, version)
			}
			runCommand(t, path, "-e", `assert(_VERSION == "Lua `+version+`" and tostring(math.maxinteger) == "9223372036854775807")`)
			if got := runCommand(t, path, luaFile); !bytes.Equal(got, want) {
				t.Fatalf("Lua stdout=%q; Go stdout=%q", got, want)
			}
			for _, op := range []string{"/", "%"} {
				src := "package main\nimport \"fmt\"\nfunc main() { zero := 0; fmt.Println(1 " + op + " zero) }\n"
				badGo := filepath.Join(t.TempDir(), "zero.go")
				if err := os.WriteFile(badGo, []byte(src), 0600); err != nil {
					t.Fatal(err)
				}
				badLua := badGo + ".lua"
				if err := os.WriteFile(badLua, runCommand(t, cli, "-emit-lua", badGo), 0600); err != nil {
					t.Fatal(err)
				}
				expectDivideByZero(t, "go", "run", badGo)
				expectDivideByZero(t, path, badLua)
			}
		})
	}
}

func runCommand(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	stdout, stderr, err := runProcess(t, name, args...)
	if err != nil || len(stderr) != 0 {
		t.Fatalf("%s %v: erro=%v, stdout=%q, stderr=%q", name, args, err, stdout, stderr)
	}
	return stdout
}

func expectDivideByZero(t *testing.T, name string, args ...string) {
	t.Helper()
	stdout, stderr, err := runProcess(t, name, args...)
	if err == nil || len(stdout) != 0 || !bytes.Contains(stderr, []byte("integer divide by zero")) {
		t.Fatalf("%s %v: esperava erro de divisão inteira por zero; erro=%v, stdout=%q, stderr=%q", name, args, err, stdout, stderr)
	}
}

func runProcess(t *testing.T, name string, args ...string) ([]byte, []byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("%s %v: timeout=%v, stdout=%q, stderr=%q", name, args, ctx.Err(), stdout, stderr.String())
	}
	return stdout, stderr.Bytes(), err
}
