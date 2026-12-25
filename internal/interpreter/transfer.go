package interpreter

import (
	"fmt"
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
	gossa "golang.org/x/tools/go/ssa"
)

type InterpreterArgs struct {
	Entry    *gossa.BasicBlock
	Z3       *smt.Z3
	PrintSMT bool
}

func Entrypoint(args InterpreterArgs) state.ExecutionContext {
	return state.ExecutionContext{
		Caller: nil,
		PC: state.ProgramCounter{
			Block:      state.Block{Pred: nil, This: args.Entry},
			InstrIndex: 0,
		},
		Locals:        make(map[gossa.Value]z3.Value),
		PathCondition: args.Z3.Bool(true),
		Z3:            args.Z3,
		PrintSMT:      args.PrintSMT,
	}
}

func Interpret(ctx *state.ExecutionContext) ([]state.ExecutionContext, error) {
	block := ctx.PC.Block.This
	edgeIndex := slices.Index(block.Preds, ctx.PC.Block.Pred)

	first := ctx.PC.InstrIndex
	last := len(block.Instrs) - 1

	body := block.Instrs[first:last]
	terminator := block.Instrs[last]

	ctx.LogEf(state.SsaEntryLogEntry{Block: block, PathCondition: ctx.PathCondition})

	for _, instr := range body {
		ctx.LogEf(state.SsaInstrLogEntry{Block: block, Instr: instr})

		switch instr := instr.(type) {
		case *gossa.Phi:
			err := interpretPhi(ctx, instr, edgeIndex)
			if err != nil {
				return nil, err
			}

		default:
			nxt, err := interpretInstr(ctx, instr)
			if err != nil {
				return nil, err
			}

			if len(nxt) != 0 {
				return nxt, nil
			}
		}

		ctx.PC.InstrIndex++
	}

	ctx.LogEf(state.SsaInstrLogEntry{Block: block, Instr: terminator})

	return interpretInstr(ctx, terminator)
}

func interpretPhi(ctx *state.ExecutionContext, instr *gossa.Phi, edgeIndex int) error {
	if edgeIndex == -1 {
		return ssa.Errorf("expected edgeIndex for Phi, got none", instr.Pos())
	}

	target := instr
	source := instr.Edges[edgeIndex]

	value, err := translateValue(ctx, source)
	if err != nil {
		return fmt.Errorf("translate phi operand: %w", err)
	}

	ctx.Store(target, value)

	return nil
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func interpretInstr(ctx *state.ExecutionContext, instr gossa.Instruction) ([]state.ExecutionContext, error) {
	switch instr := instr.(type) {
	case *gossa.Alloc:
		return interpretAlloc(ctx, instr)
	case *gossa.BinOp:
		return interpretBinOp(ctx, instr)
	case *gossa.Call:
		return interpretCall(ctx, instr)
	case *gossa.ChangeInterface:
		return interpretChangeInterface(ctx, instr)
	case *gossa.ChangeType:
		return interpretChangeType(ctx, instr)
	case *gossa.Convert:
		return interpretConvert(ctx, instr)
	case *gossa.DebugRef:
		return interpretDebugRef(ctx, instr)
	case *gossa.Defer:
		return interpretDefer(ctx, instr)
	case *gossa.Extract:
		return interpretExtract(ctx, instr)
	case *gossa.Field:
		return interpretField(ctx, instr)
	case *gossa.FieldAddr:
		return interpretFieldAddr(ctx, instr)
	case *gossa.Go:
		return interpretGo(ctx, instr)
	case *gossa.Index:
		return interpretIndex(ctx, instr)
	case *gossa.IndexAddr:
		return interpretIndexAddr(ctx, instr)
	case *gossa.Lookup:
		return interpretLookup(ctx, instr)
	case *gossa.MakeChan:
		return interpretMakeChan(ctx, instr)
	case *gossa.MakeClosure:
		return interpretMakeClosure(ctx, instr)
	case *gossa.MakeInterface:
		return interpretMakeInterface(ctx, instr)
	case *gossa.MakeMap:
		return interpretMakeMap(ctx, instr)
	case *gossa.MakeSlice:
		return interpretMakeSlice(ctx, instr)
	case *gossa.MapUpdate:
		return interpretMapUpdate(ctx, instr)
	case *gossa.MultiConvert:
		return interpretMultiConvert(ctx, instr)
	case *gossa.Next:
		return interpretNext(ctx, instr)
	case *gossa.Range:
		return interpretRange(ctx, instr)
	case *gossa.RunDefers:
		return interpretRunDefers(ctx, instr)
	case *gossa.Select:
		return interpretSelect(ctx, instr)
	case *gossa.Send:
		return interpretSend(ctx, instr)
	case *gossa.Slice:
		return interpretSlice(ctx, instr)
	case *gossa.SliceToArrayPointer:
		return interpretSliceToArrayPointer(ctx, instr)
	case *gossa.Store:
		return interpretStore(ctx, instr)
	case *gossa.TypeAssert:
		return interpretTypeAssert(ctx, instr)
	case *gossa.UnOp:
		return interpretUnOp(ctx, instr)
	case *gossa.If:
		return interpretIf(ctx, instr)
	case *gossa.Jump:
		return interpretJump(ctx, instr)
	case *gossa.Panic:
		return interpretPanic(ctx, instr)
	case *gossa.Return:
		return interpretReturn(ctx, instr)
	default:
		return nil, ssa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}

func interpretAlloc(_ *state.ExecutionContext, instr *gossa.Alloc) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Alloc is not supported", instr.Pos())
}

func interpretBinOp(ctx *state.ExecutionContext, instr *gossa.BinOp) ([]state.ExecutionContext, error) {
	return nil, interpretValue(ctx, instr)
}

func interpretCall(ctx *state.ExecutionContext, instr *gossa.Call) ([]state.ExecutionContext, error) {
	callee := instr.Call.StaticCallee()
	if callee == nil {
		return nil, ssa.Errorf("Call to statically unknown calee is not supported", instr.Pos())
	}

	frame := ctx.ShallowClone()
	frame.Caller = ctx
	frame.Locals = make(map[gossa.Value]z3.Value)
	frame.PC.GoTo(ssa.Function{Go: callee}.Entry())

	params := callee.Params
	args := instr.Call.Args

	if len(params) != len(args) {
		return nil, ssa.Errorf("Call arguments count mismatch, expected %s, got %s", instr.Pos(), len(params), len(args))
	}

	for index := range args {
		param, arg := params[index], args[index]

		argV, err := translateValue(ctx, arg)
		if err != nil {
			return nil, err
		}

		frame.Store(param, argV)
	}

	return []state.ExecutionContext{frame}, nil
}

func interpretChangeInterface(
	_ *state.ExecutionContext,
	instr *gossa.ChangeInterface,
) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("ChangeInterface is not supported", instr.Pos())
}

