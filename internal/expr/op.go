package expr

import (
	"go/constant"
	"go/types"
	"math/big"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gotypes "github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

func (z Z3) translatePhi(v *gossa.Phi, symbols Symbols) (z3.Value, error) {
	return z.translateResolved(v, symbols)
}

func (z Z3) translateConst(literal *gossa.Const, symbols Symbols) (z3.Value, error) {
	if literal.IsNil() {
		return z.translateResolved(literal, symbols)
	}

	switch literal.Value.Kind() {
	case constant.Unknown:
		return nil, ssa.ErrorVf("unknown constant kind", literal)

	case constant.Bool:
		x := constant.BoolVal(literal.Value)

		return z.Bool(x), nil

	case constant.String:
		return z.Bool(false), nil // dummy

	case constant.Int:
		return z.translateConstInt(literal)

	case constant.Float:
		return z.translateConstFloat(literal)

	case constant.Complex:
		return nil, ssa.ErrorVf("Complex constant is not supported", literal)

	default:
		return nil, ssa.ErrorVf("unsupported constant kind %d", literal, literal.Value.Kind())
	}
}

func (z Z3) translateConstInt(literal *gossa.Const) (z3.Value, error) {
	bits := gotypes.Width(literal.Type())
	if bits == 0 {
		return nil, ssa.ErrorVf("unsupported integer constant type %s", literal, literal.Type())
	}

	x, ok := new(big.Int).SetString(literal.Value.ExactString(), 10) //nolint:mnd // decimal string.
	if !ok {
		return nil, ssa.ErrorVf("invalid Int constant %s", literal, literal.Value.ExactString())
	}

	return z.Ctx.FromBigInt(x, z.Ctx.BVSort(bits)), nil
}

func (z Z3) translateConstFloat(literal *gossa.Const) (z3.Value, error) {
	switch literal.Type().Underlying() {
	case types.Typ[types.Float32]:
		x, _ := constant.Float32Val(literal.Value)

		return z.Ctx.FromFloat32(x, z.Ctx.FloatSort(8, 24)), nil //nolint:mnd // IEEE 754 binary32.

	case types.Typ[types.Float64]:
		x, _ := constant.Float64Val(literal.Value)

		return z.Ctx.FromFloat64(x, z.Ctx.FloatSort(11, 53)), nil //nolint:mnd // IEEE 754 binary64.

	default:
		return nil, ssa.ErrorVf("unsupported float constant type %s", literal, literal.Type())
	}
}
