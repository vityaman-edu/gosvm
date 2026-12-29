package expr

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

type Z3 struct {
	*types.Z3
}

//nolint:cyclop,gocyclo,funlen // Each SSA value type dispatches to its own handler.
func (z Z3) TranslateValue(value gossa.Value, symbols Symbols) (z3.Value, error) {
	switch value := value.(type) {
	case *gossa.Alloc:
		return z.translateAlloc(value, symbols)
	case *gossa.BinOp:
		return z.translateBinOp(value, symbols)
	case *gossa.Builtin:
		return z.translateBuiltin(value, symbols)
	case *gossa.Call:
		return z.translateCall(value, symbols)
	case *gossa.ChangeInterface:
		return z.translateChangeInterface(value, symbols)
	case *gossa.ChangeType:
		return z.translateChangeType(value, symbols)
	case *gossa.Const:
		return z.translateConst(value, symbols)
	case *gossa.Convert:
		return z.translateConvert(value, symbols)
	case *gossa.Extract:
		return z.translateExtract(value, symbols)
	case *gossa.Field:
		return z.translateField(value, symbols)
	case *gossa.FieldAddr:
		return z.translateFieldAddr(value, symbols)
	case *gossa.FreeVar:
		return z.translateFreeVar(value, symbols)
	case *gossa.Function:
		return z.translateFunction(value, symbols)
	case *gossa.Global:
		return z.translateGlobal(value, symbols)
	case *gossa.Index:
		return z.translateIndex(value, symbols)
	case *gossa.IndexAddr:
		return z.translateIndexAddr(value, symbols)
	case *gossa.Lookup:
		return z.translateLookup(value, symbols)
	case *gossa.MakeChan:
		return z.translateMakeChan(value, symbols)
	case *gossa.MakeClosure:
		return z.translateMakeClosure(value, symbols)
	case *gossa.MakeInterface:
		return z.translateMakeInterface(value, symbols)
	case *gossa.MakeMap:
		return z.translateMakeMap(value, symbols)
	case *gossa.MakeSlice:
		return z.translateMakeSlice(value, symbols)
	case *gossa.MultiConvert:
		return z.translateMultiConvert(value, symbols)
	case *gossa.Next:
		return z.translateNext(value, symbols)
	case *gossa.Parameter:
		return z.translateParameter(value, symbols)
	case *gossa.Phi:
		return z.translatePhi(value, symbols)
	case *gossa.Range:
		return z.translateRange(value, symbols)
	case *gossa.Select:
		return z.translateSelect(value, symbols)
	case *gossa.Slice:
		return z.translateSlice(value, symbols)
	case *gossa.SliceToArrayPointer:
		return z.translateSliceToArrayPointer(value, symbols)
	case *gossa.TypeAssert:
		return z.translateTypeAssert(value, symbols)
	case *gossa.UnOp:
		return z.translateUnOp(value, symbols)
	default:
		return nil, ssa.ErrorVf("unsupported SSA value type %T", value)
	}
}

func (Z3) translateResolved(v gossa.Value, symbols Symbols) (z3.Value, error) {
	if resolved, ok := symbols.Get(v); ok {
		return resolved, nil
	}

	return nil, ssa.Errorf("Value is unresolved", v.Pos())
}
