# TranspiladorGotoLua

- `cmd/gotolua` prints tokens by default. With `-emit-lua`, it runs the lexer, parser, semantic checks and Lua generator for the subset listed in the root README's “Uso atual”. Logs and diagnostics go to stderr; token tables or generated code go to stdout. Building the CLI does not require Lua.
- Use the Go version declared in `go.mod` (currently `1.27.1`); the module has no third-party dependencies.

## Verification from the repo root

- Lexer CLI smoke test: `go run ./cmd/gotolua -log-level=debug -log-format=json testdata/exemplo.go`. CLI flags must precede the input path. `testdata/exemplo.go` is lexer-only input; `TestExampleFixtureIntegration` reads it without running the CLI.
- Lua CLI smoke test: `go run ./cmd/gotolua -emit-lua testdata/transpilacao.go`. To execute the generated program, pipe the output to `lua5.4 -` or save it to a file and pass the file to Lua.
- Focused ASI test: `go test ./internal/lexer -run '^TestASIRules$' -count=1`.
- Focused CLI tests: `go test -v ./cmd/gotolua -run '^TestCLI' -count=1`. End-to-end tests compare Go and Lua output from the same source. CI uses `GOTOLUA_REQUIRE_LUA=1` to require both `lua5.3` and `lua5.4` with 64-bit integers; without it, missing interpreters cause explicit local skips.
- Whole repo: `go vet ./...` and `go test ./...`.

## Lexer gotchas

- Read `internal/lexer/README.md` before changing lexical behavior. This is a hand-written UTF-8 lexer for a Go subset, not `go/scanner`: columns count runes, and predeclared types such as `int` remain `IDENT` tokens.
- Automatic semicolon insertion is split between `internal/token` (`TriggersASI`) and `internal/lexer` (newline, multiline block comment, and EOF handling). Inserted semicolons carry `Synthetic: true`, shown as `auto` in the CLI.
