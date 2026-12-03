package gosvm

import (
	"fmt"
	"maps"
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/gosmt"
	"github.com/vityaman-edu/gosvm/internal/gossa"
	"golang.org/x/tools/go/ssa"
)

type ProgramCounter struct {
	Block      BlockEntry
	InstrIndex int
}

//nolint:govet // do not really care
type ExecutionContext struct {
	Caller        *ExecutionContext
	PC            ProgramCounter
	Locals        map[ssa.Value]z3.Value
	PathCondition z3.Bool
	Z3            *gosmt.Z3
	PrintSMT      bool
}

type InterpreterArgs struct {
	Entry    *ssa.BasicBlock
	Z3       *gosmt.Z3
	PrintSMT bool
}

type BlockEntry struct {
	Pred *ssa.BasicBlock
	This *ssa.BasicBlock
}

func NewExecutionContext(args InterpreterArgs) ExecutionContext {
	return ExecutionContext{
		Caller: nil,
		PC: ProgramCounter{
			Block:      BlockEntry{Pred: nil, This: args.Entry},
			InstrIndex: 0,
		},
		Locals:        make(map[ssa.Value]z3.Value),
		PathCondition: args.Z3.Bool(true),
		Z3:            args.Z3,
		PrintSMT:      args.PrintSMT,
	}
}

func (ctx *ExecutionContext) Clone() ExecutionContext {
	return ExecutionContext{
		Caller:        ctx.Caller,
		PC:            ctx.PC,
		Locals:        maps.Clone(ctx.Locals),
		PathCondition: ctx.PathCondition,
		Z3:            ctx.Z3,
		PrintSMT:      ctx.PrintSMT,
	}
}

func (ctx *ExecutionContext) ShallowClone() ExecutionContext {
	return *ctx
}

func (pc *ProgramCounter) GoTo(this *ssa.BasicBlock) {
	pc.Block = BlockEntry{Pred: pc.Block.This, This: this}
	pc.InstrIndex = 0
}

//nolint:ireturn // no other way
func (pc *ProgramCounter) Instr() ssa.Instruction {
	return pc.Block.This.Instrs[pc.InstrIndex]
}

func (ctx *ExecutionContext) Interpret() ([]ExecutionContext, error) {
	block := ctx.PC.Block.This
	edgeIndex := slices.Index(block.Preds, ctx.PC.Block.Pred)

	first := ctx.PC.InstrIndex
	last := len(block.Instrs) - 1

	body := block.Instrs[first:last]
	terminator := block.Instrs[last]

	ctx.logf("SSA: enter %s with path %s", block.String(), ctx.PathCondition.String())

	for _, instr := range body {
		if value, ok := instr.(ssa.Value); ok {
			ctx.logf("SSA: %s = %s", value.Name(), instr.String())
		} else {
			ctx.logf("SSA: %s", instr.String())
		}

		switch instr := instr.(type) {
		case *ssa.Phi:
			if edgeIndex == -1 {
				return nil, gossa.Errorf("expected edgeIndex for Phi, got none", instr.Pos())
			}

			err := ctx.interpretPhi(instr, edgeIndex)
			if err != nil {
				return nil, err
			}

		default:
			nxt, err := ctx.interpretBody(instr)
			if err != nil {
				return nil, err
			}

			if len(nxt) != 0 {
				return nxt, nil
			}
		}

		ctx.PC.InstrIndex++
	}

	return ctx.interpretTerminator(terminator)
}

