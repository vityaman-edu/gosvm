package state

import "golang.org/x/tools/go/ssa"

type IP struct {
	pred       *ssa.BasicBlock
	this       *ssa.BasicBlock
	instrIndex int
}

func (pc *IP) GoTo(this *ssa.BasicBlock) {
	pc.pred = pc.this
	pc.this = this
	pc.instrIndex = 0
}

//nolint:ireturn // no other way
func (pc *IP) Instr() ssa.Instruction {
	return pc.this.Instrs[pc.instrIndex]
}

func (pc *IP) Inc() {
	pc.instrIndex++
}
