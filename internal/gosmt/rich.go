package gosmt

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
)

func (z *Z3) Bool(b bool) z3.Bool {
	return z.ctx.FromBool(b)
}

//nolint:ireturn // preserve concrete type
func (z *Z3) Simplify[T z3.Value](x T) T {
	y, ok := z.ctx.Simplify(x, z.config).(T)
	if !ok {
		panic(fmt.Sprintf("simplification changed a type %s", x.Sort()))
	}

	return y
}
