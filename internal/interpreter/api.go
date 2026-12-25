package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func Interpret(state *State) ([]State, error) {
	block := state.Block()

	state.LogEf(SsaEntryLogEntry{Block: block, PathCondition: state.PC})

	for {
		instr := state.IP.Instr()

		state.LogEf(SsaInstrLogEntry{Block: block, Instr: instr})

		nxt, err := interpretInstr(state, instr)
		if err != nil {
			return nil, err
		}

		if len(nxt) != 0 {
			return nxt, nil
		}

		state.IP.Inc()
	}
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func interpretInstr(state *State, instr gossa.Instruction) ([]State, error) {
	switch instr := instr.(type) {
	case *gossa.Jump:
		return interpretJump(state, instr)
	case *gossa.If:
		return interpretIf(state, instr)
	case *gossa.Call:
		return interpretCall(state, instr)
	case *gossa.Return:
		return interpretReturn(state, instr)
	case *gossa.Panic:
		return interpretPanic(state, instr)

	case *gossa.Phi:
		return interpretPhi(state, instr)
	case *gossa.DebugRef:
		return interpretDebugRef(state, instr)
	case *gossa.BinOp:
		return interpretBinOp(state, instr)
	case *gossa.UnOp:
		return interpretUnOp(state, instr)

	case *gossa.MakeClosure:
		return interpretMakeClosure(state, instr)
	case *gossa.Defer:
		return interpretDefer(state, instr)
	case *gossa.RunDefers:
		return interpretRunDefers(state, instr)

	case *gossa.Alloc:
		return interpretAlloc(state, instr)
	case *gossa.Extract:
		return interpretExtract(state, instr)
	case *gossa.Field:
		return interpretField(state, instr)
	case *gossa.FieldAddr:
		return interpretFieldAddr(state, instr)
	case *gossa.Index:
		return interpretIndex(state, instr)
	case *gossa.IndexAddr:
		return interpretIndexAddr(state, instr)
	case *gossa.Lookup:
		return interpretLookup(state, instr)
	case *gossa.MakeInterface:
		return interpretMakeInterface(state, instr)
	case *gossa.MakeMap:
		return interpretMakeMap(state, instr)
	case *gossa.MakeSlice:
		return interpretMakeSlice(state, instr)
	case *gossa.MapUpdate:
		return interpretMapUpdate(state, instr)
	case *gossa.Slice:
		return interpretSlice(state, instr)
	case *gossa.SliceToArrayPointer:
		return interpretSliceToArrayPointer(state, instr)
	case *gossa.Store:
		return interpretStore(state, instr)

	case *gossa.ChangeInterface:
		return interpretChangeInterface(state, instr)
	case *gossa.ChangeType:
		return interpretChangeType(state, instr)
	case *gossa.Convert:
		return interpretConvert(state, instr)
	case *gossa.MultiConvert:
		return interpretMultiConvert(state, instr)
	case *gossa.TypeAssert:
		return interpretTypeAssert(state, instr)

	case *gossa.Next:
		return interpretNext(state, instr)
	case *gossa.Range:
		return interpretRange(state, instr)

	case *gossa.Go:
		return interpretGo(state, instr)
	case *gossa.MakeChan:
		return interpretMakeChan(state, instr)
	case *gossa.Select:
		return interpretSelect(state, instr)
	case *gossa.Send:
		return interpretSend(state, instr)

	default:
		return nil, ssa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}
