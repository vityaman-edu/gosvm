package svm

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

func Entrypoint(args InterpreterArgs) ExecutionContext {
	return ExecutionContext{
		Caller: nil,
		PC: ProgramCounter{
			Block:      Block{Pred: nil, This: args.Entry},
			InstrIndex: 0,
		},
		Locals:        make(map[gossa.Value]z3.Value),
		PathCondition: args.Z3.Bool(true),
		Z3:            args.Z3,
		PrintSMT:      args.PrintSMT,
	}
}

func (ctx *ExecutionContext) Interpret() ([]ExecutionContext, error) {
	block := ctx.PC.Block.This
	edgeIndex := slices.Index(block.Preds, ctx.PC.Block.Pred)

	first := ctx.PC.InstrIndex
	last := len(block.Instrs) - 1

	body := block.Instrs[first:last]
	terminator := block.Instrs[last]

	ctx.LogEf(SsaEntryLogEntry{Block: block, PathCondition: ctx.PathCondition})

	for _, instr := range body {
		ctx.LogEf(SsaInstrLogEntry{Block: block, Instr: instr})

		switch instr := instr.(type) {
		case *gossa.Phi:
			err := ctx.interpretPhi(instr, edgeIndex)
			if err != nil {
				return nil, err
			}

		default:
			nxt, err := ctx.interpretInstr(instr)
			if err != nil {
				return nil, err
			}

			if len(nxt) != 0 {
				return nxt, nil
			}
		}

		ctx.PC.InstrIndex++
	}

	ctx.LogEf(SsaInstrLogEntry{Block: block, Instr: terminator})

	return ctx.interpretInstr(terminator)
}

func (ctx *ExecutionContext) interpretPhi(instr *gossa.Phi, edgeIndex int) error {
	if edgeIndex == -1 {
		return ssa.Errorf("expected edgeIndex for Phi, got none", instr.Pos())
	}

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
func (ctx *ExecutionContext) interpretInstr(instr gossa.Instruction) ([]ExecutionContext, error) {
	switch instr := instr.(type) {
	case *gossa.Alloc:
		return ctx.interpretAlloc(instr)
	case *gossa.BinOp:
		return ctx.interpretBinOp(instr)
	case *gossa.Call:
		return ctx.interpretCall(instr)
	case *gossa.ChangeInterface:
		return ctx.interpretChangeInterface(instr)
	case *gossa.ChangeType:
		return ctx.interpretChangeType(instr)
	case *gossa.Convert:
		return ctx.interpretConvert(instr)
	case *gossa.DebugRef:
		return ctx.interpretDebugRef(instr)
	case *gossa.Defer:
		return ctx.interpretDefer(instr)
	case *gossa.Extract:
		return ctx.interpretExtract(instr)
	case *gossa.Field:
		return ctx.interpretField(instr)
	case *gossa.FieldAddr:
		return ctx.interpretFieldAddr(instr)
	case *gossa.Go:
		return ctx.interpretGo(instr)
	case *gossa.Index:
		return ctx.interpretIndex(instr)
	case *gossa.IndexAddr:
		return ctx.interpretIndexAddr(instr)
	case *gossa.Lookup:
		return ctx.interpretLookup(instr)
	case *gossa.MakeChan:
		return ctx.interpretMakeChan(instr)
	case *gossa.MakeClosure:
		return ctx.interpretMakeClosure(instr)
	case *gossa.MakeInterface:
		return ctx.interpretMakeInterface(instr)
	case *gossa.MakeMap:
		return ctx.interpretMakeMap(instr)
	case *gossa.MakeSlice:
		return ctx.interpretMakeSlice(instr)
	case *gossa.MapUpdate:
		return ctx.interpretMapUpdate(instr)
	case *gossa.MultiConvert:
		return ctx.interpretMultiConvert(instr)
	case *gossa.Next:
		return ctx.interpretNext(instr)
	case *gossa.Range:
		return ctx.interpretRange(instr)
	case *gossa.RunDefers:
		return ctx.interpretRunDefers(instr)
	case *gossa.Select:
		return ctx.interpretSelect(instr)
	case *gossa.Send:
		return ctx.interpretSend(instr)
	case *gossa.Slice:
		return ctx.interpretSlice(instr)
	case *gossa.SliceToArrayPointer:
		return ctx.interpretSliceToArrayPointer(instr)
	case *gossa.Store:
		return ctx.interpretStore(instr)
	case *gossa.TypeAssert:
		return ctx.interpretTypeAssert(instr)
	case *gossa.UnOp:
		return ctx.interpretUnOp(instr)
	case *gossa.If:
		return ctx.interpretIf(instr)
	case *gossa.Jump:
		return ctx.interpretJump(instr)
	case *gossa.Panic:
		return ctx.interpretPanic(instr)
	case *gossa.Return:
		return ctx.interpretReturn(instr)
	default:
		return nil, ssa.Errorf("unsupported SSA instruction type %T", instr.Pos(), instr)
	}
}

func (ctx *ExecutionContext) interpretAlloc(instr *gossa.Alloc) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Alloc is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretBinOp(instr *gossa.BinOp) ([]ExecutionContext, error) {
	return nil, ctx.interpretValue(instr)
}

func (ctx *ExecutionContext) interpretCall(instr *gossa.Call) ([]ExecutionContext, error) {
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

		argV, err := ctx.translateValue(arg)
		if err != nil {
			return nil, err
		}

		frame.store(param, argV)
	}

	return []ExecutionContext{frame}, nil
}

