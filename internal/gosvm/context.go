package gosvm

import (
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/gosmt"
	"github.com/vityaman-edu/gosvm/internal/gossa"
	"golang.org/x/tools/go/ssa"
)

type Block struct {
	Pred *ssa.BasicBlock
	This *ssa.BasicBlock
}

type ProgramCounter struct {
	Block      Block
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

func (pc *ProgramCounter) GoTo(this *ssa.BasicBlock) {
	pc.Block = Block{Pred: pc.Block.This, This: this}
	pc.InstrIndex = 0
}

//nolint:ireturn // no other way
func (pc *ProgramCounter) Instr() ssa.Instruction {
	return pc.Block.This.Instrs[pc.InstrIndex]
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

func (ctx *ExecutionContext) Logf(format string, args ...any) {
	if !ctx.PrintSMT {
		return
	}

	block := ctx.PC.Block.This
	gossa.Logf(block.Parent().Name()+":"+block.String()+": "+format, args...)
}