func interpretChangeType(_ *state.ExecutionContext, instr *gossa.ChangeType) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("ChangeType is not supported", instr.Pos())
}

func interpretConvert(_ *state.ExecutionContext, instr *gossa.Convert) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Convert is not supported", instr.Pos())
}

func interpretDebugRef(_ *state.ExecutionContext, instr *gossa.DebugRef) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("DebugRef is not supported", instr.Pos())
}

func interpretDefer(_ *state.ExecutionContext, instr *gossa.Defer) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Defer is not supported", instr.Pos())
}

func interpretExtract(_ *state.ExecutionContext, instr *gossa.Extract) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Extract is not supported", instr.Pos())
}

func interpretField(_ *state.ExecutionContext, instr *gossa.Field) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Field is not supported", instr.Pos())
}

func interpretFieldAddr(_ *state.ExecutionContext, instr *gossa.FieldAddr) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("FieldAddr is not supported", instr.Pos())
}

func interpretGo(_ *state.ExecutionContext, instr *gossa.Go) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Go is not supported", instr.Pos())
}

func interpretIndex(_ *state.ExecutionContext, instr *gossa.Index) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Index is not supported", instr.Pos())
}

func interpretIndexAddr(_ *state.ExecutionContext, instr *gossa.IndexAddr) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("IndexAddr is not supported", instr.Pos())
}

func interpretLookup(_ *state.ExecutionContext, instr *gossa.Lookup) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Lookup is not supported", instr.Pos())
}

func interpretMakeChan(_ *state.ExecutionContext, instr *gossa.MakeChan) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MakeChan is not supported", instr.Pos())
}

func interpretMakeClosure(_ *state.ExecutionContext, instr *gossa.MakeClosure) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MakeClosure is not supported", instr.Pos())
}

func interpretMakeInterface(ctx *state.ExecutionContext, instr *gossa.MakeInterface) ([]state.ExecutionContext, error) {
	return nil, interpretValue(ctx, instr)
}

func interpretMakeMap(_ *state.ExecutionContext, instr *gossa.MakeMap) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MakeMap is not supported", instr.Pos())
}

