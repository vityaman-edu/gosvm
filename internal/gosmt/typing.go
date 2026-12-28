package gosmt

import (
	"go/types"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateChangeInterface(v *gossa.ChangeInterface, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeInterface is not supported", v)
}

func (Z3) translateChangeType(v *gossa.ChangeType, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeType is not supported", v)
}

func (Z3) translateConvert(v *gossa.Convert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Convert is not supported", v)
}

func (Z3) translateMultiConvert(v *gossa.MultiConvert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MultiConvert is not supported", v)
}

func (Z3) translateTypeAssert(v *gossa.TypeAssert, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", v.Pos())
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