func (ctx *ExecutionContext) interpretPhi(instr *ssa.Phi, edgeIndex int) error {
	target := instr
	source := instr.Edges[edgeIndex]

	value, err := ctx.Z3.TranslateValue(source, ctx.Locals)
	if err != nil {
		return fmt.Errorf("translate phi operand: %w", err)
	}

	ctx.store(target, value)

	return nil
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func (ctx *ExecutionContext) interpretBody(instr ssa.Instruction) ([]ExecutionContext, error) {
	switch instr := instr.(type) {
	case *ssa.Alloc:
		return ctx.interpretAlloc(instr)
	case *ssa.BinOp:
		return ctx.interpretBinOp(instr)
	case *ssa.Call:
		return ctx.interpretCall(instr)
	case *ssa.ChangeInterface:
		return ctx.interpretChangeInterface(instr)
	case *ssa.ChangeType:
		return ctx.interpretChangeType(instr)
	case *ssa.Convert:
		return ctx.interpretConvert(instr)
	case *ssa.DebugRef:
		return ctx.interpretDebugRef(instr)
	case *ssa.Defer:
		return ctx.interpretDefer(instr)
	case *ssa.Extract:
		return ctx.interpretExtract(instr)
	case *ssa.Field:
		return ctx.interpretField(instr)
	case *ssa.FieldAddr:
		return ctx.interpretFieldAddr(instr)
	case *ssa.Go:
		return ctx.interpretGo(instr)
	case *ssa.Index:
		return ctx.interpretIndex(instr)
	case *ssa.IndexAddr:
		return ctx.interpretIndexAddr(instr)
	case *ssa.Lookup:
		return ctx.interpretLookup(instr)
	case *ssa.MakeChan:
		return ctx.interpretMakeChan(instr)
	case *ssa.MakeClosure:
		return ctx.interpretMakeClosure(instr)
	case *ssa.MakeInterface:
		return ctx.interpretMakeInterface(instr)
	case *ssa.MakeMap:
		return ctx.interpretMakeMap(instr)
	case *ssa.MakeSlice:
		return ctx.interpretMakeSlice(instr)
	case *ssa.MapUpdate:
		return ctx.interpretMapUpdate(instr)
	case *ssa.MultiConvert:
		return ctx.interpretMultiConvert(instr)
	case *ssa.Next:
		return ctx.interpretNext(instr)
	case *ssa.Range:
		return ctx.interpretRange(instr)
	case *ssa.RunDefers:
		return ctx.interpretRunDefers(instr)
	case *ssa.Select:
		return ctx.interpretSelect(instr)
	case *ssa.Send:
		return ctx.interpretSend(instr)
	case *ssa.Slice:
		return ctx.interpretSlice(instr)
	case *ssa.SliceToArrayPointer:
		return ctx.interpretSliceToArrayPointer(instr)
	case *ssa.Store:
		return ctx.interpretStore(instr)
	case *ssa.TypeAssert:
		return ctx.interpretTypeAssert(instr)
	case *ssa.UnOp:
		return ctx.interpretUnOp(instr)
	default:
		return nil, gossa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}

func (ctx *ExecutionContext) interpretTerminator(instr ssa.Instruction) ([]ExecutionContext, error) {
	ctx.logf("SSA: %s", instr.String())

	switch instr := instr.(type) {
	case *ssa.If:
		return ctx.interpretIf(instr)
	case *ssa.Jump:
		return ctx.interpretJump(instr)
	case *ssa.Panic:
		return ctx.interpretPanic(instr)
	case *ssa.Return:
		return ctx.interpretReturn(instr)
	default:
		return nil, gossa.Errorf("unsupported SSA terminator type %T", instr.Pos(), instr)
	}
}

func (ctx *ExecutionContext) interpretAlloc(instr *ssa.Alloc) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Alloc is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretBinOp(instr *ssa.BinOp) ([]ExecutionContext, error) {
	return nil, ctx.interpretValue(instr)
}

func (ctx *ExecutionContext) interpretCall(instr *ssa.Call) ([]ExecutionContext, error) {
	callee := instr.Call.StaticCallee()
	if callee == nil {
		return nil, gossa.Errorf("Call to statically unknown calee is not supported", instr.Pos())
	}

	frame := ctx.ShallowClone()
	frame.Caller = ctx
	frame.Locals = make(map[ssa.Value]z3.Value)
	frame.PC.GoTo(gossa.Function{Go: callee}.Entry())

	params := callee.Params
	args := instr.Call.Args

	if len(params) != len(args) {
		return nil, gossa.Errorf("Call arguments count mismatch, expected %s, got %s", instr.Pos(), len(params), len(args))
	}

	ctx.logf("Calling %s", callee.Name())

	for index := range args {
		param, arg := params[index], args[index]

		argV, err := ctx.translateValue(arg)
		if err != nil {
			return nil, err
		}

		frame.Locals[param] = argV
		ctx.logf("Calling arg %s (%d): (%p) <- %s", param.Name(), index, param, arg)
	}

	return []ExecutionContext{frame}, nil
}

func (ctx *ExecutionContext) interpretChangeInterface(instr *ssa.ChangeInterface) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("ChangeInterface is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretChangeType(instr *ssa.ChangeType) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("ChangeType is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretConvert(instr *ssa.Convert) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Convert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretDebugRef(instr *ssa.DebugRef) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("DebugRef is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretDefer(instr *ssa.Defer) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Defer is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretExtract(instr *ssa.Extract) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Extract is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretField(instr *ssa.Field) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Field is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretFieldAddr(instr *ssa.FieldAddr) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("FieldAddr is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretGo(instr *ssa.Go) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Go is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretIndex(instr *ssa.Index) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Index is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretIndexAddr(instr *ssa.IndexAddr) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("IndexAddr is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretLookup(instr *ssa.Lookup) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Lookup is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeChan(instr *ssa.MakeChan) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MakeChan is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeClosure(instr *ssa.MakeClosure) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MakeClosure is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeInterface(instr *ssa.MakeInterface) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MakeInterface is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeMap(instr *ssa.MakeMap) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MakeMap is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeSlice(instr *ssa.MakeSlice) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MakeSlice is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMapUpdate(instr *ssa.MapUpdate) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MapUpdate is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMultiConvert(instr *ssa.MultiConvert) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("MultiConvert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretNext(instr *ssa.Next) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Next is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretRange(instr *ssa.Range) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Range is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretRunDefers(instr *ssa.RunDefers) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("RunDefers is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSelect(instr *ssa.Select) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Select is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSend(instr *ssa.Send) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Send is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSlice(instr *ssa.Slice) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Slice is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSliceToArrayPointer(instr *ssa.SliceToArrayPointer) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("SliceToArrayPointer is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretStore(instr *ssa.Store) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Store is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretTypeAssert(instr *ssa.TypeAssert) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("TypeAssert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretUnOp(instr *ssa.UnOp) ([]ExecutionContext, error) {
	return nil, ctx.interpretValue(instr)
}

func (ctx *ExecutionContext) interpretValue(instr ssa.Value) error {
	value, err := ctx.translateValue(instr)
	if err != nil {
		return err
	}

	ctx.store(instr, value)

	return nil
}

func (ctx *ExecutionContext) translateValue(instr ssa.Value) (z3.Value, error) {
	locals := ctx.Locals

	value, err := ctx.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // gosmt already provides a source-aware diagnostic.
	}

	return value, nil
}

func (ctx *ExecutionContext) store(ssaV ssa.Value, z3V z3.Value) {
	locals := ctx.Locals
	z3V = ctx.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	ctx.logf("SMT: %s <- %s", ssaV.Name(), z3V.String())
}

func (ctx *ExecutionContext) interpretIf(instr *ssa.If) ([]ExecutionContext, error) {
	condV, err := ctx.translateValue(instr.Cond)
	if err != nil {
		return nil, err
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return nil, gossa.Errorf("expected Bool If condition, got %s", instr.Pos(), cond.Sort())
	}

	succs := ctx.PC.Block.This.Succs

	brThen := ctx.Clone()
	brThen.PathCondition = ctx.Z3.Simplify(brThen.PathCondition.And(cond))
	brThen.PC.GoTo(succs[0])

	brElse := ctx.Clone()
	brElse.PathCondition = ctx.Z3.Simplify(brElse.PathCondition.And(cond.Not()))
	brElse.PC.GoTo(succs[1])

	return []ExecutionContext{brThen, brElse}, nil
}

func (ctx *ExecutionContext) interpretJump(_ *ssa.Jump) ([]ExecutionContext, error) {
	succs := ctx.PC.Block.This.Succs

	then := ctx.Clone()
	then.PC.GoTo(succs[0])

	return []ExecutionContext{then}, nil
}

func (ctx *ExecutionContext) interpretPanic(instr *ssa.Panic) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Panic is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretReturn(instr *ssa.Return) ([]ExecutionContext, error) {
	caller := ctx.Caller

	if caller == nil {
		return nil, nil
	}

	callee, ok := caller.PC.Instr().(*ssa.Call)
	if !ok {
		return nil, gossa.Errorf("Return not to callee: wtf?!", instr.Pos())
	}

	if 1 < len(instr.Results) {
		return nil, gossa.Errorf("Multiple return values are not supported", instr.Pos())
	}

	if len(instr.Results) == 1 {
		ssaV := instr.Results[0]

		smtV, err := ctx.translateValue(ssaV)
		if err != nil {
			return nil, err
		}

		ctx.logf("Return: (%p) <- %s", callee, smtV.String())
		caller.Locals[callee] = smtV
	}

	caller.PC.InstrIndex++

	return []ExecutionContext{*caller}, nil
}

func (ctx *ExecutionContext) logf(format string, args ...any) {
	if !ctx.PrintSMT {
		return
	}

	block := ctx.PC.Block.This
	gossa.Logf(block.Parent().Name()+":"+block.String()+": "+format, args...)
}
