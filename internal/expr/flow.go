package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (z Z3) translateCall(v *gossa.Call, symbols Symbols) (z3.Value, error) {
	return z.translateResolved(v, symbols)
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

	sort, err := TZ3{Z3: z.Z3}.Sort(parameter.Type())
	if err != nil {
		return nil, err
	}

	x := z.Ctx.Const(parameter.Name(), sort)
	symbols.Set(parameter, x)

	return x, nil
}
