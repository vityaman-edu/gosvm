package state

import (
	"slices"

	"golang.org/x/tools/go/ssa"
)

type IP struct {
	pred       *ssa.BasicBlock
	this       *ssa.BasicBlock
	instrIndex int
}

//nolint:ireturn // no other way
func (ip *IP) Instr() ssa.Instruction {
	return ip.this.Instrs[ip.instrIndex]
}

func (ip *IP) Inc() {
	ip.instrIndex++
}

func (ip *IP) EdgeIndex() int {
	return slices.Index(ip.this.Preds, ip.pred)
}

func (ip *IP) goTo(this *ssa.BasicBlock) {
	ip.pred = ip.this
	ip.this = this
	ip.instrIndex = 0
}
