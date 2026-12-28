package gosmt

import (
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateCall(v *gossa.Call, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(v); ok {
		return cached, nil
	}

	return nil, ssa.Errorf("Call is unresolved", v.Pos())
}

func (Z3) translateBuiltin(v *gossa.Builtin, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Builtin is not supported", v)
}

func (Z3) translateFunction(v *gossa.Function, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Function is not supported", v)
}

func (z Z3) translateParameter(parameter *gossa.Parameter, symbols Symbols) (z3.Value, error) {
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
		sort = z.Ctx.FloatSort(8, 24) //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		sort = z.Ctx.FloatSort(11, 53) //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		sort = z.Ctx.BVSort(width(basic))
	case types.Bool:
		sort = z.Ctx.BoolSort()
	default:
		return nil, ssa.ErrorVf("Parameter type is not supported", parameter)
	}

	x := z.Ctx.Const(parameter.Name(), sort)
	symbols.Set(parameter, x)

	return x, nil
}
