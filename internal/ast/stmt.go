package ast

// Block -> {...}
type Block struct {
	LBrace int
	Stmts  []Stmt
	RBrace int
}

func (b *Block) Pos() int {
	return b.LBrace
}

func (b *Block) stmtNode() {}

type ExprStmt struct {
	X Expr
}

func (x *ExprStmt) Pos() int {
	return x.X.Pos()
}

func (x *ExprStmt) stmtNode() {}

type Return struct {
	ReturnTok int
	Value     Expr
}

func (r *Return) Pos() int {
	return r.ReturnTok
}

func (r *Return) stmtNode() {}
