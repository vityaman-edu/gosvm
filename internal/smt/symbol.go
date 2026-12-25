package smt

import (
	"github.com/ebukreev/go-z3/z3"
	"golang.org/x/tools/go/ssa"
)

type Symbols interface {
	Set(k ssa.Value, v z3.Value)
	Get(k ssa.Value) (z3.Value, bool)
}
