package lexer

import (
	"fmt"
	"unicode/utf8"
)

type Kind int
type Flags int
type Token struct {
	Kind  Kind
	Flags Flags
	Start int
	End   int
	Sym   int
}

type Result struct {
	Src    []byte
	Tokens []Token
}

type lexer struct {
	src        []byte
	pos        int
	tokens     []Token
	sawNewline bool
	sawSpace   bool
}

const (
	NewlineBefore Flags = 1 << iota
	SpaceBefore
	HasEscapes
)

const (
	// Invalid tokens
	Invalid Kind = iota
	EOF          // eof
	// `Kind`s between literalStart -> literalEnd are literals
	literalStart
	Ident
	Lifetime // 'src
	Int
	Float
	Duration //5ms, 500s, 50h
	Char     // 'a' '\n' '\u{1F600}'
	ByteChar // b' '
	Str      // "..." with no {..} in it
	ByteStr  // b"..."
	RawStr   // `...` no interpolation, no escapes, may span lines
	StrStart // "..{
	StrMid   // { thing }
	StrEnd   // }.."
	FmtSpec  // the .2 in "{x:.2}"
	literalEnd
	// ditto for btwn keywordStart -> keywordEnd
	keywordStart
	Pkg
	Import
	Const
	Let
	Var
	Fn
	Pub
	Struct
	Enum
	Interface
	Type
	Error
	Extend
	Use
	If
	Else
	Match
	For
	In
	While
	Return
	Break
	Continue
	Defer
	Throw
	Try
	Catch
	Yield
	Assert
	Test
	Bench
	Mut
	Take
	Shared
	Locked
	Spawn
	Scope
	Select
	Lock
	As
	With
	Comptime
	Region
	Unsafe
	True
	False
	None
	keywordEnd
	LParen
	RParen
	LBracket
	RBracket
	LBrace
	RBrace
	Comma
	Colon
	Dot
	At
	// FatArrow it's really called that lol https://en.wikipedia.org/wiki/Fat_comma
	FatArrow
	Add
	Subtract
	Multiply
	Divide
	Modulo
	AddWrap
	SubtractWrap
	MultiplyWrap
	AddSat
	SubtractSat
	MultiplySat
	AddEqual
	SubtractEqual
	MultiplyEqual
	DivideEqual
	ModuloEqual
	AddWrapEqual
	SubtractWrapEqual
	MultiplyWrapEqual
	AddSatEqual
	SubtractSatEqual
	MultiplySatEqual
	ShiftLeft
	ShiftRight
	ShiftLeftEqual
	ShiftRightEqual
	EqualEqual
	NotEqual
	LtEqual
	GtEqual
	Caret
	QuestionQuestion
	QuestionDot
	DotDot
	DotDotEqual
	LeftArrow // <- channel send/receive
	AndAnd
	OrOr
	Tilde
	Equal
	Lt
	Gt
	Bang
	Question
	And
	Pipe
	AndEqual
	PipeEqual
	CaretEqual
)

var keywords = map[string]Kind{
	"pkg":       Pkg,
	"import":    Import,
	"const":     Const,
	"let":       Let,
	"var":       Var,
	"fn":        Fn,
	"pub":       Pub,
	"struct":    Struct,
	"enum":      Enum,
	"interface": Interface,
	"type":      Type,
	"error":     Error,
	"extend":    Extend,
	"use":       Use,
	"if":        If,
	"else":      Else,
	"match":     Match,
	"for":       For,
	"in":        In,
	"while":     While,
	"return":    Return,
	"break":     Break,
	"continue":  Continue,
	"defer":     Defer,
	"throw":     Throw,
	"try":       Try,
	"catch":     Catch,
	"yield":     Yield,
	"assert":    Assert,
	"test":      Test,
	"bench":     Bench,
	"mut":       Mut,
	"take":      Take,
	"shared":    Shared,
	"locked":    Locked,
	"spawn":     Spawn,
	"scope":     Scope,
	"select":    Select,
	"lock":      Lock,
	"as":        As,
	"with":      With,
	"comptime":  Comptime,
	"region":    Region,
	"unsafe":    Unsafe,
	"true":      True,
	"false":     False,
	"none":      None,
}

