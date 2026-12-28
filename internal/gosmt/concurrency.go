package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateMakeChan(v *gossa.MakeChan, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeChan is not supported", v)
}

func (Z3) translateSelect(v *gossa.Select, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Select is not supported", v.Pos())
}
