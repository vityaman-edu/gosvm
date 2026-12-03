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

func (pc *ProgramCounter) GoTo(this *ssa.BasicBlock) {
	pc.Block = BlockEntry{Pred: pc.Block.This, This: this}
	pc.InstrIndex = 0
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
		ctx.PC.InstrIndex++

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
			err := ctx.interpretBody(instr)
			if err != nil {
				return nil, err
			}
		}
	}

	return ctx.interpretTerminator(terminator)
}

func (ctx *ExecutionContext) interpretPhi(instruction *ssa.Phi, edgeIndex int) error {
	target := instruction
	source := instruction.Edges[edgeIndex]

	value, err := ctx.Z3.TranslateValue(source, ctx.Locals)
	if err != nil {
		return fmt.Errorf("translate phi operand: %w", err)
	}

	ctx.store(target, value)

	return nil
}

//nolint:cyclop,gocyclo,funlen // Each SSA instruction type dispatches to its own handler.
func (ctx *ExecutionContext) interpretBody(instruction ssa.Instruction) error {
	switch instruction := instruction.(type) {
	case *ssa.Alloc:
		return ctx.interpretAlloc(instruction)
	case *ssa.BinOp:
		return ctx.interpretBinOp(instruction)
	case *ssa.Call:
		return ctx.interpretCall(instruction)
	case *ssa.ChangeInterface:
		return ctx.interpretChangeInterface(instruction)
	case *ssa.ChangeType:
		return ctx.interpretChangeType(instruction)
	case *ssa.Convert:
		return ctx.interpretConvert(instruction)
	case *ssa.DebugRef:
		return ctx.interpretDebugRef(instruction)
	case *ssa.Defer:
		return ctx.interpretDefer(instruction)
	case *ssa.Extract:
		return ctx.interpretExtract(instruction)
	case *ssa.Field:
		return ctx.interpretField(instruction)
	case *ssa.FieldAddr:
		return ctx.interpretFieldAddr(instruction)
	case *ssa.Go:
		return ctx.interpretGo(instruction)
	case *ssa.Index:
		return ctx.interpretIndex(instruction)
	case *ssa.IndexAddr:
		return ctx.interpretIndexAddr(instruction)
	case *ssa.Lookup:
		return ctx.interpretLookup(instruction)
	case *ssa.MakeChan:
		return ctx.interpretMakeChan(instruction)
	case *ssa.MakeClosure:
		return ctx.interpretMakeClosure(instruction)
	case *ssa.MakeInterface:
		return ctx.interpretMakeInterface(instruction)
	case *ssa.MakeMap:
		return ctx.interpretMakeMap(instruction)
	case *ssa.MakeSlice:
		return ctx.interpretMakeSlice(instruction)
	case *ssa.MapUpdate:
		return ctx.interpretMapUpdate(instruction)
	case *ssa.MultiConvert:
		return ctx.interpretMultiConvert(instruction)
	case *ssa.Next:
		return ctx.interpretNext(instruction)
	case *ssa.Range:
		return ctx.interpretRange(instruction)
	case *ssa.RunDefers:
		return ctx.interpretRunDefers(instruction)
	case *ssa.Select:
		return ctx.interpretSelect(instruction)
	case *ssa.Send:
		return ctx.interpretSend(instruction)
	case *ssa.Slice:
		return ctx.interpretSlice(instruction)
	case *ssa.SliceToArrayPointer:
		return ctx.interpretSliceToArrayPointer(instruction)
	case *ssa.Store:
		return ctx.interpretStore(instruction)
	case *ssa.TypeAssert:
		return ctx.interpretTypeAssert(instruction)
	case *ssa.UnOp:
		return ctx.interpretUnOp(instruction)
	default:
		return gossa.Errorf("unsupported SSA instruction type %T", instruction.Pos(), instruction)
	}
}

func (ctx *ExecutionContext) interpretTerminator(instruction ssa.Instruction) ([]ExecutionContext, error) {
	ctx.logf("SSA: %s", instruction.String())

	switch instruction := instruction.(type) {
	case *ssa.If:
		return ctx.interpretIf(instruction)
	case *ssa.Jump:
		return ctx.interpretJump(instruction)
	case *ssa.Panic:
		return ctx.interpretPanic(instruction)
	case *ssa.Return:
		return ctx.interpretReturn(instruction)
	default:
		return nil, gossa.Errorf("unsupported SSA terminator type %T", instruction.Pos(), instruction)
	}
}

