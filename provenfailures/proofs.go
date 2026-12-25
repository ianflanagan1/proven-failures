package provenfailures

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// proofs holds the variables and functions of the package whose error is
// proved non-nil wherever it is, and proves from them, and from the checks
// around a place, what is non-nil there.
type proofs struct {
	Pass   *analysis.Pass
	Writes writes
	// Sentinels holds each package-level error variable of the
	// package whose initial value is non-nil and that no code assigns to.
	Sentinels map[*types.Var]struct{}
	// Helpers holds each function of the package whose one result
	// is an error that each of its returns proves non-nil.
	Helpers map[*types.Func]struct{}
	// Defined holds each local error variable whose every value,
	// in its declaration and each assignment, is proved non-nil wherever
	// it is, and that nothing out of sight changes.
	Defined map[*types.Var]struct{}
}

// newProofs starts with every candidate for Sentinels, Helpers and Defined
// and drops those whose values aren't proved non-nil, until none is
// dropped, so that a sentinel may be built by a helper, a helper may return
// a sentinel, and a helper may call itself.
func newProofs(pass *analysis.Pass, in *inspector.Inspector) proofs {
	w := newWrites(pass, in)
	inits := sentinelInits(pass, w)
	returns := helperReturns(pass, in)
	defs := localDefs(pass, w)
	p := proofs{
		Pass:      pass,
		Writes:    w,
		Sentinels: keySet(inits),
		Helpers:   keySet(returns),
		Defined:   keySet(defs),
	}
	for dropped := true; dropped; {
		sentinels := dropUnproved(p.Sentinels, func(v *types.Var) bool { return p.nonNil(inits[v]) })
		helpers := dropUnproved(p.Helpers, func(fn *types.Func) bool { return p.allNonNil(returns[fn]) })
		defined := dropUnproved(p.Defined, func(v *types.Var) bool { return !slices.ContainsFunc(defs[v], p.mayBeNil) })
		dropped = sentinels || helpers || defined
	}
	return p
}

// keySet returns the set of m's keys.
func keySet[K comparable, V any](m map[K]V) map[K]struct{} {
	set := make(map[K]struct{}, len(m))
	for k := range m {
		set[k] = struct{}{}
	}
	return set
}

// contains reports whether set holds k.
func contains[K comparable](set map[K]struct{}, k K) bool {
	_, ok := set[k]
	return ok
}

// dropUnproved deletes from candidates each that proved doesn't hold of,
// and reports whether it deleted any.
func dropUnproved[K comparable](candidates map[K]struct{}, proved func(K) bool) bool {
	before := len(candidates)
	maps.DeleteFunc(candidates, func(k K, _ struct{}) bool { return !proved(k) })
	return len(candidates) < before
}

// sentinelInits maps each package-level error variable of the package that
// no code assigns to, the candidates for sentinels, to its initial value,
// leaving out one that has none of its own.
func sentinelInits(pass *analysis.Pass, w writes) map[*types.Var]ast.Expr {
	inits := map[*types.Var]ast.Expr{}
	for _, init := range pass.TypesInfo.InitOrder {
		if len(init.Lhs) == 1 && isErrorInterface(init.Lhs[0].Type()) && len(w.Positions[init.Lhs[0]]) == 0 {
			inits[init.Lhs[0]] = init.Rhs
		}
	}
	return inits
}

// helperReturns maps each function the package declares whose one result
// is an error, the candidates for helpers, to the cursors of its returns,
// leaving out a function with a bare return.
func helperReturns(pass *analysis.Pass, in *inspector.Inspector) map[*types.Func][]inspector.Cursor {
	returns := map[*types.Func][]inspector.Cursor{}
	for decl := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd, ok := decl.Node().(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !ok || fn.Signature().Results().Len() != 1 || !types.Identical(fn.Signature().Results().At(0).Type(), errorType()) {
			continue
		}
		if rets, ok := ownReturns(decl); ok {
			returns[fn] = rets
		}
	}
	return returns
}

// localDefs maps each local error variable whose every value w holds, and
// that nothing out of sight changes, to those values.
func localDefs(pass *analysis.Pass, w writes) map[*types.Var][]ast.Expr {
	local := map[*types.Var][]ast.Expr{}
	for v, defs := range w.Defs {
		if !contains(w.Undefined, v) && !contains(w.Unstable, v) && isErrorInterface(v.Type()) && v.Parent() != pass.Pkg.Scope() {
			local[v] = defs
		}
	}
	return local
}

