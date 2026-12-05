// Package lexer implementa a análise léxica manual (sem go/scanner) para o
// subconjunto de Go do TranspiladorGotoLua, incluindo ASI e observabilidade via slog.
package lexer

import (
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"TranspiladorGotoLua/internal/diagnostics"
	"TranspiladorGotoLua/internal/observability"
	"TranspiladorGotoLua/internal/token"
)

// Códigos padronizados de diagnóstico da fase léxica.
const (
	ErrIllegalChar         = "LEX001"
	ErrUnterminatedString  = "LEX002"
	ErrInvalidEscape       = "LEX003"
	ErrUnterminatedComment = "LEX004"
	ErrMalformedNumber     = "LEX005"
	ErrUnsupportedOperator = "LEX006"
)

// Stats consolida métricas da execução do analisador léxico.
type Stats struct {
	TotalTokens         int
	SyntheticSemicolons int
	LexicalErrors       int
	LinesProcessed      int
	Duration            time.Duration
}

// Lexer realiza a varredura UTF-8 do código-fonte Go e emite tokens com posição exata.
type Lexer struct {
	file       string
	src        string
	ch         rune
	offset     int
	readOffset int
	line       int
	column     int
	nextLine   int
	nextColumn int
	insertSemi bool
	collector  *diagnostics.Collector
	logger     *slog.Logger
	stats      Stats
}

// New cria uma instância de Lexer pronta para escanear src.
// Caso collector ou logger sejam nil, valores padrão seguros são utilizados.
func New(file, src string, collector *diagnostics.Collector, logger *slog.Logger) *Lexer {
	if collector == nil {
		collector = diagnostics.NewCollector()
	}
	if logger == nil {
		logger = observability.NewNopLogger()
	}

	// Remove BOM UTF-8 opcional no início do arquivo para manter linha/coluna exatas.
	src = strings.TrimPrefix(src, "\uFEFF")

	l := &Lexer{
		file:       file,
		src:        src,
		nextLine:   1,
		nextColumn: 1,
		collector:  collector,
		logger:     logger,
	}
	l.readChar()
	return l
}

// Tokenize percorre todo o código-fonte até EOF, retornando a lista de tokens e métricas.
func (l *Lexer) Tokenize() ([]token.Token, Stats) {
	start := time.Now()

	l.logger.Info("lexical_analysis_started",
		"phase", diagnostics.PhaseLexical,
		"file", l.file,
		"bytes", len(l.src),
	)

	var tokens []token.Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.EOF {
			break
		}
	}

	l.stats.LinesProcessed = l.line
	l.stats.Duration = time.Since(start)

	if l.stats.LexicalErrors > 0 {
		l.logger.Warn("lexical_analysis_completed_with_errors",
			"phase", diagnostics.PhaseLexical,
			"file", l.file,
			"token_count", l.stats.TotalTokens,
			"asi_semicolons", l.stats.SyntheticSemicolons,
			"error_count", l.stats.LexicalErrors,
			"lines", l.stats.LinesProcessed,
			"duration_ms", l.stats.Duration.Milliseconds(),
		)
	} else {
		l.logger.Info("lexical_analysis_completed",
			"phase", diagnostics.PhaseLexical,
			"file", l.file,
			"token_count", l.stats.TotalTokens,
			"asi_semicolons", l.stats.SyntheticSemicolons,
			"error_count", l.stats.LexicalErrors,
			"lines", l.stats.LinesProcessed,
			"duration_ms", l.stats.Duration.Milliseconds(),
		)
	}

	return tokens, l.stats
}

