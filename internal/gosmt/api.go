package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

//nolint:cyclop,gocyclo,funlen // Each SSA value type dispatches to its own handler.
func TranslateValue(solver *smt.Z3, value gossa.Value, symbols Symbols) (z3.Value, error) {
	switch value := value.(type) {
	case *gossa.Alloc:
		return translateAlloc(solver, value, symbols)
	case *gossa.BinOp:
		return translateBinOp(solver, value, symbols)
	case *gossa.Builtin:
		return translateBuiltin(solver, value, symbols)
	case *gossa.Call:
		return translateCall(solver, value, symbols)
	case *gossa.ChangeInterface:
		return translateChangeInterface(solver, value, symbols)
	case *gossa.ChangeType:
		return translateChangeType(solver, value, symbols)
	case *gossa.Const:
		return translateConst(solver, value, symbols)
	case *gossa.Convert:
		return translateConvert(solver, value, symbols)
	case *gossa.Extract:
		return translateExtract(solver, value, symbols)
	case *gossa.Field:
		return translateField(solver, value, symbols)
	case *gossa.FieldAddr:
		return translateFieldAddr(solver, value, symbols)
	case *gossa.FreeVar:
		return translateFreeVar(solver, value, symbols)
	case *gossa.Function:
		return translateFunction(solver, value, symbols)
	case *gossa.Global:
		return translateGlobal(solver, value, symbols)
	case *gossa.Index:
		return translateIndex(solver, value, symbols)
	case *gossa.IndexAddr:
		return translateIndexAddr(solver, value, symbols)
	case *gossa.Lookup:
		return translateLookup(solver, value, symbols)
	case *gossa.MakeChan:
		return translateMakeChan(solver, value, symbols)
	case *gossa.MakeClosure:
		return translateMakeClosure(solver, value, symbols)
	case *gossa.MakeInterface:
		return translateMakeInterface(solver, value, symbols)
	case *gossa.MakeMap:
		return translateMakeMap(solver, value, symbols)
	case *gossa.MakeSlice:
		return translateMakeSlice(solver, value, symbols)
	case *gossa.MultiConvert:
		return translateMultiConvert(solver, value, symbols)
	case *gossa.Next:
		return translateNext(solver, value, symbols)
	case *gossa.Parameter:
		return translateParameter(solver, value, symbols)
	case *gossa.Phi:
		return translatePhi(solver, value, symbols)
	case *gossa.Range:
		return translateRange(solver, value, symbols)
	case *gossa.Select:
		return translateSelect(solver, value, symbols)
	case *gossa.Slice:
		return translateSlice(solver, value, symbols)
	case *gossa.SliceToArrayPointer:
		return translateSliceToArrayPointer(solver, value, symbols)
	case *gossa.TypeAssert:
		return translateTypeAssert(solver, value, symbols)
	case *gossa.UnOp:
		return translateUnOp(solver, value, symbols)
	default:
		return nil, ssa.ErrorVf("unsupported SSA value type %T", value)
	}
}
