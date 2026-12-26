package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

type Interpreter struct {
	Observer Observer
}

func New(observer Observer) *Interpreter {
	return &Interpreter{
		Observer: observer,
	}
}

func (interp *Interpreter) Interpret(state *State) ([]*State, error) {
	block := state.Block()

	interp.Observer.OnSsaBlock(event.SsaBlockEvent{Block: block, PathCondition: state.PC})

	for {
		instr := state.IP.Instr()

		interp.Observer.OnSsaInstr(event.SsaInstrEvent{Block: block, Instr: instr})

		nxt, err := interp.interpretInstr(state, instr)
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
func (interp *Interpreter) interpretInstr(state *State, instr gossa.Instruction) ([]*State, error) {
	switch instr := instr.(type) {
	case *gossa.Jump:
		return interp.interpretJump(state, instr)
	case *gossa.If:
		return interp.interpretIf(state, instr)
	case *gossa.Call:
		return interp.interpretCall(state, instr)
	case *gossa.Return:
		return interp.interpretReturn(state, instr)
	case *gossa.Panic:
		return interp.interpretPanic(state, instr)

	case *gossa.Phi:
		return interp.interpretPhi(state, instr)
	case *gossa.DebugRef:
		return interp.interpretDebugRef(state, instr)
	case *gossa.BinOp:
		return interp.interpretBinOp(state, instr)
	case *gossa.UnOp:
		return interp.interpretUnOp(state, instr)

	case *gossa.MakeClosure:
		return interp.interpretMakeClosure(state, instr)
	case *gossa.Defer:
		return interp.interpretDefer(state, instr)
	case *gossa.RunDefers:
		return interp.interpretRunDefers(state, instr)

	case *gossa.Alloc:
		return interp.interpretAlloc(state, instr)
	case *gossa.Extract:
		return interp.interpretExtract(state, instr)
	case *gossa.Field:
		return interp.interpretField(state, instr)
	case *gossa.FieldAddr:
		return interp.interpretFieldAddr(state, instr)
	case *gossa.Index:
		return interp.interpretIndex(state, instr)
	case *gossa.IndexAddr:
		return interp.interpretIndexAddr(state, instr)
	case *gossa.Lookup:
		return interp.interpretLookup(state, instr)
	case *gossa.MakeInterface:
		return interp.interpretMakeInterface(state, instr)
	case *gossa.MakeMap:
		return interp.interpretMakeMap(state, instr)
	case *gossa.MakeSlice:
		return interp.interpretMakeSlice(state, instr)
	case *gossa.MapUpdate:
		return interp.interpretMapUpdate(state, instr)
	case *gossa.Slice:
		return interp.interpretSlice(state, instr)
	case *gossa.SliceToArrayPointer:
		return interp.interpretSliceToArrayPointer(state, instr)
	case *gossa.Store:
		return interp.interpretStore(state, instr)

	case *gossa.ChangeInterface:
		return interp.interpretChangeInterface(state, instr)
	case *gossa.ChangeType:
		return interp.interpretChangeType(state, instr)
	case *gossa.Convert:
		return interp.interpretConvert(state, instr)
	case *gossa.MultiConvert:
		return interp.interpretMultiConvert(state, instr)
	case *gossa.TypeAssert:
		return interp.interpretTypeAssert(state, instr)

	case *gossa.Next:
		return interp.interpretNext(state, instr)
	case *gossa.Range:
		return interp.interpretRange(state, instr)

	case *gossa.Go:
		return interp.interpretGo(state, instr)
	case *gossa.MakeChan:
		return interp.interpretMakeChan(state, instr)
	case *gossa.Select:
		return interp.interpretSelect(state, instr)
	case *gossa.Send:
		return interp.interpretSend(state, instr)

	default:
		return nil, ssa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}

// IsExit reports whether next is a termination marker: a single nil state.
func IsExit(next []*State) bool {
	return len(next) == 1 && next[0] == nil
}
