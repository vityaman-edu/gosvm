package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

type TZ3 = types.Z3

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
