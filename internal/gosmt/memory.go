package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translateAlloc(_ *smt.Z3, v *gossa.Alloc, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Alloc is not supported", v)
}

func translateExtract(_ *smt.Z3, v *gossa.Extract, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Extract is not supported", v)
}

func translateField(_ *smt.Z3, v *gossa.Field, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Field is not supported", v)
}

func translateFieldAddr(_ *smt.Z3, v *gossa.FieldAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FieldAddr is not supported", v)
}

func translateIndex(_ *smt.Z3, v *gossa.Index, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Index is not supported", v)
}

func translateIndexAddr(_ *smt.Z3, v *gossa.IndexAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("IndexAddr is not supported", v)
}

func translateLookup(_ *smt.Z3, v *gossa.Lookup, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Lookup is not supported", v)
}

func translateMakeInterface(solver *smt.Z3, v *gossa.MakeInterface, symbols Symbols) (z3.Value, error) {
	return TranslateValue(solver, v.X, symbols)
}

func translateMakeMap(_ *smt.Z3, v *gossa.MakeMap, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeMap is not supported", v)
}

func translateMakeSlice(_ *smt.Z3, v *gossa.MakeSlice, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeSlice is not supported", v)
}

func translateSlice(_ *smt.Z3, v *gossa.Slice, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Slice is not supported", v.Pos())
}

func translateSliceToArrayPointer(_ *smt.Z3, v *gossa.SliceToArrayPointer, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", v.Pos())
}

func translateGlobal(_ *smt.Z3, v *gossa.Global, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Global %s is not supported", v, v.Name())
}
