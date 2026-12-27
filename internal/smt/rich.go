package smt

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
)

func (z *Z3) Bool(b bool) z3.Bool {
	return z.ctx.FromBool(b)
}

func (z *Z3) SelfEqual(value z3.Value) z3.Bool {
	switch value := value.(type) {
	case z3.Int:
		return value.Eq(value)
	case z3.Bool:
		return value.Eq(value)
	case z3.Float:
		return value.IEEEEq(value)
	default:
		panic(fmt.Sprintf("unsupported parameter sort %s", value.Sort()))
	}
}

//nolint:ireturn // preserve concrete type
func (z *Z3) Simplify[T z3.Value](x T) T {
	y, ok := z.ctx.Simplify(x, z.ctx.Config()).(T)
	if !ok {
		panic(fmt.Sprintf("simplification changed a type %s", x.Sort()))
	}

	return y
}

func (z *Z3) IsMaybeSAT(expr z3.Bool) bool {
	timeout := z.conf.LightCheckTimeout.Milliseconds()
	if timeout <= 0 {
		panic("invalid light check timeout")
	}

	c := z.ctx.Config()

	c.SetUint("timeout", uint(timeout))
	defer c.SetUint("timeout", 0)

	s := z3.NewSolver(z.ctx)
	s.Assert(expr)

	sat, err := s.Check()

	return sat || err != nil
}

func (z *Z3) Check(expr z3.Bool) any {
	timeout := z.conf.HeavyCheckTimeout.Milliseconds()
	if timeout <= 0 {
		panic("invalid heavy check timeout")
	}

	c := z.ctx.Config()

	c.SetUint("timeout", uint(timeout))
	defer c.SetUint("timeout", 0)

	solver := z3.NewSolver(z.ctx)
	solver.Assert(expr)

	sat, err := solver.Check()
	if err != nil {
		return Unknown{}
	}

	if !sat {
		return Unsat{}
	}

	m := solver.Model()

	return Sat{Model: m}
}