// nilableErrorVars returns the package-level error variables of the package
// that aren't sentinels, in source order.
func (p proofs) nilableErrorVars(in *inspector.Inspector) []*types.Var {
	var nilable []*types.Var
	for cur := range in.Root().Preorder((*ast.ValueSpec)(nil)) {
		spec, ok := cur.Node().(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, name := range spec.Names {
			v, ok := p.Pass.TypesInfo.Defs[name].(*types.Var)
			if ok && v.Parent() == p.Pass.Pkg.Scope() && isErrorInterface(v.Type()) && !contains(p.Sentinels, v) {
				nilable = append(nilable, v)
			}
		}
	}
	return nilable
}

// allNonNil reports whether the error each return at rets returns is
// proved non-nil there.
func (p proofs) allNonNil(rets []inspector.Cursor) bool {
	for _, cur := range rets {
		ret, ok := cur.Node().(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 || !p.nonNilAt(cur, ret.Results[0]) {
			return false
		}
	}
	return true
}

// nonNilAt reports whether the error e is non-nil where cur is: it is
// non-nil wherever it is; or it is a local variable that a check around
// cur proved non-nil; or it is errors.Join of arguments of which one is
// non-nil wherever it is, or of local variables that a check around cur
// proved one of non-nil.
func (p proofs) nonNilAt(cur inspector.Cursor, e ast.Expr) bool {
	if p.nonNil(e) {
		return true
	}
	if v := p.local(e); v != nil {
		return p.guarded(cur, []*types.Var{v})
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || calleeName(p.Pass, call) != "errors.Join" || call.Ellipsis.IsValid() {
		return false
	}
	var vs []*types.Var
	for _, arg := range call.Args {
		if p.nonNil(arg) {
			return true
		}
		if v := p.local(arg); v != nil {
			vs = append(vs, v)
		}
	}
	return len(vs) > 0 && p.guarded(cur, vs)
}

// local returns the local variable that e names, or nil.
func (p proofs) local(e ast.Expr) *types.Var {
	v := variable(p.Pass, e)
	if v == nil || v.IsField() || v.Parent() == p.Pass.Pkg.Scope() {
		return nil
	}
	return v
}

// mayBeNil reports whether the error e isn't proved non-nil wherever it is
// evaluated.
func (p proofs) mayBeNil(e ast.Expr) bool { return !p.nonNil(e) }

// nonNil reports whether the error e is non-nil wherever it is evaluated:
// a value of a type that isn't an interface, which an interface holding it
// never equals nil for; a call to errors.New, fmt.Errorf or a helper; a
// sentinel; or a local variable whose every value is.
func (p proofs) nonNil(e ast.Expr) bool {
	operand := ast.Unparen(e)
	tv, ok := p.Pass.TypesInfo.Types[operand]
	if !ok || tv.IsNil() {
		return false
	}
	if !types.IsInterface(tv.Type) {
		return true
	}
	switch x := operand.(type) {
	case *ast.CallExpr:
		fn, ok := typeutil.Callee(p.Pass.TypesInfo, x).(*types.Func)
		return ok && (fn.FullName() == "errors.New" || fn.FullName() == "fmt.Errorf" || contains(p.Helpers, fn))
	case *ast.Ident:
		obj := p.Pass.TypesInfo.Uses[x]
		v, isVar := obj.(*types.Var)
		return p.isSentinel(obj) || (isVar && contains(p.Defined, v))
	case *ast.SelectorExpr:
		return p.isSentinel(p.Pass.TypesInfo.Uses[x.Sel])
	}
	return false
}

// isSentinel reports whether obj is a package-level error variable that is
// never nil: one of this package's that Sentinels holds, or one of another
// package's, which is trusted. Another package's own NilableErrorVars hold
// it when it may be nil.
func (p proofs) isSentinel(obj types.Object) bool {
	v, ok := obj.(*types.Var)
	if !ok || v.IsField() || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return false
	}
	if v.Pkg() == p.Pass.Pkg {
		return contains(p.Sentinels, v)
	}
	return true
}

// isNil reports whether e is the built-in nil.
func isNil(pass *analysis.Pass, e ast.Expr) bool { return namesBuiltIn(pass, e, "nil") }

// namesBuiltIn reports whether e names the built-in name, such as false,
// and not a declaration that shadows it.
func namesBuiltIn(pass *analysis.Pass, e ast.Expr, name string) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup(name)
}

// calleeName returns the full name of the function call calls, as
// errors.New, or "" when it calls no declared function.
func calleeName(pass *analysis.Pass, call *ast.CallExpr) string {
	if fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func); ok {
		return fn.FullName()
	}
	return ""
}

func errorType() types.Type { return types.Universe.Lookup("error").Type() }

// isErrorInterface reports whether t is an interface type that implements
// error, such as error itself.
func isErrorInterface(t types.Type) bool {
	iface, ok := errorType().Underlying().(*types.Interface)
	return ok && types.IsInterface(t) && types.Implements(t, iface)
}
