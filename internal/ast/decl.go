package ast

type File struct {
	PkgTok  int
	Name    int
	Imports []*Import
	Decls   []Decl
}

func (f *File) Pos() int {
	return f.PkgTok
}

type Import struct {
	Alias int
	Path  int
}

func (i *Import) Pos() int {
	if i.Alias != NoTok {
		return i.Alias
	}
	return i.Path
}

type ConstDecl struct {
	PubTok   int
	ConstTok int
	Name     int
	Type     Expr
	Value    Expr
}

func (c *ConstDecl) Pos() int {
	if c.PubTok != NoTok {
		return c.PubTok
	}
	return c.ConstTok
}

func (c *ConstDecl) declNode() {}

type Param struct {
	Name int
	Type Expr
}

func (p *Param) Pos() int {
	return p.Name
}

type FnDecl struct {
	PubTok int
	FnTok  int
	Name   int
	Params []*Param
	Result Expr
	Body   *Block
}

func (f *FnDecl) Pos() int {
	if f.PubTok != NoTok {
		return f.PubTok
	}
	return f.FnTok
}

func (f *FnDecl) declNode() {}
