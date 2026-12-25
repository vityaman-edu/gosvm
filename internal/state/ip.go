package state

import "golang.org/x/tools/go/ssa"

type Block struct {
	Pred *ssa.BasicBlock
	This *ssa.BasicBlock
}

type IP struct {
	Block      Block
	InstrIndex int
}

func (pc *IP) GoTo(this *ssa.BasicBlock) {
	pc.Block = Block{Pred: pc.Block.This, This: this}
	pc.InstrIndex = 0
}

//nolint:ireturn // no other way
func (pc *IP) Instr() ssa.Instruction {
	return pc.Block.This.Instrs[pc.InstrIndex]
}
