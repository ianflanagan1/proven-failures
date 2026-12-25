package provenfailures

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
)

// guarded reports whether a check around cur, in the same function, proves
// one of the local variables vs non-nil. Nothing out of sight may assign to
// any of vs: no function literal assigns to one and no address of one is
// taken.
func (p proofs) guarded(cur inspector.Cursor, vs []*types.Var) bool {
	if slices.ContainsFunc(vs, func(v *types.Var) bool { return contains(p.Writes.Unstable, v) }) {
		return false
	}
	for child := cur; ; child = child.Parent() {
		switch child.Parent().Node().(type) {
		case nil, *ast.FuncDecl, *ast.FuncLit:
			return false
		}
		if p.parentProves(child, vs) {
			return true
		}
	}
}

// parentProves reports whether the statement or clause whose child is at
// child runs it only when one of vs is non-nil: an if by its condition; a
// case of a switch by what it lists; or a block, or the statements of a
// case, by an earlier if among them that leaves.
func (p proofs) parentProves(child inspector.Cursor, vs []*types.Var) bool {
	switch parent := child.Parent().Node().(type) {
	case *ast.IfStmt:
		return p.branchProves(child.ParentEdgeKind(), parent, vs)
	case *ast.CaseClause:
		return child.ParentEdgeKind() == edge.CaseClause_Body &&
			(p.caseProves(child.Parent(), parent, vs) || p.leftEarly(child, parent.Body, parent, vs))
	case *ast.CommClause:
		return child.ParentEdgeKind() == edge.CommClause_Body && p.leftEarly(child, parent.Body, parent, vs)
	case *ast.BlockStmt:
		return child.ParentEdgeKind() == edge.BlockStmt_List && p.leftEarly(child, parent.List, parent, vs)
	}
	return false
}

// branchProves reports whether the branch of ifs that the edge kind branch
// leads to is taken only when one of vs is non-nil, and assigns to none of
// them: the body, when the condition being true proves it, or the else,
// when its being false does.
func (p proofs) branchProves(branch edge.Kind, ifs *ast.IfStmt, vs []*types.Var) bool {
	switch branch {
	case edge.IfStmt_Body:
		return p.trueProves(ifs.Cond, vs) && !p.Writes.in(vs, ifs.Body)
	case edge.IfStmt_Else:
		return p.falseProves(ifs.Cond, vs) && !p.Writes.in(vs, ifs.Else)
	}
	return false
}

// caseProves reports whether the case clause cc, at cur, is entered only
// when one of vs is non-nil, and assigns to none of them: in a switch with
// no tag, its one expression proves it; in a switch on one of vs, it lists
// only errors proved non-nil, or it is the default and another case lists
// nil. The clause before it must not fall through into it.
func (p proofs) caseProves(cur inspector.Cursor, cc *ast.CaseClause, vs []*types.Var) bool {
	s, ok := cur.Parent().Parent().Node().(*ast.SwitchStmt)
	if !ok || fallenInto(s, cc) || p.Writes.in(vs, cc) {
		return false
	}
	if s.Tag == nil {
		return len(cc.List) == 1 && p.trueProves(cc.List[0], vs)
	}
	if !slices.Contains(vs, variable(p.Pass, s.Tag)) {
		return false
	}
	if cc.List == nil {
		return p.listsNil(s)
	}
	return !slices.ContainsFunc(cc.List, p.mayBeNil)
}

// fallenInto reports whether the clause before cc in the switch s ends
// with fallthrough.
func fallenInto(s *ast.SwitchStmt, cc *ast.CaseClause) bool {
	i := slices.Index(s.Body.List, ast.Stmt(cc))
	if i <= 0 {
		return false
	}
	prev, ok := s.Body.List[i-1].(*ast.CaseClause)
	if !ok || len(prev.Body) == 0 {
		return false
	}
	b, ok := prev.Body[len(prev.Body)-1].(*ast.BranchStmt)
	return ok && b.Tok == token.FALLTHROUGH
}

