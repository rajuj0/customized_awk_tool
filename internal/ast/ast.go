package ast

// Node is the base for every AST node. The marker method prevents unrelated
// types from accidentally implementing it.
type Node interface{ node() }

type Expr interface {
Node
expr()
}

type Stmt interface {
Node
stmt()
}

type NumLit struct{ Val float64 }
type StrLit struct{ Val string }
type FieldExpr struct{ Index Expr } // $index
type VarExpr struct{ Name string }  // bare identifier, e.g. NR, NF, FS, foo

type PrintStmt struct{ Args []Expr }

type Block struct{ Stmts []Stmt }

// A Rule is one pattern-action pair. In Step 1 Pattern is always nil
// (meaning "match every record"). Step 3 fills it in.
type Rule struct {
Action *Block
}

type Program struct{ Rules []*Rule }

func (*NumLit) node()    {}
func (*StrLit) node()    {}
func (*FieldExpr) node() {}
func (*VarExpr) node()   {}
func (*PrintStmt) node() {}
func (*Block) node()     {}
func (*Rule) node()      {}
func (*Program) node()   {}

func (*NumLit) expr()    {}
func (*StrLit) expr()    {}
func (*FieldExpr) expr() {}
func (*VarExpr) expr()   {}

func (*PrintStmt) stmt() {}