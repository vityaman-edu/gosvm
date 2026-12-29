package interpreter

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	gosmt "github.com/vityaman-edu/gosvm/internal/expr" // TODO replace `gosmt.` with `expr.` usages
	gossa "golang.org/x/tools/go/ssa"
)

type Interpreter struct {
	observer Observer
	z3       gosmt.Z3
}

func New(solver gosmt.Z3, observer Observer) *Interpreter {
	return &Interpreter{
		observer: observer,
		z3:       solver,
	}
}

func (interp *Interpreter) Interpret(state *State) []*State {
	for {
		var nxt []*State

		for _, f := range []func(*State) []*State{
			interp.interpretPhi,
			interp.interpretBody,
		} {
			nxt = f(state)
			if len(nxt) != 1 {
				return nxt
			}

			state = nxt[0]
		}
	}
}

func (interp *Interpreter) interpretPhi(state *State) []*State {
	block := state.Block()

	var lhs []*gossa.Phi

	var rhs []z3.Value

	for {
		instr, ok := state.IP.Instr().(*gossa.Phi)
		if !ok {
			break
		}

		edgeIndex := state.IP.EdgeIndex()
		if edgeIndex == -1 {
			return interp.unsupported(state)
		}

		interp.observer.OnSsaInstr(event.SsaInstrEvent{Block: block, Instr: instr})

		target := instr
		source := instr.Edges[edgeIndex]

		value, err := interp.translateValue(state, source)
		if err != nil {
			return interp.unsupported(state)
		}

		lhs = append(lhs, target)
		rhs = append(rhs, value)

		state.IP.Inc()
	}

	for i, lhs := range lhs {
		rhs := rhs[i]
		interp.store(state, lhs, rhs)
	}

	return []*State{state}
}

func (interp *Interpreter) interpretBody(state *State) []*State {
	block := state.Block()
	interp.observer.OnSsaBlock(event.SsaBlockEvent{Block: block, PathCondition: state.PC})

	for {
		if entered := state.Block(); entered != block {
			return []*State{state}
		}

		instr := state.IP.Instr()

		interp.observer.OnSsaInstr(event.SsaInstrEvent{Block: block, Instr: instr})

		nxt := interp.interpretInstr(state, instr)
		if len(nxt) != 1 {
			return nxt
		}

		state = nxt[0]
	}
}

func (interp *Interpreter) terminate(state *State, kind event.TerminationKind) []*State {
	interp.observer.OnTermination(event.TerminationEvent{State: state, Kind: kind})

	return nil
}

func (interp *Interpreter) unsupported(state *State) []*State {
	return interp.terminate(state, event.TerminationUnsupported)
}

func (interp *Interpreter) next(state *State) []*State {
	state.IP.Inc()

	return []*State{state}
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func (interp *Interpreter) interpretInstr(state *State, instr gossa.Instruction) []*State {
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
		panic("unexpected phi in basic block body")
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
		return interp.unsupported(state)
	}
}

func (interp *Interpreter) store(state *State, ssaV gossa.Value, z3V z3.Value) {
	smtV := interp.z3.Simplify(z3V)
	state.Locals.Set(ssaV, smtV)
	interp.observer.OnLocalStore(event.LocalStoreEvent{
		Block:    state.Block(),
		SsaValue: ssaV,
		SmtValue: smtV,
	})
}
