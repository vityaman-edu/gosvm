package gosmt

import (
	"github.com/ebukreev/go-z3/z3"
	gossa "golang.org/x/tools/go/ssa"
)

type Symbols interface {
	Set(k gossa.Value, v z3.Value)
	Get(k gossa.Value) (z3.Value, bool)
}
