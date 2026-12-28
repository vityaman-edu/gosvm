package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateNext(v *gossa.Next, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Next is not supported", v)
}

func (Z3) translateRange(v *gossa.Range, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Range is not supported", v.Pos())
}
