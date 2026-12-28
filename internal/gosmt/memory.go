package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (Z3) translateAlloc(v *gossa.Alloc, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Alloc is not supported", v)
}

func (Z3) translateExtract(v *gossa.Extract, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Extract is not supported", v)
}

func (Z3) translateField(v *gossa.Field, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Field is not supported", v)
}

func (Z3) translateFieldAddr(v *gossa.FieldAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FieldAddr is not supported", v)
}

func (Z3) translateIndex(v *gossa.Index, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Index is not supported", v)
}

func (Z3) translateIndexAddr(v *gossa.IndexAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("IndexAddr is not supported", v)
}

func (Z3) translateLookup(v *gossa.Lookup, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Lookup is not supported", v)
}

func (z Z3) translateMakeInterface(v *gossa.MakeInterface, symbols Symbols) (z3.Value, error) {
	return z.TranslateValue(v.X, symbols)
}

func (Z3) translateMakeMap(v *gossa.MakeMap, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeMap is not supported", v)
}

func (Z3) translateMakeSlice(v *gossa.MakeSlice, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeSlice is not supported", v)
}

func (Z3) translateSlice(v *gossa.Slice, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Slice is not supported", v.Pos())
}

func (Z3) translateSliceToArrayPointer(v *gossa.SliceToArrayPointer, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", v.Pos())
}

func (Z3) translateGlobal(v *gossa.Global, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Global %s is not supported", v, v.Name())
}
