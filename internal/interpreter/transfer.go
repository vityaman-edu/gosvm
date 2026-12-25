package interpreter

import (
	"fmt"
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

type InterpreterArgs struct {
	Entry    *gossa.BasicBlock
	Z3       *smt.Z3
	PrintSMT bool
}

func Entrypoint(args InterpreterArgs) State {
	return State{
		Caller: nil,
		IP: IP{
			Block:      Block{Pred: nil, This: args.Entry},
			InstrIndex: 0,
		},
		Locals:   make(map[gossa.Value]z3.Value),
		PC:       args.Z3.Bool(true),
		Z3:       args.Z3,
		PrintSMT: args.PrintSMT,
	}
}

func Interpret(state *State) ([]State, error) {
	block := state.IP.Block.This
	edgeIndex := slices.Index(block.Preds, state.IP.Block.Pred)

	first := state.IP.InstrIndex
	last := len(block.Instrs) - 1

	body := block.Instrs[first:last]
	terminator := block.Instrs[last]

	state.LogEf(SsaEntryLogEntry{Block: block, PathCondition: state.PC})

	for _, instr := range body {
		state.LogEf(SsaInstrLogEntry{Block: block, Instr: instr})

		switch instr := instr.(type) {
		case *gossa.Phi:
			err := interpretPhi(state, instr, edgeIndex)
			if err != nil {
				return nil, err
			}

		default:
			nxt, err := interpretInstr(state, instr)
			if err != nil {
				return nil, err
			}

			if len(nxt) != 0 {
				return nxt, nil
			}
		}

		state.IP.InstrIndex++
	}

	state.LogEf(SsaInstrLogEntry{Block: block, Instr: terminator})

	return interpretInstr(state, terminator)
}

func interpretPhi(state *State, instr *gossa.Phi, edgeIndex int) error {
	if edgeIndex == -1 {
		return ssa.Errorf("expected edgeIndex for Phi, got none", instr.Pos())
	}

	target := instr
	source := instr.Edges[edgeIndex]

	value, err := translateValue(state, source)
	if err != nil {
		return fmt.Errorf("translate phi operand: %w", err)
	}

	state.Store(target, value)

	return nil
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func interpretInstr(state *State, instr gossa.Instruction) ([]State, error) {
	switch instr := instr.(type) {
	case *gossa.Alloc:
		return interpretAlloc(state, instr)
	case *gossa.BinOp:
		return interpretBinOp(state, instr)
	case *gossa.Call:
		return interpretCall(state, instr)
	case *gossa.ChangeInterface:
		return interpretChangeInterface(state, instr)
	case *gossa.ChangeType:
		return interpretChangeType(state, instr)
	case *gossa.Convert:
		return interpretConvert(state, instr)
	case *gossa.DebugRef:
		return interpretDebugRef(state, instr)
	case *gossa.Defer:
		return interpretDefer(state, instr)
	case *gossa.Extract:
		return interpretExtract(state, instr)
	case *gossa.Field:
		return interpretField(state, instr)
	case *gossa.FieldAddr:
		return interpretFieldAddr(state, instr)
	case *gossa.Go:
		return interpretGo(state, instr)
	case *gossa.Index:
		return interpretIndex(state, instr)
	case *gossa.IndexAddr:
		return interpretIndexAddr(state, instr)
	case *gossa.Lookup:
		return interpretLookup(state, instr)
	case *gossa.MakeChan:
		return interpretMakeChan(state, instr)
	case *gossa.MakeClosure:
		return interpretMakeClosure(state, instr)
	case *gossa.MakeInterface:
		return interpretMakeInterface(state, instr)
	case *gossa.MakeMap:
		return interpretMakeMap(state, instr)
	case *gossa.MakeSlice:
		return interpretMakeSlice(state, instr)
	case *gossa.MapUpdate:
		return interpretMapUpdate(state, instr)
	case *gossa.MultiConvert:
		return interpretMultiConvert(state, instr)
	case *gossa.Next:
		return interpretNext(state, instr)
	case *gossa.Range:
		return interpretRange(state, instr)
	case *gossa.RunDefers:
		return interpretRunDefers(state, instr)
	case *gossa.Select:
		return interpretSelect(state, instr)
	case *gossa.Send:
		return interpretSend(state, instr)
	case *gossa.Slice:
		return interpretSlice(state, instr)
	case *gossa.SliceToArrayPointer:
		return interpretSliceToArrayPointer(state, instr)
	case *gossa.Store:
		return interpretStore(state, instr)
	case *gossa.TypeAssert:
		return interpretTypeAssert(state, instr)
	case *gossa.UnOp:
		return interpretUnOp(state, instr)
	case *gossa.If:
		return interpretIf(state, instr)
	case *gossa.Jump:
		return interpretJump(state, instr)
	case *gossa.Panic:
		return interpretPanic(state, instr)
	case *gossa.Return:
		return interpretReturn(state, instr)
	default:
		return nil, ssa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}

func interpretAlloc(_ *State, instr *gossa.Alloc) ([]State, error) {
	return nil, ssa.Errorf("Alloc is not supported", instr.Pos())
}

func interpretBinOp(state *State, instr *gossa.BinOp) ([]State, error) {
	return nil, interpretValue(state, instr)
}

func interpretCall(state *State, instr *gossa.Call) ([]State, error) {
	callee := instr.Call.StaticCallee()
	if callee == nil {
		return nil, ssa.Errorf("Call to statically unknown calee is not supported", instr.Pos())
	}

	frame := state.ShallowClone()
	frame.Caller = state
	frame.Locals = make(map[gossa.Value]z3.Value)
	frame.IP.GoTo(ssa.Function{Go: callee}.Entry())

	params := callee.Params
	args := instr.Call.Args

	if len(params) != len(args) {
		return nil, ssa.Errorf("Call arguments count mismatch, expected %s, got %s", instr.Pos(), len(params), len(args))
	}

	for index := range args {
		param, arg := params[index], args[index]

		argV, err := translateValue(state, arg)
		if err != nil {
			return nil, err
		}

		frame.Store(param, argV)
	}

	return []State{frame}, nil
}

func interpretChangeInterface(
	_ *State,
	instr *gossa.ChangeInterface,
) ([]State, error) {
	return nil, ssa.Errorf("ChangeInterface is not supported", instr.Pos())
}

func interpretChangeType(_ *State, instr *gossa.ChangeType) ([]State, error) {
	return nil, ssa.Errorf("ChangeType is not supported", instr.Pos())
}

func interpretConvert(_ *State, instr *gossa.Convert) ([]State, error) {
	return nil, ssa.Errorf("Convert is not supported", instr.Pos())
}

func interpretDebugRef(_ *State, instr *gossa.DebugRef) ([]State, error) {
	return nil, ssa.Errorf("DebugRef is not supported", instr.Pos())
}

func interpretDefer(_ *State, instr *gossa.Defer) ([]State, error) {
	return nil, ssa.Errorf("Defer is not supported", instr.Pos())
}

func interpretExtract(_ *State, instr *gossa.Extract) ([]State, error) {
	return nil, ssa.Errorf("Extract is not supported", instr.Pos())
}

func interpretField(_ *State, instr *gossa.Field) ([]State, error) {
	return nil, ssa.Errorf("Field is not supported", instr.Pos())
}

func interpretFieldAddr(_ *State, instr *gossa.FieldAddr) ([]State, error) {
	return nil, ssa.Errorf("FieldAddr is not supported", instr.Pos())
}

func interpretGo(_ *State, instr *gossa.Go) ([]State, error) {
	return nil, ssa.Errorf("Go is not supported", instr.Pos())
}

func interpretIndex(_ *State, instr *gossa.Index) ([]State, error) {
	return nil, ssa.Errorf("Index is not supported", instr.Pos())
}

func interpretIndexAddr(_ *State, instr *gossa.IndexAddr) ([]State, error) {
	return nil, ssa.Errorf("IndexAddr is not supported", instr.Pos())
}

func interpretLookup(_ *State, instr *gossa.Lookup) ([]State, error) {
	return nil, ssa.Errorf("Lookup is not supported", instr.Pos())
}

func interpretMakeChan(_ *State, instr *gossa.MakeChan) ([]State, error) {
	return nil, ssa.Errorf("MakeChan is not supported", instr.Pos())
}

func interpretMakeClosure(_ *State, instr *gossa.MakeClosure) ([]State, error) {
	return nil, ssa.Errorf("MakeClosure is not supported", instr.Pos())
}

func interpretMakeInterface(state *State, instr *gossa.MakeInterface) ([]State, error) {
	return nil, interpretValue(state, instr)
}

func interpretMakeMap(_ *State, instr *gossa.MakeMap) ([]State, error) {
	return nil, ssa.Errorf("MakeMap is not supported", instr.Pos())
}

func interpretMakeSlice(_ *State, instr *gossa.MakeSlice) ([]State, error) {
	return nil, ssa.Errorf("MakeSlice is not supported", instr.Pos())
}

func interpretMapUpdate(_ *State, instr *gossa.MapUpdate) ([]State, error) {
	return nil, ssa.Errorf("MapUpdate is not supported", instr.Pos())
}

func interpretMultiConvert(_ *State, instr *gossa.MultiConvert) ([]State, error) {
	return nil, ssa.Errorf("MultiConvert is not supported", instr.Pos())
}

func interpretNext(_ *State, instr *gossa.Next) ([]State, error) {
	return nil, ssa.Errorf("Next is not supported", instr.Pos())
}

func interpretRange(_ *State, instr *gossa.Range) ([]State, error) {
	return nil, ssa.Errorf("Range is not supported", instr.Pos())
}

func interpretRunDefers(_ *State, instr *gossa.RunDefers) ([]State, error) {
	return nil, ssa.Errorf("RunDefers is not supported", instr.Pos())
}

func interpretSelect(_ *State, instr *gossa.Select) ([]State, error) {
	return nil, ssa.Errorf("Select is not supported", instr.Pos())
}

func interpretSend(_ *State, instr *gossa.Send) ([]State, error) {
	return nil, ssa.Errorf("Send is not supported", instr.Pos())
}

func interpretSlice(_ *State, instr *gossa.Slice) ([]State, error) {
	return nil, ssa.Errorf("Slice is not supported", instr.Pos())
}

func interpretSliceToArrayPointer(
	_ *State,
	instr *gossa.SliceToArrayPointer,
) ([]State, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", instr.Pos())
}

func interpretStore(_ *State, instr *gossa.Store) ([]State, error) {
	return nil, ssa.Errorf("Store is not supported", instr.Pos())
}

func interpretTypeAssert(_ *State, instr *gossa.TypeAssert) ([]State, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", instr.Pos())
}

func interpretUnOp(state *State, instr *gossa.UnOp) ([]State, error) {
	return nil, interpretValue(state, instr)
}

func interpretValue(state *State, instr gossa.Value) error {
	value, err := translateValue(state, instr)
	if err != nil {
		return err
	}

	state.Store(instr, value)

	return nil
}

func translateValue(state *State, instr gossa.Value) (z3.Value, error) {
	locals := state.Locals

	value, err := state.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}

func interpretIf(state *State, instr *gossa.If) ([]State, error) {
	condV, err := translateValue(state, instr.Cond)
	if err != nil {
		return nil, err
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return nil, ssa.Errorf("expected Bool If condition, got %s", instr.Pos(), cond.Sort())
	}

	succs := state.IP.Block.This.Succs

	brThen := state.Clone()
	brThen.PC = state.Z3.Simplify(brThen.PC.And(cond))
	brThen.IP.GoTo(succs[0])

	brElse := state.Clone()
	brElse.PC = state.Z3.Simplify(brElse.PC.And(cond.Not()))
	brElse.IP.GoTo(succs[1])

	return []State{brThen, brElse}, nil
}

func interpretJump(state *State, _ *gossa.Jump) ([]State, error) {
	succs := state.IP.Block.This.Succs

	then := state.Clone()
	then.IP.GoTo(succs[0])

	return []State{then}, nil
}

func interpretPanic(_ *State, _ *gossa.Panic) ([]State, error) {
	return []State{}, nil
}

func interpretReturn(state *State, instr *gossa.Return) ([]State, error) {
	caller := state.Caller

	if caller == nil {
		return nil, nil
	}

	callee, ok := caller.IP.Instr().(*gossa.Call)
	if !ok {
		return nil, ssa.Errorf("Return not to callee: wtf?!", instr.Pos())
	}

	if 1 < len(instr.Results) {
		return nil, ssa.Errorf("Multiple return values are not supported", instr.Pos())
	}

	resume := caller.Clone()

	if len(instr.Results) == 1 {
		ssaV := instr.Results[0]

		smtV, err := translateValue(state, ssaV)
		if err != nil {
			return nil, err
		}

		resume.Store(callee, smtV)
	}

	resume.IP.InstrIndex++
	resume.PC = state.PC

	return []State{resume}, nil
}
