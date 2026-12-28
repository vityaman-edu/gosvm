package gosmt

import (
	"go/token"
	"go/types"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translateChangeInterface(_ *smt.Z3, v *gossa.ChangeInterface, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeInterface is not supported", v)
}

func translateChangeType(_ *smt.Z3, v *gossa.ChangeType, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeType is not supported", v)
}

func translateConvert(_ *smt.Z3, v *gossa.Convert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Convert is not supported", v)
}

func translateMultiConvert(_ *smt.Z3, v *gossa.MultiConvert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MultiConvert is not supported", v)
}

func translateTypeAssert(_ *smt.Z3, v *gossa.TypeAssert, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", v.Pos())
}

func toBV(value z3.Value, typ types.Type, pos token.Pos) (z3.BV, error) {
	integer, ok := value.(z3.Int)
	if !ok {
		return z3.BV{}, ssa.Errorf("expected integer operand, got %T", pos, value)
	}

	n := width(typ)
	if n == 0 {
		return z3.BV{}, ssa.Errorf("unsupported integer operand type %s", pos, typ)
	}

	return integer.ToBV(n), nil
}

func fromBV(value z3.Value, typ types.Type, pos token.Pos) (z3.Value, error) {
	bits, ok := value.(z3.BV)
	if !ok {
		return nil, ssa.Errorf("expected bitvector result, got %T", pos, value)
	}

	switch sign(typ) {
	case -1:
		return bits.SToInt(), nil
	case +1:
		return bits.UToInt(), nil
	default:
		return nil, ssa.Errorf("unsupported integer result type %s", pos, typ)
	}
}

func sign(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	i := basic.Info()
	switch {
	case i&types.IsUnsigned != 0:
		return +1
	case i&types.IsInteger != 0:
		return -1
	default:
		return 0
	}
}

func width(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	switch basic.Kind() {
	case types.Int8, types.Uint8:
		return 8 //nolint:mnd // no way
	case types.Int16, types.Uint16:
		return 16 //nolint:mnd // no way
	case types.Int32, types.Uint32:
		return 32 //nolint:mnd // no way
	case types.Int64, types.Uint64:
		return 64 //nolint:mnd // no way
	case types.Int, types.Uint, types.Uintptr:
		return strconv.IntSize
	default:
		return 0
	}
}
