package provenfailures_test

import (
	"errors"
	"flag"
	"go/ast"
	"go/parser"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
)

// Fixtures live under testdata/src at import paths below example.com.
//
// The analyzer reports nothing, so its result is tested with probe, a
// test-only analyzer that reports what the result says.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), newProbe(), pkg)
}

// newProbe returns an analyzer that reports, from the provenfailures result,
// each package-level error variable that may be nil, and each expression
// that is returned beside a failure or beside an unproved error. An
// expression it doesn't report is neither, so a fixture's line with no want
// expectation states that too.
func newProbe() *analysis.Analyzer {
	provenfailuresAnalyzer := provenfailures.NewAnalyzer()
	return &analysis.Analyzer{
		Name:             "probe",
		Doc:              "reports what the provenfailures result says",
		Requires:         []*analysis.Analyzer{inspect.Analyzer, provenfailuresAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("probe", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			res, ok := pass.ResultOf[provenfailuresAnalyzer].(provenfailures.Result)
			if !ok {
				return nil, errors.New("no provenfailures result")
			}
			in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, errors.New("no inspector result")
			}
			for _, v := range res.NilableErrorVars {
				pass.Reportf(v.Pos(), "%s may be nil", v.Name())
			}
			for cur := range in.Root().Preorder() {
				if e, ok := cur.Node().(ast.Expr); ok {
					reportOperand(pass, res, cur, e)
				}
			}
			return nil, nil
		},
	}
}

func reportOperand(pass *analysis.Pass, res provenfailures.Result, cur inspector.Cursor, e ast.Expr) {
	if res.ReturnedBesideFailure(cur) {
		pass.Reportf(e.Pos(), "beside a failure")
	}
	if operand, ok := res.UnprovedError(cur); ok {
		pass.Reportf(e.Pos(), "beside unproved %s", types.ExprString(operand))
	}
}

func TestOnlyAnOperandBesideAnErrorOrFalseAsTheLastResultIsBesideAFailure(t *testing.T) {
	run(t, "example.com/operands")
}

func TestAnErrorIsProvedByAConcreteTypeOrANewError(t *testing.T) {
	run(t, "example.com/concrete")
}

func TestAPackageLevelErrorVariableIsProvedByItsInitialValueWhenNothingAssignsToIt(t *testing.T) {
	run(t, "example.com/sentinels")
}

func TestACallIsProvedWhenEveryReturnOfTheFunctionIs(t *testing.T) {
	run(t, "example.com/helpers")
}

func TestALocalVariableIsProvedWhenEveryValueItIsGivenIs(t *testing.T) {
	run(t, "example.com/locals")
}

func TestAVariableIsProvedInTheBranchOfAnIfThatChecksIt(t *testing.T) {
	run(t, "example.com/branches")
}

func TestAConditionProvesOnlyWhatItsValueImplies(t *testing.T) {
	run(t, "example.com/conditions")
}

func TestACheckProvesNothingOfAVariableThatMayChangeAfterIt(t *testing.T) {
	run(t, "example.com/changes")
}

func TestAVariableIsProvedInTheSwitchCaseThatChecksIt(t *testing.T) {
	run(t, "example.com/switches")
}

func TestAVariableIsProvedAfterAnIfThatLeavesWhenItIsNil(t *testing.T) {
	run(t, "example.com/earlyexits")
}

func TestErrorsJoinIsProvedByAnyOneOfItsArguments(t *testing.T) {
	run(t, "example.com/joins")
}

func TestTestFilesAreReadToo(t *testing.T) {
	run(t, "example.com/testfiles")
}

func TestTheHintSaysHowToProveTheErrorNonNil(t *testing.T) {
	const fresh = "or return a new error from errors.New or fmt.Errorf, so that a nil error never hands the caller a zero value as a success"
	for _, tt := range []struct{ name, operand, want string }{
		{"a variable is tested by name", "err", "test err != nil before this return, and return the zero value only where it holds, " + fresh},
		{"a variable in parentheses is tested by name", "(err)", "test err != nil before this return, and return the zero value only where it holds, " + fresh},
		{"a call is assigned to a variable first", "write()", "assign it to a variable and test that != nil before this return, " + fresh},
		{"a field is assigned to a variable first", "s.Err", "assign it to a variable and test that != nil before this return, " + fresh},
	} {
		t.Run(tt.name, func(t *testing.T) {
			operand, err := parser.ParseExpr(tt.operand)
			if err != nil {
				t.Fatal(err)
			}
			if got := provenfailures.ProveHint(operand); got != tt.want {
				t.Errorf("ProveHint(%s) = %q, want %q", tt.operand, got, tt.want)
			}
		})
	}
}
