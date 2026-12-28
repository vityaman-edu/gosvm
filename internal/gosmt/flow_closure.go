package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translateMakeClosure(_ *smt.Z3, v *gossa.MakeClosure, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeClosure is not supported", v)
}

func translateFreeVar(_ *smt.Z3, v *gossa.FreeVar, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FreeVar is not supported", v)
}
