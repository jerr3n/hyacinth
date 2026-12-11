package ast

type FieldPat struct {
	Name int
	Pat  Pat
}

func (x *FieldPat) Pos() int {
	return x.Name
}

type BindPat struct {
	Mut  bool
	Name int
}

func (x *BindPat) Pos() int {
	return x.Name
}

func (x *BindPat) patNode() {}

type ExprPat struct {
	X Expr
}

func (x *ExprPat) Pos() int {
	return x.X.Pos()
}

func (x *ExprPat) patNode() {}

type OrPat struct {
	Alts []Pat
}

func (x *OrPat) Pos() int {
	return x.Alts[0].Pos()
}

func (x *OrPat) patNode() {}

type TuplePat struct {
	LParen int
	Elems  []Pat
	RParen int
}

func (x *TuplePat) Pos() int {
	return x.LParen
}

func (x *TuplePat) patNode() {}

type ListPat struct {
	LBracket int
	Elems    []Pat
	RBracket int
}

func (x *ListPat) Pos() int {
	return x.LBracket
}

func (x *ListPat) patNode() {}

type RestPat struct {
	DotDot int
}

func (x *RestPat) Pos() int {
	return x.DotDot
}

func (x *RestPat) patNode() {}

type StructPat struct {
	LBrace int
	Fields []*FieldPat
	Rest   bool
	RBrace int
}

func (x *StructPat) Pos() int {
	return x.LBrace
}

func (x *StructPat) patNode() {}

type VariantPat struct {
	Dot    int
	Name   int
	Args   []Pat
	Struct *StructPat
}

func (x *VariantPat) Pos() int {
	if x.Dot != NoTok {
		return x.Dot
	}
	return x.Name
}

func (x *VariantPat) patNode() {}