// NextToken lê e retorna o próximo token do fluxo de entrada, aplicando a regra de ASI do Go.
func (l *Lexer) NextToken() token.Token {
	for {
		if semi, ok := l.skipWhitespaceAndCheckASI(); ok {
			return l.emit(semi)
		}

		if l.ch == '/' && l.peekChar() == '/' {
			l.skipLineComment()
			continue
		}

		if l.ch == '/' && l.peekChar() == '*' {
			tok, emitted := l.handleBlockComment()
			if emitted {
				return l.emit(tok)
			}
			continue
		}

		break
	}

	pos := l.currentPos()

	if l.ch == 0 {
		if l.insertSemi {
			return l.emit(l.newSyntheticSemicolon(pos))
		}
		return l.emit(token.Token{Type: token.EOF, Literal: "", Pos: pos})
	}

	if tok, handled := l.scanTwoCharOrSingleOperator(pos); handled {
		return l.emit(tok)
	}

	switch l.ch {
	case '"':
		return l.emit(l.readString())
	case '.':
		if isASCIIDigit(l.peekChar()) {
			return l.emit(l.readNumber())
		}
		l.readChar()
		return l.emit(token.Token{Type: token.DOT, Literal: ".", Pos: pos})
	default:
		if isIdentStart(l.ch) {
			lit := l.readIdentifier()
			return l.emit(token.Token{
				Type:    token.LookupIdent(lit),
				Literal: lit,
				Pos:     pos,
			})
		}
		if isASCIIDigit(l.ch) {
			return l.emit(l.readNumber())
		}

		bad := l.ch
		l.readChar()
		l.recordError(ErrIllegalChar, pos, fmt.Sprintf("caractere inválido %q", bad))
		return l.emit(token.Token{Type: token.ILLEGAL, Literal: string(bad), Pos: pos})
	}
}

func (l *Lexer) scanTwoCharOrSingleOperator(pos diagnostics.Position) (token.Token, bool) {
	switch l.ch {
	case '=':
		return l.matchPair('=', token.EQ, "==", token.ASSIGN, "=", pos), true
	case ':':
		return l.matchPair('=', token.DEFINE, ":=", token.COLON, ":", pos), true
	case '+':
		return l.matchPair('+', token.INC, "++", token.PLUS, "+", pos), true
	case '-':
		return l.matchPair('-', token.DEC, "--", token.MINUS, "-", pos), true
	case '!':
		return l.matchPair('=', token.NEQ, "!=", token.NOT, "!", pos), true
	case '<':
		return l.matchPair('=', token.LTE, "<=", token.LT, "<", pos), true
	case '>':
		return l.matchPair('=', token.GTE, ">=", token.GT, ">", pos), true
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			l.readChar()
			return token.Token{Type: token.AND, Literal: "&&", Pos: pos}, true
		}
		l.readChar()
		l.recordError(ErrUnsupportedOperator, pos, "operador '&' isolado não suportado; use '&&'")
		return token.Token{Type: token.ILLEGAL, Literal: "&", Pos: pos}, true
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			l.readChar()
			return token.Token{Type: token.OR, Literal: "||", Pos: pos}, true
		}
		l.readChar()
		l.recordError(ErrUnsupportedOperator, pos, "operador '|' isolado não suportado; use '||'")
		return token.Token{Type: token.ILLEGAL, Literal: "|", Pos: pos}, true
	case '*':
		return l.singleToken(token.ASTERISK, "*", pos), true
	case '/':
		return l.singleToken(token.SLASH, "/", pos), true
	case '%':
		return l.singleToken(token.PERCENT, "%", pos), true
	case '(':
		return l.singleToken(token.LPAREN, "(", pos), true
	case ')':
		return l.singleToken(token.RPAREN, ")", pos), true
	case '{':
		return l.singleToken(token.LBRACE, "{", pos), true
	case '}':
		return l.singleToken(token.RBRACE, "}", pos), true
	case '[':
		return l.singleToken(token.LBRACKET, "[", pos), true
	case ']':
		return l.singleToken(token.RBRACKET, "]", pos), true
	case ',':
		return l.singleToken(token.COMMA, ",", pos), true
	case ';':
		return l.singleToken(token.SEMICOLON, ";", pos), true
	default:
		return token.Token{}, false
	}
}