// listsNil reports whether a case of the switch s lists nil.
func (p proofs) listsNil(s *ast.SwitchStmt) bool {
	for _, stmt := range s.Body.List {
		if cc, ok := stmt.(*ast.CaseClause); ok && slices.ContainsFunc(cc.List, func(e ast.Expr) bool { return isNil(p.Pass, e) }) {
			return true
		}
	}
	return false
}

// leftEarly reports whether an if before child, among the statements in
// list of block, leaves block whenever its condition is true and is false
// only when one of vs is non-nil, with nothing assigning to vs after it in
// block. A function with a goto could jump past the if, so none counts.
func (p proofs) leftEarly(child inspector.Cursor, list []ast.Stmt, block ast.Node, vs []*types.Var) bool {
	_, i := child.ParentEdge()
	if i < 0 || hasGoto(child) {
		return false
	}
	for _, stmt := range list[:i] {
		ifs, ok := stmt.(*ast.IfStmt)
		if !ok || ifs.Else != nil || !p.leaves(ifs.Body) || !p.falseProves(ifs.Cond, vs) {
			continue
		}
		if !p.Writes.between(vs, ifs.End(), block.End()) {
			return true
		}
	}
	return false
}

// leaves reports whether the block body always leaves the statements
// around it: its last statement is a return, a break, a continue or a call
// to panic.
func (p proofs) leaves(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	switch last := body.List[len(body.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return last.Tok == token.BREAK || last.Tok == token.CONTINUE
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		return ok && namesBuiltIn(p.Pass, call.Fun, "panic")
	}
	return false
}

// hasGoto reports whether the function around cur holds a goto.
func hasGoto(cur inspector.Cursor) bool {
	for fn := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		found := false
		ast.Inspect(fn.Node(), func(n ast.Node) bool {
			if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
				found = true
			}
			return !found
		})
		return found
	}
	return false
}

// trueProves reports whether cond being true proves one of vs non-nil:
// v != nil for one of them, or errors.As or errors.Is matching one; either
// side of &&; both sides of ||; or the negation of a condition whose being
// false proves it.
func (p proofs) trueProves(cond ast.Expr, vs []*types.Var) bool {
	switch x := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND:
			return p.trueProves(x.X, vs) || p.trueProves(x.Y, vs)
		case token.LOR:
			return p.trueProves(x.X, vs) && p.trueProves(x.Y, vs)
		case token.NEQ:
			return p.comparesWithNil(x, vs)
		}
	case *ast.UnaryExpr:
		return x.Op == token.NOT && p.falseProves(x.X, vs)
	case *ast.CallExpr:
		return p.matchProves(x, vs)
	}
	return false
}

// matchProves reports whether call being true proves one of vs non-nil:
// errors.As(v, …), or errors.Is(v, a non-nil error), for one of them.
func (p proofs) matchProves(call *ast.CallExpr, vs []*types.Var) bool {
	if len(call.Args) != 2 || !slices.Contains(vs, variable(p.Pass, call.Args[0])) {
		return false
	}
	switch calleeName(p.Pass, call) {
	case "errors.As":
		return true
	case "errors.Is":
		return p.nonNil(call.Args[1])
	}
	return false
}

// falseProves reports whether cond being false proves one of vs non-nil:
// v == nil for one of them; either side of ||; both sides of &&; or the
// negation of a condition whose being true proves it.
func (p proofs) falseProves(cond ast.Expr, vs []*types.Var) bool {
	switch x := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LOR:
			return p.falseProves(x.X, vs) || p.falseProves(x.Y, vs)
		case token.LAND:
			return p.falseProves(x.X, vs) && p.falseProves(x.Y, vs)
		case token.EQL:
			return p.comparesWithNil(x, vs)
		}
	case *ast.UnaryExpr:
		return x.Op == token.NOT && p.trueProves(x.X, vs)
	}
	return false
}

// comparesWithNil reports whether b compares one of vs with nil, on
// either side.
func (p proofs) comparesWithNil(b *ast.BinaryExpr, vs []*types.Var) bool {
	return (slices.Contains(vs, variable(p.Pass, b.X)) && isNil(p.Pass, b.Y)) ||
		(isNil(p.Pass, b.X) && slices.Contains(vs, variable(p.Pass, b.Y)))
}
