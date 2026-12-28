package gosmt

import (
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translateCall(_ *smt.Z3, v *gossa.Call, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(v); ok {
		return cached, nil
	}

	return nil, ssa.Errorf("Call is unresolved", v.Pos())
}

func translateBuiltin(_ *smt.Z3, v *gossa.Builtin, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Builtin is not supported", v)
}

func translateFunction(_ *smt.Z3, v *gossa.Function, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Function is not supported", v)
}

func translateParameter(solver *smt.Z3, parameter *gossa.Parameter, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(parameter); ok {
		return cached, nil
	}

	basic, ok := parameter.Type().Underlying().(*types.Basic)
	if !ok {
		return nil, ssa.ErrorVf("Parameter type is not supported", parameter)
	}

	var sort z3.Sort

	switch basic.Kind() {
	case types.Float32:
		sort = solver.Ctx.FloatSort(8, 24) //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		sort = solver.Ctx.FloatSort(11, 53) //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		sort = solver.Ctx.IntSort()
	case types.Bool:
		sort = solver.Ctx.BoolSort()
	default:
		return nil, ssa.ErrorVf("Parameter type is not supported", parameter)
	}

	x := solver.Ctx.Const(parameter.Name(), sort)
	symbols.Set(parameter, x)

	return x, nil
}