func (ctx *ExecutionContext) interpretAlloc(instruction *ssa.Alloc) error {
	return gossa.Errorf("Alloc is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretBinOp(instruction *ssa.BinOp) error {
	return ctx.interpretValue(instruction)
}

func (ctx *ExecutionContext) interpretCall(instruction *ssa.Call) error {
	return gossa.Errorf("Call is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretChangeInterface(instruction *ssa.ChangeInterface) error {
	return gossa.Errorf("ChangeInterface is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretChangeType(instruction *ssa.ChangeType) error {
	return gossa.Errorf("ChangeType is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretConvert(instruction *ssa.Convert) error {
	return gossa.Errorf("Convert is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretDebugRef(instruction *ssa.DebugRef) error {
	return gossa.Errorf("DebugRef is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretDefer(instruction *ssa.Defer) error {
	return gossa.Errorf("Defer is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretExtract(instruction *ssa.Extract) error {
	return gossa.Errorf("Extract is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretField(instruction *ssa.Field) error {
	return gossa.Errorf("Field is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretFieldAddr(instruction *ssa.FieldAddr) error {
	return gossa.Errorf("FieldAddr is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretGo(instruction *ssa.Go) error {
	return gossa.Errorf("Go is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretIndex(instruction *ssa.Index) error {
	return gossa.Errorf("Index is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretIndexAddr(instruction *ssa.IndexAddr) error {
	return gossa.Errorf("IndexAddr is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretLookup(instruction *ssa.Lookup) error {
	return gossa.Errorf("Lookup is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMakeChan(instruction *ssa.MakeChan) error {
	return gossa.Errorf("MakeChan is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMakeClosure(instruction *ssa.MakeClosure) error {
	return gossa.Errorf("MakeClosure is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMakeInterface(instruction *ssa.MakeInterface) error {
	return gossa.Errorf("MakeInterface is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMakeMap(instruction *ssa.MakeMap) error {
	return gossa.Errorf("MakeMap is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMakeSlice(instruction *ssa.MakeSlice) error {
	return gossa.Errorf("MakeSlice is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMapUpdate(instruction *ssa.MapUpdate) error {
	return gossa.Errorf("MapUpdate is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretMultiConvert(instruction *ssa.MultiConvert) error {
	return gossa.Errorf("MultiConvert is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretNext(instruction *ssa.Next) error {
	return gossa.Errorf("Next is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretRange(instruction *ssa.Range) error {
	return gossa.Errorf("Range is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretRunDefers(instruction *ssa.RunDefers) error {
	return gossa.Errorf("RunDefers is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretSelect(instruction *ssa.Select) error {
	return gossa.Errorf("Select is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretSend(instruction *ssa.Send) error {
	return gossa.Errorf("Send is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretSlice(instruction *ssa.Slice) error {
	return gossa.Errorf("Slice is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretSliceToArrayPointer(instruction *ssa.SliceToArrayPointer) error {
	return gossa.Errorf("SliceToArrayPointer is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretStore(instruction *ssa.Store) error {
	return gossa.Errorf("Store is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretTypeAssert(instruction *ssa.TypeAssert) error {
	return gossa.Errorf("TypeAssert is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretUnOp(instruction *ssa.UnOp) error {
	return ctx.interpretValue(instruction)
}

func (ctx *ExecutionContext) interpretValue(instruction ssa.Value) error {
	value, err := ctx.translateValue(instruction)
	if err != nil {
		return err
	}

	ctx.store(instruction, value)

	return nil
}

func (ctx *ExecutionContext) translateValue(instruction ssa.Value) (z3.Value, error) {
	locals := ctx.Locals

	value, err := ctx.Z3.TranslateValue(instruction, locals)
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

func (ctx *ExecutionContext) interpretIf(instruction *ssa.If) ([]ExecutionContext, error) {
	condV, err := ctx.translateValue(instruction.Cond)
	if err != nil {
		return nil, err
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return nil, gossa.Errorf("expected Bool If condition, got %s", instruction.Pos(), cond.Sort())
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

func (ctx *ExecutionContext) interpretPanic(instruction *ssa.Panic) ([]ExecutionContext, error) {
	return nil, gossa.Errorf("Panic is not supported", instruction.Pos())
}

func (ctx *ExecutionContext) interpretReturn(_ *ssa.Return) ([]ExecutionContext, error) {
	return []ExecutionContext{}, nil
}

func (ctx *ExecutionContext) logf(format string, a ...any) {
	if !ctx.PrintSMT {
		return
	}

	gossa.Logf(ctx.PC.Block.This.String()+": "+format, a...)
}