func (l *Lexer) matchPair(expectedNext rune, doubleType token.TokenType, doubleLit string, singleType token.TokenType, singleLit string, pos diagnostics.Position) token.Token {
	if l.peekChar() == expectedNext {
		l.readChar()
		l.readChar()
		return token.Token{Type: doubleType, Literal: doubleLit, Pos: pos}
	}
	l.readChar()
	return token.Token{Type: singleType, Literal: singleLit, Pos: pos}
}

func (l *Lexer) singleToken(tokType token.TokenType, lit string, pos diagnostics.Position) token.Token {
	l.readChar()
	return token.Token{Type: tokType, Literal: lit, Pos: pos}
}

func (l *Lexer) skipWhitespaceAndCheckASI() (token.Token, bool) {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' {
		if l.ch == '\n' {
			nlPos := l.currentPos()
			l.readChar()
			if l.insertSemi {
				return l.newSyntheticSemicolon(nlPos), true
			}
			continue
		}
		l.readChar()
	}
	return token.Token{}, false
}

func (l *Lexer) skipLineComment() {
	// Consome '//' e avança até '\n' (preservando '\n' para o loop aplicar ASI).
	l.readChar()
	l.readChar()
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
	}
}

func (l *Lexer) handleBlockComment() (token.Token, bool) {
	startPos := l.currentPos()
	l.readChar() // '/'
	l.readChar() // '*'

	var firstNewline diagnostics.Position
	for l.ch != 0 {
		if l.ch == '\n' && firstNewline.Line == 0 {
			firstNewline = l.currentPos()
		}
		if l.ch == '*' && l.peekChar() == '/' {
			l.readChar()
			l.readChar() // '/'
			if firstNewline.Line != 0 && l.insertSemi {
				return l.newSyntheticSemicolon(firstNewline), true
			}
			return token.Token{}, false
		}
		l.readChar()
	}

	l.recordError(ErrUnterminatedComment, startPos, "comentário de bloco '/*' não foi fechado antes do fim do arquivo")
	return token.Token{Type: token.ILLEGAL, Literal: "/*", Pos: startPos}, true
}

func (l *Lexer) readIdentifier() string {
	start := l.offset
	for isIdentPart(l.ch) {
		l.readChar()
	}
	return l.src[start:l.offset]
}

func (l *Lexer) readNumber() token.Token {
	start := l.offset
	pos := l.currentPos()

	if l.ch == '.' {
		l.readChar() // '.'
		for isASCIIDigit(l.ch) {
			l.readChar()
		}
		if l.ch == '.' {
			return l.consumeMalformedNumber(start, pos)
		}
		return token.Token{Type: token.FLOAT, Literal: l.src[start:l.offset], Pos: pos}
	}

	for isASCIIDigit(l.ch) {
		l.readChar()
	}

	if l.ch == '.' {
		l.readChar() // '.'
		if l.ch == '.' {
			return l.consumeMalformedNumber(start, pos)
		}
		for isASCIIDigit(l.ch) {
			l.readChar()
		}
		if l.ch == '.' {
			return l.consumeMalformedNumber(start, pos)
		}
		return token.Token{Type: token.FLOAT, Literal: l.src[start:l.offset], Pos: pos}
	}

	return token.Token{Type: token.INT, Literal: l.src[start:l.offset], Pos: pos}
}

func (l *Lexer) consumeMalformedNumber(start int, pos diagnostics.Position) token.Token {
	for isASCIIDigit(l.ch) || l.ch == '.' {
		l.readChar()
	}
	lit := l.src[start:l.offset]
	l.recordError(ErrMalformedNumber, pos, fmt.Sprintf("literal numérico malformado %q", lit))
	return token.Token{Type: token.ILLEGAL, Literal: lit, Pos: pos}
}

