package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateMakeClosure(v *gossa.MakeClosure, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeClosure is not supported", v)
}

func (Z3) translateFreeVar(v *gossa.FreeVar, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FreeVar is not supported", v)
}
