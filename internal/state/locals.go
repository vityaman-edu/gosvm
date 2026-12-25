package state

import (
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"golang.org/x/tools/go/ssa"
)

type Locals map[ssa.Value]z3.Value

func NewLocals() Locals {
	return make(map[ssa.Value]z3.Value)
}

func (l Locals) Set(k ssa.Value, v z3.Value) {
	l[k] = v
}

func (l Locals) Get(k ssa.Value) (z3.Value, bool) {
	v, ok := l[k]

	return v, ok
}

func (l Locals) Clone() Locals {
	return maps.Clone(l)
}
