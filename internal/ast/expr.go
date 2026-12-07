package ast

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
	X    Expr
	Name int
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
