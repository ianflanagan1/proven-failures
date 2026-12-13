package provenfailures

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
)

// lastOperandBeside returns, for the expression at cur when it, through any
// parentheses around it, is a result operand of a return other than the
// last, the return's last operand and the type of the last result, beside
// true.
func lastOperandBeside(pass *analysis.Pass, cur inspector.Cursor) (ast.Expr, types.Type, bool) {
	place := unparen(cur)
	ek, i := place.ParentEdge()
	if ek != edge.ReturnStmt_Results {
		return nil, nil, false
	}
	ret, ok := place.Parent().Node().(*ast.ReturnStmt)
	if !ok {
		return nil, nil, false
	}
	last := len(ret.Results) - 1
	if i == last {
		return nil, nil, false
	}
	sig := enclosingSignature(pass, place.Parent())
	if sig == nil || sig.Results().Len() != len(ret.Results) {
		return nil, nil, false
	}
	return ret.Results[last], sig.Results().At(last).Type(), true
}

// unparen returns the cursor of the outermost parenthesised expression
// around the expression at cur, or cur when there is none.
func unparen(cur inspector.Cursor) inspector.Cursor {
	outermost := cur
	for {
		if _, ok := outermost.Parent().Node().(*ast.ParenExpr); !ok {
			return outermost
		}
		outermost = outermost.Parent()
	}
}

// enclosingSignature returns the signature of the innermost function
// declaration or literal at or around cur, or nil when there is none.
func enclosingSignature(pass *analysis.Pass, cur inspector.Cursor) *types.Signature {
	for f := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch n := f.Node().(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				return fn.Signature()
			}
			return nil
		case *ast.FuncLit:
			sig, _ := pass.TypesInfo.TypeOf(n).(*types.Signature)
			return sig
		}
	}
	return nil
}

// ownReturns returns the cursors of the returns in the function declared at
// decl, leaving out those of function literals within it, beside true, or
// nil beside false when one of them is bare.
func ownReturns(decl inspector.Cursor) ([]inspector.Cursor, bool) {
	var rets []inspector.Cursor
	bare := false
	decl.Inspect([]ast.Node{(*ast.FuncLit)(nil), (*ast.ReturnStmt)(nil)}, func(cur inspector.Cursor) bool {
		ret, ok := cur.Node().(*ast.ReturnStmt)
		if !ok {
			return false
		}
		rets = append(rets, cur)
		bare = bare || len(ret.Results) == 0
		return true
	})
	if bare {
		return nil, false
	}
	return rets, true
}
