package syntax

import (
	"unicode"
	"unicode/utf8"

	"larryr/gfw/internal/diag"
)

// Lexer scans gfw v2 source. Newlines are tokens because statements
// are newline-terminated.
type Lexer struct {
	file  string
	src   string
	off   int
	line  int
	col   int
	Diags diag.List
}

func NewLexer(file, src string) *Lexer {
	return &Lexer{file: file, src: src, line: 1, col: 1}
}

func (l *Lexer) pos() Pos {
	return Pos{File: l.file, Offset: l.off, Line: l.line, Col: l.col}
}

func (l *Lexer) peek() rune {
	if l.off >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.off:])
	return r
}

func (l *Lexer) peekAt(n int) rune {
	i := l.off
	for n > 0 && i < len(l.src) {
		_, w := utf8.DecodeRuneInString(l.src[i:])
		i += w
		n--
	}
	if i >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[i:])
	return r
}

func (l *Lexer) next() rune {
	if l.off >= len(l.src) {
		return 0
	}
	r, w := utf8.DecodeRuneInString(l.src[l.off:])
	if r == utf8.RuneError && w == 1 {
		l.Diags = append(l.Diags, diag.Errorf(diag.ELexUTF8, l.pos().Span(), "invalid UTF-8"))
	}
	l.off += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *Lexer) skipSpace() {
	for {
		r := l.peek()
		if r == ' ' || r == '\t' || r == '\r' {
			l.next()
			continue
		}
		return
	}
}

// Next returns the next token.
func (l *Lexer) Next() Token {
	l.skipSpace()
	p := l.pos()
	if l.off >= len(l.src) {
		return Token{Kind: EOF, Pos: p}
	}
	r := l.peek()
	if r == '\n' {
		l.next()
		return Token{Kind: Newline, Lit: "\n", Pos: p}
	}
	if r == '#' {
		return l.lexComment(p)
	}
	if r == '"' {
		return l.lexString(p)
	}
	if r == '@' {
		l.next()
		return Token{Kind: At, Lit: "@", Pos: p}
	}
	if isIdentStart(r) {
		return l.lexIdentOrIPv6(p)
	}
	if unicode.IsDigit(r) {
		return l.lexNumberOrAddr(p)
	}
	return l.lexPunct(p, r)
}

func (l *Lexer) lexComment(p Pos) Token {
	start := l.off
	for l.peek() != 0 && l.peek() != '\n' {
		l.next()
	}
	return Token{Kind: Comment, Lit: l.src[start:l.off], Pos: p}
}

