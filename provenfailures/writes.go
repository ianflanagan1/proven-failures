package provenfailures

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

// writes holds where the package gives its variables values, and which.
type writes struct {
	Pass *analysis.Pass
	// Positions holds, for each variable, the positions where the package
	// assigns to it, outside its declaration, or takes its address.
	Positions map[*types.Var][]token.Pos
	// Unstable holds each variable whose address is taken, or
	// that a function literal assigns to without declaring it: code that
	// a check of it can't see may change it.
	Unstable map[*types.Var]struct{}
	// Defs holds, for each variable, the values its declaration and
	// assignments give it, when each gives it one value alone.
	Defs map[*types.Var][]ast.Expr
	// Undefined holds each variable that something gives a value
	// Defs can't hold: what a parameter, a named result or a type switch's
	// variable starts with, a declaration with no value, an assignment of one
	// of several results, an operator assignment, a range clause or an
	// address taken.
	Undefined map[*types.Var]struct{}
}

func newWrites(pass *analysis.Pass, in *inspector.Inspector) writes {
	w := writes{
		Pass:      pass,
		Positions: map[*types.Var][]token.Pos{},
		Unstable:  map[*types.Var]struct{}{},
		Defs:      map[*types.Var][]ast.Expr{},
		Undefined: map[*types.Var]struct{}{},
	}
	kinds := []ast.Node{
		(*ast.AssignStmt)(nil), (*ast.IncDecStmt)(nil), (*ast.RangeStmt)(nil), (*ast.UnaryExpr)(nil), (*ast.ValueSpec)(nil),
		(*ast.FuncType)(nil), (*ast.CaseClause)(nil),
	}
	for cur := range in.Root().Preorder(kinds...) {
		switch n := cur.Node().(type) {
		case *ast.AssignStmt:
			w.recordAssignment(cur, n)
		case *ast.ValueSpec:
			w.recordDeclaration(n)
		case *ast.IncDecStmt:
			w.write(cur, n.X)
		case *ast.RangeStmt:
			w.recordRange(cur, n)
		case *ast.UnaryExpr:
			w.recordAddress(n)
		case *ast.FuncType:
			w.recordStart(n.Params)
			w.recordStart(n.Results)
		case *ast.CaseClause:
			w.recordCase(n)
		}
	}
	return w
}

// recordStart records that each variable that fields, a function's
// parameters or results, names starts with a value that Defs can't hold: the
// caller's argument, or the zero value.
func (w writes) recordStart(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			w.undefine(name)
		}
	}
}

// recordCase records that the variable a type switch declares for its case
// clause cc, if any, starts with a value that Defs can't hold.
func (w writes) recordCase(cc *ast.CaseClause) {
	if v, ok := w.Pass.TypesInfo.Implicits[cc].(*types.Var); ok {
		w.Undefined[v] = struct{}{}
	}
}

// recordAssignment records what the assignment or short variable
// declaration assign, at cur, gives each variable on its left: the value
// opposite it, or, from an operator assignment or a call with several
// results, one that Defs can't hold.
func (w writes) recordAssignment(cur inspector.Cursor, assign *ast.AssignStmt) {
	single := (assign.Tok == token.ASSIGN || assign.Tok == token.DEFINE) && len(assign.Lhs) == len(assign.Rhs)
	for i, lhs := range assign.Lhs {
		w.write(cur, lhs)
		if single {
			w.define(lhs, assign.Rhs[i])
		} else {
			w.undefine(lhs)
		}
	}
}

// recordDeclaration records what the var declaration spec gives each
// variable it declares: the value opposite it, or, with no values or a call
// with several results, one that Defs can't hold.
func (w writes) recordDeclaration(spec *ast.ValueSpec) {
	for i, name := range spec.Names {
		if len(spec.Values) == len(spec.Names) {
			w.define(name, spec.Values[i])
		} else {
			w.undefine(name)
		}
	}
}

// recordRange records that the range clause of loop, at cur, gives its key
// and value variables values that Defs can't hold, and assigns to them when
// it doesn't declare them.
func (w writes) recordRange(cur inspector.Cursor, loop *ast.RangeStmt) {
	if loop.Tok == token.ASSIGN {
		w.write(cur, loop.Key)
		w.write(cur, loop.Value)
	}
	w.undefine(loop.Key)
	w.undefine(loop.Value)
}

// recordAddress records, when e takes the address of a variable, that code
// out of sight may change it from there on.
func (w writes) recordAddress(e *ast.UnaryExpr) {
	if v := variable(w.Pass, e.X); v != nil && e.Op == token.AND {
		w.Unstable[v] = struct{}{}
		w.Undefined[v] = struct{}{}
		w.Positions[v] = append(w.Positions[v], e.Pos())
	}
}

// define records value as one that the declaration or assignment of the
// variable lhs names gives it.
func (w writes) define(lhs ast.Expr, value ast.Expr) {
	if v := assigned(w.Pass, lhs); v != nil {
		w.Defs[v] = append(w.Defs[v], value)
	}
}

// undefine records that the variable lhs names, if any, is given a value
// that Defs can't hold.
func (w writes) undefine(lhs ast.Expr) {
	if v := assigned(w.Pass, lhs); v != nil {
		w.Undefined[v] = struct{}{}
	}
}

// write records an assignment, at cur, to the expression e when it names
// a variable.
func (w writes) write(cur inspector.Cursor, e ast.Expr) {
	v := variable(w.Pass, e)
	if v == nil {
		return
	}
	w.Positions[v] = append(w.Positions[v], e.Pos())
	if lit := innermostFuncLit(cur); lit != nil && (v.Pos() < lit.Pos() || v.Pos() >= lit.End()) {
		w.Unstable[v] = struct{}{}
	}
}

// in reports whether the package assigns to one of vs inside node.
func (w writes) in(vs []*types.Var, node ast.Node) bool {
	return w.between(vs, node.Pos(), node.End())
}

// between reports whether the package assigns to one of vs at a position
// from start up to end.
func (w writes) between(vs []*types.Var, start token.Pos, end token.Pos) bool {
	for _, v := range vs {
		for _, pos := range w.Positions[v] {
			if pos >= start && pos < end {
				return true
			}
		}
	}
	return false
}

// assigned returns the variable that lhs, the left of a declaration or
// assignment, names, whether it declares it or uses it, or nil.
func assigned(pass *analysis.Pass, lhs ast.Expr) *types.Var {
	if lhs == nil {
		return nil
	}
	id, ok := ast.Unparen(lhs).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := pass.TypesInfo.ObjectOf(id).(*types.Var)
	return v
}

// variable returns the variable that e names, or nil. A name that a short
// variable declaration declares isn't a use, so it gives nil; one it
// redeclares is.
func variable(pass *analysis.Pass, e ast.Expr) *types.Var {
	if e == nil {
		return nil
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := pass.TypesInfo.Uses[id].(*types.Var)
	return v
}

// innermostFuncLit returns the innermost function literal around cur, or
// nil when there is none.
func innermostFuncLit(cur inspector.Cursor) ast.Node {
	for lit := range cur.Enclosing((*ast.FuncLit)(nil)) {
		return lit.Node()
	}
	return nil
}
