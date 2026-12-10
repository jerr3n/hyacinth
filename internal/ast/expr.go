package ast

import "github.com/jerr3n/hyacinth/internal/lexer"

type Ident struct {
	Tok int
}

func (i *Ident) Pos() int {
	return i.Tok
}

func (i *Ident) exprNode() {}

type StrLit struct {
	Tok int
}

func (s *StrLit) Pos() int {
	return s.Tok
}

func (s *StrLit) exprNode() {}

type Selector struct {
	X        Expr
	Name     int
	Optional bool
}

func (s *Selector) Pos() int {
	return s.X.Pos()
}

func (s *Selector) exprNode() {

}

type Call struct {
	Fn     Expr
	LParen int
	Args   []Expr
	RParen int
}

func (c *Call) Pos() int {
	return c.Fn.Pos()
}

func (c *Call) exprNode() {

}

type Try struct {
	TryTok int
	X      Expr
}

func (t *Try) Pos() int {
	return t.TryTok
}

func (t *Try) exprNode() {}

type Catch struct {
	// X is what may fail
	X        Expr
	CatchTok int
	Body     *Block
	ErrName  int
}

func (c *Catch) Pos() int {
	return c.X.Pos()
}

func (c *Catch) exprNode() {}

type Comptime struct {
	ComptimeTok int
	Body        *Block
}

func (c *Comptime) Pos() int {
	return c.ComptimeTok
}

func (c *Comptime) exprNode() {}

type Arg struct {
	Name  int
	Mode  ParamMode
	Value Expr
}
type KeyValue struct {
	Key   Expr
	Value Expr
}

type MatchArm struct {
	Pat   Pat
	Guard Expr
	Arrow int
	Body  Expr
}

type SelectArm struct {
	Comm  Stmt
	Arrow int
}

type Bad struct {
	Tok int
}

func (x *Bad) Pos() int {
	return x.Tok
}

func (x *Bad) exprNode() {}

type InterpStr struct {
	Lits  []int
	Exprs []Expr
	Specs []int
}

func (x *InterpStr) Pos() int {
	return x.Lits[0]
}

func (x *InterpStr) exprNode() {}

type DotName struct {
	Dot  int
	Name int
}

func (x *DotName) Pos() int {
	return x.Dot
}

func (x *DotName) exprNode() {}

type List struct {
	LBracket int
	Elems    []Expr
	RBracket int
}

func (x *List) Pos() int {
	return x.LBracket
}

func (x *List) exprNode() {}

type Tuple struct {
	LParen int
	Elems  []Expr
	RParen int
}

func (x *Tuple) Pos() int {
	return x.LParen
}

func (x *Tuple) exprNode() {}

type Paren struct {
	LParen int
	X      Expr
	RParen int
}

func (x *Paren) Pos() int {
	return x.LParen
}

func (x *Paren) exprNode() {}

type Composite struct {
	Type   Expr
	LBrace int
	Elems  []*KeyValue
	RBrace int
}

func (x *Composite) Pos() int {
	return x.LBrace
}

func (x *Composite) exprNode() {}

type Closure struct {
	Params []*Param
	Arrow  int
	Body   Expr
}

func (x *Closure) Pos() int {
	return x.Arrow
}

func (x *Closure) exprNode() {}

type Unary struct {
	Op    lexer.Kind
	OpTok int
	X     Expr
}

func (x *Unary) Pos() int {
	return x.OpTok
}

func (x *Unary) exprNode() {}

type Binary struct {
	Op    lexer.Kind
	OpTok int
	X     Expr
	Y     Expr
}

func (x *Binary) Pos() int {
	return x.OpTok
}

func (x *Binary) exprNode() {}

type Range struct {
	Lo        Expr
	Inclusive bool
	OpTok     int
	Hi        Expr
}

func (x *Range) Pos() int {
	return x.OpTok
}

func (x *Range) exprNode() {}

type DynField struct {
	X        Expr
	LBracket int
	Field    Expr
	RBracket int
}

func (x *DynField) Pos() int {
	return x.LBracket
}

func (x *DynField) exprNode() {}

type Index struct {
	X        Expr
	LBracket int
	Indices  []Expr
	RBracket int
}

func (x *Index) Pos() int {
	return x.LBracket
}

func (x *Index) exprNode() {}

type Note struct {
	X    Expr
	Note int
	Msg  Expr
}

func (x *Note) Pos() int {
	return x.Note
}

func (x *Note) exprNode() {}

type If struct {
	Comptime bool
	Tok      int
	Pat      Pat
	Cond     Expr
	Then     *Block
	Else     ElseBranch
}

func (x *If) Pos() int {
	return x.Tok
}

func (x *If) exprNode() {}

func (x *If) elseBranch() {}

type Match struct {
	Tok    int
	X      Expr
	LBrace int
	Arms   []*MatchArm
	RBrace int
}

func (x *Match) Pos() int {
	return x.Tok
}

func (x *Match) exprNode() {}

type Select struct {
	Tok    int
	LBrace int
	Arms   []*SelectArm
	RBrace int
}

func (x *Select) Pos() int {
	return x.Tok
}

func (x *Select) exprNode() {}

type Scope struct {
	Tok  int
	Args []*Arg
	Body *Block
}

func (x *Scope) Pos() int {
	return x.Tok
}

func (x *Scope) exprNode() {}

type Region struct {
	Tok  int
	Args []*Arg
	Body *Block
}

func (x *Region) Pos() int {
	return x.Tok
}

func (x *Region) exprNode() {}

type Unsafe struct {
	Tok  int
	Body *Block
}

func (x *Unsafe) Pos() int {
	return x.Tok
}

func (x *Unsafe) exprNode() {}

type Spawn struct {
	Tok  int
	Body *Block
}

func (x *Spawn) Pos() int {
	return x.Tok
}

func (x *Spawn) exprNode() {}

type Wrap struct {
	Kind WrapKind
	Kw   int
	X    Expr
}

func (x *Wrap) Pos() int {
	return x.Kw
}

func (x *Wrap) exprNode() {}