func (l *Lexer) readString() token.Token {
	pos := l.currentPos()
	l.readChar() // '"' de abertura

	var buf strings.Builder
	for l.ch != '"' {
		if l.ch == 0 || l.ch == '\n' {
			// Preserva '\n' sem consumir para manter contagem precisa da próxima linha.
			l.recordError(ErrUnterminatedString, pos, "string literal não terminada")
			return token.Token{Type: token.ILLEGAL, Literal: buf.String(), Pos: pos}
		}

		if l.ch == '\\' {
			escPos := l.currentPos()
			l.readChar()
			if l.ch == 0 || l.ch == '\n' {
				l.recordError(ErrUnterminatedString, pos, "string literal não terminada após '\\'")
				return token.Token{Type: token.ILLEGAL, Literal: buf.String(), Pos: pos}
			}

			switch l.ch {
			case 'n':
				buf.WriteByte('\n')
			case 't':
				buf.WriteByte('\t')
			case 'r':
				buf.WriteByte('\r')
			case '"':
				buf.WriteByte('"')
			case '\\':
				buf.WriteByte('\\')
			default:
				l.recordError(ErrInvalidEscape, escPos, fmt.Sprintf("sequência de escape inválida '\\%c' na string", l.ch))
				buf.WriteRune(l.ch)
			}
			l.readChar()
			continue
		}

		buf.WriteRune(l.ch)
		l.readChar()
	}

	l.readChar() // '"' de fechamento
	return token.Token{Type: token.STRING, Literal: buf.String(), Pos: pos}
}

func (l *Lexer) newSyntheticSemicolon(pos diagnostics.Position) token.Token {
	l.stats.SyntheticSemicolons++
	l.logger.Debug("asi_semicolon_inserted",
		"phase", diagnostics.PhaseLexical,
		"line", pos.Line,
		"column", pos.Column,
	)
	return token.Token{
		Type:      token.SEMICOLON,
		Literal:   ";",
		Pos:       pos,
		Synthetic: true,
	}
}

func (l *Lexer) emit(tok token.Token) token.Token {
	if tok.Type != token.EOF {
		l.stats.TotalTokens++
	}
	if tok.Type == token.SEMICOLON {
		l.insertSemi = false
	} else {
		l.insertSemi = tok.Type.TriggersASI()
	}

	l.logger.Debug("token_emitted",
		"phase", diagnostics.PhaseLexical,
		"token_type", tok.Type,
		"literal", tok.Literal,
		"line", tok.Pos.Line,
		"column", tok.Pos.Column,
		"synthetic", tok.Synthetic,
	)
	return tok
}

func (l *Lexer) recordError(code string, pos diagnostics.Position, message string) {
	l.stats.LexicalErrors++
	l.collector.AddError(diagnostics.PhaseLexical, code, pos, message)
	l.logger.Warn("lexical_error_detected",
		"phase", diagnostics.PhaseLexical,
		"code", code,
		"line", pos.Line,
		"column", pos.Column,
		"message", message,
	)
}

func (l *Lexer) currentPos() diagnostics.Position {
	return diagnostics.Position{
		File:   l.file,
		Line:   l.line,
		Column: l.column,
		Offset: l.offset,
	}
}

func (l *Lexer) readChar() {
	if l.readOffset >= len(l.src) {
		l.offset = len(l.src)
		l.ch = 0
		l.line = l.nextLine
		l.column = l.nextColumn
		return
	}

	r, width := utf8.DecodeRuneInString(l.src[l.readOffset:])
	l.offset = l.readOffset
	l.readOffset += width
	l.ch = r
	l.line = l.nextLine
	l.column = l.nextColumn

	if r == '\n' {
		l.nextLine++
		l.nextColumn = 1
	} else {
		l.nextColumn++
	}
}

func (l *Lexer) peekChar() rune {
	if l.readOffset >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.readOffset:])
	return r
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
