package lexer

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
	Semicolon
	// `Kind`s between literalStart -> literalEnd are literals
	literalStart
	Ident
	Lifetime
	Int
	Float
	Duration //5ms, 500s, 50h
	Char
	ByteChar
	Str
	ByteStr
	StrStart // "..{
	StrMid   // { thing }
	StrEnd   // }.."
	FmtSpec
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
	Extend
	Use
	Extern
	If
	Else
	Match
	For
	In
	While
	Loop
	Return
	Break
	Continue
	Defer
	Throw
	Try
	Catch
	InOut
	Take
	Shared
	Dyn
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
	Null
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
	Hash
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
	DivideWrap
	AddSat
	SubtractSat
	AddEqual
	SubtractEqual
	MultiplyEqual
	DivideEqual
	ModuloEqual
	ShiftLeft
	ShiftRight
	ShiftLeftEqual
	ShiftRightEqual
	EqualEqual
	NotEqual
	LtEqual
	Caret
	QuestionQuestion
	QuestionDot
	DotDot
	DotDotEqual
	Arrow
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
	"extend":    Extend,
	"use":       Use,
	"extern":    Extern,
	"if":        If,
	"else":      Else,
	"match":     Match,
	"for":       For,
	"in":        In,
	"while":     While,
	"loop":      Loop,
	"return":    Return,
	"break":     Break,
	"continue":  Continue,
	"defer":     Defer,
	"throw":     Throw,
	"try":       Try,
	"catch":     Catch,
	"inout":     InOut,
	"take":      Take,
	"shared":    Shared,
	"dyn":       Dyn,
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
	"null":      Null,
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func (l *lexer) peek(n int) byte {
	if l.pos+n < len(l.src) {
		return l.src[l.pos+n]
	}
	return 0
}

func (l *lexer) emit(kind Kind, pos int) {
	var f Flags
	if l.sawNewline {
		f |= NewlineBefore
	}
	if l.sawSpace {
		f |= SpaceBefore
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