func (ctx *ExecutionContext) interpretChangeInterface(instr *gossa.ChangeInterface) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("ChangeInterface is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretChangeType(instr *gossa.ChangeType) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("ChangeType is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretConvert(instr *gossa.Convert) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Convert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretDebugRef(instr *gossa.DebugRef) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("DebugRef is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretDefer(instr *gossa.Defer) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Defer is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretExtract(instr *gossa.Extract) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Extract is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretField(instr *gossa.Field) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Field is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretFieldAddr(instr *gossa.FieldAddr) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("FieldAddr is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretGo(instr *gossa.Go) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Go is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretIndex(instr *gossa.Index) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Index is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretIndexAddr(instr *gossa.IndexAddr) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("IndexAddr is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretLookup(instr *gossa.Lookup) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Lookup is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeChan(instr *gossa.MakeChan) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MakeChan is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeClosure(instr *gossa.MakeClosure) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MakeClosure is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeInterface(instr *gossa.MakeInterface) ([]ExecutionContext, error) {
	return nil, ctx.interpretValue(instr)
}

func (ctx *ExecutionContext) interpretMakeMap(instr *gossa.MakeMap) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MakeMap is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMakeSlice(instr *gossa.MakeSlice) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MakeSlice is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMapUpdate(instr *gossa.MapUpdate) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MapUpdate is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretMultiConvert(instr *gossa.MultiConvert) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("MultiConvert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretNext(instr *gossa.Next) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Next is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretRange(instr *gossa.Range) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Range is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretRunDefers(instr *gossa.RunDefers) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("RunDefers is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSelect(instr *gossa.Select) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Select is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSend(instr *gossa.Send) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Send is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSlice(instr *gossa.Slice) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Slice is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretSliceToArrayPointer(
	instr *gossa.SliceToArrayPointer,
) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretStore(instr *gossa.Store) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("Store is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretTypeAssert(instr *gossa.TypeAssert) ([]ExecutionContext, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", instr.Pos())
}

func (ctx *ExecutionContext) interpretUnOp(instr *gossa.UnOp) ([]ExecutionContext, error) {
	return nil, ctx.interpretValue(instr)
}

func (ctx *ExecutionContext) interpretValue(instr gossa.Value) error {
	value, err := ctx.translateValue(instr)
	if err != nil {
		return err
	}

	ctx.store(instr, value)

	return nil
}

func (ctx *ExecutionContext) translateValue(instr gossa.Value) (z3.Value, error) {
	locals := ctx.Locals

	value, err := ctx.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}

func (ctx *ExecutionContext) store(ssaV gossa.Value, z3V z3.Value) {
	locals := ctx.Locals
	z3V = ctx.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	ctx.LogEf(SmtLocalStoreLogEntry{Block: ctx.PC.Block.This, SsaValue: ssaV, SmtValue: z3V})
}

func (ctx *ExecutionContext) interpretIf(instr *gossa.If) ([]ExecutionContext, error) {
	condV, err := ctx.translateValue(instr.Cond)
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

	return []ExecutionContext{brThen, brElse}, nil
}

func (ctx *ExecutionContext) interpretJump(_ *gossa.Jump) ([]ExecutionContext, error) {
	succs := ctx.PC.Block.This.Succs

	then := ctx.Clone()
	then.PC.GoTo(succs[0])

	return []ExecutionContext{then}, nil
}

func (ctx *ExecutionContext) interpretPanic(_ *gossa.Panic) ([]ExecutionContext, error) {
	return []ExecutionContext{}, nil
}

func (ctx *ExecutionContext) interpretReturn(instr *gossa.Return) ([]ExecutionContext, error) {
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

		smtV, err := ctx.translateValue(ssaV)
		if err != nil {
			return nil, err
		}

		resume.store(callee, smtV)
	}

	resume.PC.InstrIndex++
	resume.PathCondition = ctx.PathCondition

	return []ExecutionContext{resume}, nil
}
