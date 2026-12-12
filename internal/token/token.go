// Package token define os tipos de tokens, palavras-chave e regras de
// inserção automática de ponto-e-vírgula (ASI) para o subconjunto de Go suportado.
package token

import "TranspiladorGotoLua/internal/diagnostics"

// TokenType identifica a categoria léxica de um token.
type TokenType string

const (
	// Controle
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	// Identificadores e Literais
	IDENT  TokenType = "IDENT"
	INT    TokenType = "INT"
	FLOAT  TokenType = "FLOAT"
	STRING TokenType = "STRING"
	TRUE   TokenType = "TRUE"
	FALSE  TokenType = "FALSE"

	// Operadores
	ASSIGN   TokenType = "="
	DEFINE   TokenType = ":="
	PLUS     TokenType = "+"
	MINUS    TokenType = "-"
	ASTERISK TokenType = "*"
	SLASH    TokenType = "/"
	PERCENT  TokenType = "%"
	INC      TokenType = "++"
	DEC      TokenType = "--"
	EQ       TokenType = "=="
	NEQ      TokenType = "!="
	LT       TokenType = "<"
	LTE      TokenType = "<="
	GT       TokenType = ">"
	GTE      TokenType = ">="
	AND      TokenType = "&&"
	AMP      TokenType = "&"
	OR       TokenType = "||"
	NOT      TokenType = "!"

	// Delimitadores
	LPAREN    TokenType = "("
	RPAREN    TokenType = ")"
	LBRACE    TokenType = "{"
	RBRACE    TokenType = "}"
	LBRACKET  TokenType = "["
	RBRACKET  TokenType = "]"
	COMMA     TokenType = ","
	DOT       TokenType = "."
	COLON     TokenType = ":"
	SEMICOLON TokenType = ";"

	// Palavras-chave do escopo Go -> Lua
	PACKAGE  TokenType = "PACKAGE"
	IMPORT   TokenType = "IMPORT"
	VAR      TokenType = "VAR"
	CONST    TokenType = "CONST"
	TYPE     TokenType = "TYPE"
	STRUCT   TokenType = "STRUCT"
	FUNC     TokenType = "FUNC"
	RETURN   TokenType = "RETURN"
	IF       TokenType = "IF"
	ELSE     TokenType = "ELSE"
	SWITCH   TokenType = "SWITCH"
	CASE     TokenType = "CASE"
	DEFAULT  TokenType = "DEFAULT"
	FOR      TokenType = "FOR"
	RANGE    TokenType = "RANGE"
	BREAK    TokenType = "BREAK"
	CONTINUE TokenType = "CONTINUE"
)

// Token representa uma unidade léxica extraída do código-fonte Go.
type Token struct {
	Type      TokenType
	Literal   string
	Pos       diagnostics.Position
	Synthetic bool
}

var keywords = map[string]TokenType{
	"package":  PACKAGE,
	"import":   IMPORT,
	"var":      VAR,
	"const":    CONST,
	"type":     TYPE,
	"struct":   STRUCT,
	"func":     FUNC,
	"return":   RETURN,
	"if":       IF,
	"else":     ELSE,
	"switch":   SWITCH,
	"case":     CASE,
	"default":  DEFAULT,
	"for":      FOR,
	"range":    RANGE,
	"break":    BREAK,
	"continue": CONTINUE,
	"true":     TRUE,
	"false":    FALSE,
}

// LookupIdent verifica em O(1) se um identificador corresponde a uma palavra-chave ou booleano.
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// TriggersASI indica se o token ativa a inserção automática de ';' antes de quebra de linha ou EOF,
// seguindo a especificação da linguagem Go.
func (t TokenType) TriggersASI() bool {
	switch t {
	case IDENT, INT, FLOAT, STRING, TRUE, FALSE,
		BREAK, CONTINUE, RETURN,
		INC, DEC,
		RPAREN, RBRACKET, RBRACE:
		return true
	default:
		return false
	}
}