func interpretMakeSlice(_ *state.ExecutionContext, instr *gossa.MakeSlice) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MakeSlice is not supported", instr.Pos())
}

func interpretMapUpdate(_ *state.ExecutionContext, instr *gossa.MapUpdate) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MapUpdate is not supported", instr.Pos())
}

func interpretMultiConvert(_ *state.ExecutionContext, instr *gossa.MultiConvert) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("MultiConvert is not supported", instr.Pos())
}

func interpretNext(_ *state.ExecutionContext, instr *gossa.Next) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Next is not supported", instr.Pos())
}

func interpretRange(_ *state.ExecutionContext, instr *gossa.Range) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Range is not supported", instr.Pos())
}

func interpretRunDefers(_ *state.ExecutionContext, instr *gossa.RunDefers) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("RunDefers is not supported", instr.Pos())
}

func interpretSelect(_ *state.ExecutionContext, instr *gossa.Select) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Select is not supported", instr.Pos())
}

func interpretSend(_ *state.ExecutionContext, instr *gossa.Send) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Send is not supported", instr.Pos())
}

func interpretSlice(_ *state.ExecutionContext, instr *gossa.Slice) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Slice is not supported", instr.Pos())
}

func interpretSliceToArrayPointer(
	_ *state.ExecutionContext,
	instr *gossa.SliceToArrayPointer,
) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", instr.Pos())
}

func interpretStore(_ *state.ExecutionContext, instr *gossa.Store) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("Store is not supported", instr.Pos())
}

func interpretTypeAssert(_ *state.ExecutionContext, instr *gossa.TypeAssert) ([]state.ExecutionContext, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", instr.Pos())
}

func interpretUnOp(ctx *state.ExecutionContext, instr *gossa.UnOp) ([]state.ExecutionContext, error) {
	return nil, interpretValue(ctx, instr)
}

func interpretValue(ctx *state.ExecutionContext, instr gossa.Value) error {
	value, err := translateValue(ctx, instr)
	if err != nil {
		return err
	}

	ctx.Store(instr, value)

	return nil
}

func translateValue(ctx *state.ExecutionContext, instr gossa.Value) (z3.Value, error) {
	locals := ctx.Locals

	value, err := ctx.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}

func interpretIf(ctx *state.ExecutionContext, instr *gossa.If) ([]state.ExecutionContext, error) {
	condV, err := translateValue(ctx, instr.Cond)
	if err != nil {
		return nil, err
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return nil, ssa.Errorf("expected Bool If condition, got %s", instr.Pos(), cond.Sort())
	}

	succs := ctx.PC.Block.This.Succs

	brThen := ctx.Clone()
	brThen.PathCondition = ctx.Z3.Simplify(brThen.PathCondition.And(cond))
	brThen.PC.GoTo(succs[0])

	brElse := ctx.Clone()
	brElse.PathCondition = ctx.Z3.Simplify(brElse.PathCondition.And(cond.Not()))
	brElse.PC.GoTo(succs[1])

	return []state.ExecutionContext{brThen, brElse}, nil
}

func interpretJump(ctx *state.ExecutionContext, _ *gossa.Jump) ([]state.ExecutionContext, error) {
	succs := ctx.PC.Block.This.Succs

	then := ctx.Clone()
	then.PC.GoTo(succs[0])

	return []state.ExecutionContext{then}, nil
}

func interpretPanic(_ *state.ExecutionContext, _ *gossa.Panic) ([]state.ExecutionContext, error) {
	return []state.ExecutionContext{}, nil
}

func interpretReturn(ctx *state.ExecutionContext, instr *gossa.Return) ([]state.ExecutionContext, error) {
	caller := ctx.Caller

	if caller == nil {
		return nil, nil
	}

	callee, ok := caller.PC.Instr().(*gossa.Call)
	if !ok {
		return nil, ssa.Errorf("Return not to callee: wtf?!", instr.Pos())
	}

	if 1 < len(instr.Results) {
		return nil, ssa.Errorf("Multiple return values are not supported", instr.Pos())
	}

	resume := caller.Clone()

	if len(instr.Results) == 1 {
		ssaV := instr.Results[0]

		smtV, err := translateValue(ctx, ssaV)
		if err != nil {
			return nil, err
		}

		resume.Store(callee, smtV)
	}

	resume.PC.InstrIndex++
	resume.PathCondition = ctx.PathCondition

	return []state.ExecutionContext{resume}, nil
}
