package ast

type Node interface {
	Pos() int
}

// Expr Expression is something that produces a value
// e.g. `"something"`, `true`.
type Expr interface {
	Node
	// exprNode to make them different
	exprNode()
}

// Stmt Statement is something that does something
// let x = 5
// defer file.close()
type Stmt interface {
	Node
	stmtNode()
}

// Decl is something that gives a name to something
// e.g. `const load_bearing_coconut`
// `struct`, `enum`, `interface`, `type`, `error`, `test`, `bench`.
type Decl interface {
	Node
	declNode()
}

const NoTok = -1