// contextual keywords are lexed as Ident and only mean something in one spot,
// so they stay usable as names everywhere else (`let view = ...`, `note.len`).
// the parser checks the identifier's text:
//
//	expr note "..."   after an expression
//	?view T  view(a) T   in a return type
//	weak T  weak(x)   in a type, or called like a function
//	some(x) ok(x) err(e)   in a pattern
//	pub(mod)          after pub
//	attr name(..)     declaration start (`f.attr(json.name)` is a plain method call)
//	on .field         after an attr declaration's params

var ops = map[string]Kind{
	"(": LParen,
	")": RParen,
	"[": LBracket,
	"]": RBracket,
	"{": LBrace,
	"}": RBrace,
	",": Comma,
	":": Colon,
	".": Dot,
	"@": At,

	"+":  Add,
	"-":  Subtract,
	"*":  Multiply,
	"/":  Divide,
	"%":  Modulo,
	"+%": AddWrap,
	"-%": SubtractWrap,
	"*%": MultiplyWrap,
	"+|": AddSat,
	"-|": SubtractSat,
	"*|": MultiplySat,

	"=":   Equal,
	"+=":  AddEqual,
	"-=":  SubtractEqual,
	"*=":  MultiplyEqual,
	"/=":  DivideEqual,
	"%=":  ModuloEqual,
	"+%=": AddWrapEqual,
	"-%=": SubtractWrapEqual,
	"*%=": MultiplyWrapEqual,
	"+|=": AddSatEqual,
	"-|=": SubtractSatEqual,
	"*|=": MultiplySatEqual,
	"&=":  AndEqual,
	"|=":  PipeEqual,
	"^=":  CaretEqual,
	"<<=": ShiftLeftEqual,
	">>=": ShiftRightEqual,

	"&":  And,
	"|":  Pipe,
	"^":  Caret,
	"~":  Tilde,
	"<<": ShiftLeft,
	">>": ShiftRight,

	"==": EqualEqual,
	"!=": NotEqual,
	"<":  Lt,
	">":  Gt,
	"<=": LtEqual,
	">=": GtEqual,

	"!":  Bang,
	"&&": AndAnd,
	"||": OrOr,

	"?":   Question,
	"??":  QuestionQuestion,
	"?.":  QuestionDot,
	"..":  DotDot,
	"..=": DotDotEqual,
	"<-":  LeftArrow,
	"=>":  FatArrow,
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isDigitBase(c byte, base int) bool {
	switch base {
	case 2:
		return c == '0' || c == '1'
	case 8:
		return c >= '0' && c <= '7'
	case 16:
		return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
	default:
		return isDigit(c)
	}
}

func (l *lexer) peek(n int) byte {
	if l.pos+n < len(l.src) {
		return l.src[l.pos+n]
	}
	return 0
}

func (l *lexer) readEscape() bool {
	if l.peek(0) == '\\' {
		l.pos++
	}
	switch l.peek(0) {
	case 'n', 't', 'r', '0', '\\', '"', '\'':
		l.pos++
		return true
	case 'x':
		if isDigitBase(l.peek(1), 16) && isDigitBase(l.peek(2), 16) {
			l.pos += 3
			return true
		}
		l.pos++
		return false
	default:
		c := l.peek(0)
		if c == 0 || c == '\n' {
			return false
		} else if !isASCII(c) {
			_, step := utf8.DecodeRune(l.src[l.pos:])
			l.pos += step
			return false
		}
		l.pos++
		return false
	}
}

func (l *lexer) emit(kind Kind, pos int, flags ...Flags) {
	var f Flags
	if l.sawNewline {
		f |= NewlineBefore
	}
	if l.sawSpace {
		f |= SpaceBefore
	}
	for _, v := range flags {
		f |= v
	}
	t := Token{
		Kind:  kind,
		Flags: f,
		Start: pos,
		End:   l.pos,
	}
	l.tokens = append(l.tokens, t)
	l.sawSpace = false
	l.sawNewline = false
}

func isASCII(c byte) bool {
	if c < 0x80 {
		return true
	}
	return false
}

func (l *lexer) skip() {
	for {
		switch l.peek(0) {
		case ' ', '\t', '\r':
			l.sawSpace = true
			l.pos++
		case '\n':
			l.sawSpace = true
			l.sawNewline = true
			l.pos++
		case '/':
			if l.peek(1) == '/' {
				for l.pos < len(l.src) && l.peek(0) != '\n' { // while comment has not linebroke AND not at end of file
					l.pos++
				}
				l.sawSpace = true
			} else if l.peek(1) == '*' {
				l.pos += 2

				for l.pos < len(l.src) && !(l.peek(0) == '*' && l.peek(1) == '/') { // while not linebroke AND not at end of comment
					if l.peek(0) == '\n' {
						l.sawNewline = true
					}
					l.pos++
				}
				if l.pos < len(l.src) {
					l.pos += 2
				}
				l.sawSpace = true
			} else {
				return
			}
		default:
			return
		}
	}
}

func (l *lexer) skipDigits(base int) {
	for l.peek(0) == '_' || (l.peek(0) != '_' && isDigitBase(l.peek(0), base)) {
		l.pos++
	}
}

func (l *lexer) lexRawStr(start int) {
	l.pos++ // opening `
	for l.pos < len(l.src) && l.peek(0) != '`' {
		l.pos++
	}
	if l.pos >= len(l.src) {
		l.emit(Invalid, start)
		return
	}
	l.pos++ // closing `
	l.emit(RawStr, start)
}

func (l *lexer) lexOp(start int) {
	for n := 3; n >= 1; n-- { // try ops in order of length desc
		if l.pos+n > len(l.src) {
			continue // oob
		}
		/*
			EXAMPLE
			              vv 2 wide (n=2)
			var foo = bar += 2
			             ^ ^
				         |_|_ l.pos
			               |_ l.pos+n (l.pos+2)
		*/
		if kind, ok := ops[string(l.src[l.pos:l.pos+n])]; ok {
			l.pos += n
			l.emit(kind, start)
			return
		}
	}
	if isASCII(l.peek(0)) {
		l.pos++
	} else {
		_, size := utf8.DecodeRune(l.src[l.pos:])
		l.pos += size
	}
	l.emit(Invalid, start)
}

func (l *lexer) lexIdent(start int) {
	// not past eof and is digit or letter (or _)
	for l.pos < len(l.src) && (isDigit(l.peek(0)) || isLetter(l.peek(0))) {
		l.pos++
	}
	// vvvvv
	// ident
	// ^    ^
	// |____|_ start
	//      |_ l.pos
	res := l.src[start:l.pos]

	kind, ok := keywords[string(res)]

	if ok {
		l.emit(kind, start)
	} else {
		l.emit(Ident, start)
	}
}

func (l *lexer) lexNumber(start int) {
	var kind = Int
	var base int = 10
	var bad bool = false

	if l.peek(0) == '0' {
		switch l.peek(1) {
		case 'x':
			base = 16
		case 'b':
			base = 2
		case 'o':
			base = 8

		}
		if base != 10 {
			l.pos += 2 // to skip past 0x or 0b or 0o
			if !isDigitBase(l.peek(0), base) {
				bad = true
			}
		}
	}
	l.skipDigits(base)
	if base == 10 {
		if l.peek(0) == '.' && isDigit(l.peek(1)) {
			kind = Float
			l.pos++
			l.skipDigits(10)
		}
		var sawExp bool = false
		if l.peek(0) == 'e' || l.peek(0) == 'E' {
			kind = Float
			sawExp = true
			l.pos++
			if l.peek(0) == '+' || l.peek(0) == '-' {
				l.pos++
			}
			if !isDigit(l.peek(0)) {
				bad = true
			}
			l.skipDigits(10)
		}
		if !sawExp {
			first := l.peek(0)
			second := l.peek(1)
			if (first == 'n' || first == 'u' || first == 'm') && second == 's' {
				kind = Duration
				l.pos += 2
			} else if first == 's' || first == 'm' || first == 'h' {
				kind = Duration
				l.pos++
			}
		}
	}
	//
	for isDigit(l.peek(0)) || isLetter(l.peek(0)) {
		bad = true
		l.pos++
	}

	if bad {
		l.emit(Invalid, start)
		return
	}
	l.emit(kind, start)
}

func (l *lexer) lexLifetime(start int) {
	l.pos++
	if isLetter(l.peek(0)) {
		for l.pos < len(l.src) && (isDigit(l.peek(0)) || isLetter(l.peek(0))) {
			l.pos++
		}
		l.emit(Lifetime, start)
	} else {
		l.emit(Invalid, start)
	}
}

func (l *lexer) lexByteStr(start int) {
	l.pos += 2
	esc := false
	ok := true
	for {
		c := l.peek(0)
		if c == '"' {
			l.pos++
			break
		} else if l.pos >= len(l.src) || c == '\n' {
			ok = false
			break
		} else if c == '\\' {
			r := l.readEscape()
			if !r {
				ok = false
			}
			esc = true
		} else if !isASCII(c) {
			ok = false
			_, step := utf8.DecodeRune(l.src[l.pos:])
			l.pos += step
		} else {
			l.pos++
		}
	}
	if !ok {
		l.emit(Invalid, start)
	} else if esc {
		l.emit(ByteStr, start, HasEscapes)
	} else {
		l.emit(ByteStr, start)
	}
}

func (l *lexer) lexByteChar(start int) {
	l.pos += 2
	esc := false
	ok := true
	c := l.peek(0)
	if c == '\'' {
		ok = false
	} else if l.pos >= len(l.src) || c == '\n' {
		ok = false
	} else if c == '\\' {
		r := l.readEscape()
		if !r {
			ok = false
		}
		esc = true
	} else if !isASCII(c) {
		ok = false
		_, step := utf8.DecodeRune(l.src[l.pos:])
		l.pos += step
	} else {
		l.pos++
	}
	//
	if l.peek(0) == '\'' {
		l.pos++
	} else {
		ok = false
		for l.pos < len(l.src) && l.peek(0) != '\'' && l.peek(0) != '\n' {
			l.pos++
		}
		if l.peek(0) == '\'' {
			l.pos++
		}
	}
	//
	if !ok {
		l.emit(Invalid, start)
	} else if esc {
		l.emit(ByteChar, start, HasEscapes)
	} else {
		l.emit(ByteChar, start)
	}
}

func Lex(src []byte) Result {
	l := &lexer{src: src}
	for {
		l.skip()
		start := l.pos
		if start >= len(l.src) {
			l.emit(EOF, start)
			break
		}
		c := l.peek(0)
		switch {
		case c == 'b' && l.peek(1) == '"':
			l.lexByteStr(start)
		case c == 'b' && l.peek(1) == '\'':
			l.lexByteChar(start)
		case isLetter(c):
			l.lexIdent(start)
		case isDigit(c):
			l.lexNumber(start)
		case c == '`':
			l.lexRawStr(start)
		case c == '\'':
			l.lexLifetime(start)
		default:
			l.lexOp(start)
		}
		if l.pos == start { // did not move at all, means broken
			chr, _ := utf8.DecodeRune(l.src[l.pos:])
			panic(fmt.Sprintf("error parsing byte %#U at %d", chr, l.pos))
		}
	}
	return Result{
		Src:    src,
		Tokens: l.tokens,
	}
}
