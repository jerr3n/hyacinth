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

// Pat is a pattern
type Pat interface {
	Node
	patNode()
}

type ElseBranch interface {
	Node
	elseNode()
}

const NoTok = -1

type Vis int

const (
	Private Vis = iota
	Public
	PubMod
)

type ParamMode int

const (
	Borrow Vis = iota
	Mut
	Take
)

type WrapKind int

const (
	Shared WrapKind = iota
	SharedMut
	Locked
)

type QualKind int

const (
	QualShared = iota
	QualSharedMut
	QualLocked
	QualWeak
	QualView
)

type Attr struct {
	At   int
	Name Expr
	Args []Expr
}
