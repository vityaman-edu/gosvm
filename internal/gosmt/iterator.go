package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translateNext(_ *smt.Z3, v *gossa.Next, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Next is not supported", v)
}

func translateRange(_ *smt.Z3, v *gossa.Range, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Range is not supported", v.Pos())
}