func (l *Lexer) lexString(p Pos) Token {
	l.next() // "
	start := l.off
	for {
		r := l.peek()
		if r == 0 || r == '\n' {
			l.Diags = append(l.Diags, diag.Errorf(diag.ELexString, p.Span(), "unterminated string"))
			return Token{Kind: String, Lit: l.src[start:l.off], Pos: p}
		}
		if r == '"' {
			lit := l.src[start:l.off]
			l.next()
			return Token{Kind: String, Lit: lit, Pos: p}
		}
		if r == '\\' {
			l.next()
			if l.peek() != 0 {
				l.next()
			}
			continue
		}
		l.next()
	}
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentCont(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isHex(r rune) bool {
	return unicode.IsDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func (l *Lexer) lexIdentOrIPv6(p Pos) Token {
	// IPv6 may start with a hex letter (fe80::1).
	if isHex(l.peek()) && l.looksLikeIPv6() {
		return l.lexIPv6(p)
	}
	start := l.off
	l.next()
	for isIdentCont(l.peek()) {
		// ipv6-icmp is a keyword; keep hyphen inside ident.
		l.next()
	}
	lit := l.src[start:l.off]
	return Token{Kind: LookupIdent(lit), Lit: lit, Pos: p}
}

func (l *Lexer) looksLikeIPv6() bool {
	i := l.off
	sawColon := false
	hexRun := 0
	for i < len(l.src) {
		r, w := utf8.DecodeRuneInString(l.src[i:])
		if isHex(r) {
			hexRun++
			if hexRun > 4 {
				return false
			}
			i += w
			continue
		}
		if r == ':' {
			sawColon = true
			hexRun = 0
			i += w
			continue
		}
		break
	}
	return sawColon
}

func (l *Lexer) lexNumberOrAddr(p Pos) Token {
	if l.looksLikeIPv4() {
		return l.lexIPv4(p)
	}
	if l.looksLikeIPv6() {
		return l.lexIPv6(p)
	}
	start := l.off
	for unicode.IsDigit(l.peek()) {
		l.next()
	}
	return Token{Kind: Int, Lit: l.src[start:l.off], Pos: p}
}

func (l *Lexer) looksLikeIPv4() bool {
	i := l.off
	dots := 0
	digits := 0
	for i < len(l.src) {
		c := l.src[i]
		if c >= '0' && c <= '9' {
			digits++
			i++
			continue
		}
		if c == '.' && digits > 0 {
			dots++
			digits = 0
			i++
			continue
		}
		break
	}
	return dots == 3
}

func (l *Lexer) lexIPv4(p Pos) Token {
	start := l.off
	for unicode.IsDigit(l.peek()) || l.peek() == '.' {
		l.next()
	}
	return Token{Kind: IPv4, Lit: l.src[start:l.off], Pos: p}
}

func (l *Lexer) lexIPv6(p Pos) Token {
	start := l.off
	for isHex(l.peek()) || l.peek() == ':' {
		l.next()
	}
	// Optional IPv4 tail already consumed as hex/colon/dot? dotted tail:
	if l.peek() == '.' {
		for unicode.IsDigit(l.peek()) || l.peek() == '.' {
			l.next()
		}
	}
	return Token{Kind: IPv6, Lit: l.src[start:l.off], Pos: p}
}

func (l *Lexer) lexPunct(p Pos, r rune) Token {
	switch r {
	case '{':
		l.next()
		return Token{Kind: LBrace, Lit: "{", Pos: p}
	case '}':
		l.next()
		return Token{Kind: RBrace, Lit: "}", Pos: p}
	case '(':
		l.next()
		return Token{Kind: LParen, Lit: "(", Pos: p}
	case ')':
		l.next()
		return Token{Kind: RParen, Lit: ")", Pos: p}
	case '[':
		l.next()
		return Token{Kind: LBrack, Lit: "[", Pos: p}
	case ']':
		l.next()
		return Token{Kind: RBrack, Lit: "]", Pos: p}
	case ':':
		l.next()
		return Token{Kind: Colon, Lit: ":", Pos: p}
	case '-':
		l.next()
		if l.peek() == '>' {
			l.next()
			return Token{Kind: Arrow, Lit: "->", Pos: p}
		}
		return Token{Kind: Hyphen, Lit: "-", Pos: p}
	case ',':
		l.next()
		return Token{Kind: Comma, Lit: ",", Pos: p}
	case '.':
		l.next()
		return Token{Kind: Dot, Lit: ".", Pos: p}
	case '*':
		l.next()
		return Token{Kind: Star, Lit: "*", Pos: p}
	case '>':
		l.next()
		return Token{Kind: Allow, Lit: ">", Pos: p}
	case '<':
		l.next()
		if l.peek() == '>' {
			l.next()
			return Token{Kind: TwoWay, Lit: "<>", Pos: p}
		}
		l.Diags = append(l.Diags, diag.Errorf(diag.ELexChar, p.Span(), "unexpected '<'"))
		return Token{Kind: Allow, Lit: "<", Pos: p}
	case '/':
		l.next()
		if l.peek() == '/' {
			l.next()
			return Token{Kind: Reject, Lit: "//", Pos: p}
		}
		return Token{Kind: Drop, Lit: "/", Pos: p}
	case '|':
		l.next()
		d := diag.Errorf(diag.ESyn2020, p.Span(), "raw match '|' is not v2 syntax").
			WithHint("drop the 2020 iptables formula or move it into native linux { ... }")
		l.Diags = append(l.Diags, d)
		// consume rest of line as junk so the parser can recover
		for l.peek() != 0 && l.peek() != '\n' {
			l.next()
		}
		return Token{Kind: Newline, Lit: "\n", Pos: p}
	default:
		l.next()
		l.Diags = append(l.Diags, diag.Errorf(diag.ELexChar, p.Span(), "unexpected character %q", r))
		return Token{Kind: Ident, Lit: string(r), Pos: p}
	}
}

// LexAll tokenizes the whole file, including comments and newlines.
func LexAll(file, src string) ([]Token, diag.List) {
	l := NewLexer(file, src)
	var toks []Token
	for {
		t := l.Next()
		toks = append(toks, t)
		if t.Kind == EOF {
			break
		}
	}
	return toks, l.Diags
}
