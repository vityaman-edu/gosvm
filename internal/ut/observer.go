package ut

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type UTObserver struct {
	Suite TestSuite
	Z3    *smt.Z3
}

func (o *UTObserver) OnTermination(termination event.TerminationEvent) {
	switch s := o.Z3.Check(termination.State.PC).(type) {
	case smt.Unsat:
		// do nothing

	case smt.Sat:
		o.OnSAT(s, termination.State)

	case smt.Unknown:
		// do nothing

	default:
		panic("unexpected satisfability")
	}
}

func (o *UTObserver) OnLocalStore(event event.LocalStoreEvent) {
}

func (o *UTObserver) OnSsaBlock(event event.SsaBlockEvent) {
}

func (o *UTObserver) OnSsaInstr(event event.SsaInstrEvent) {
}

func (o *UTObserver) OnSAT(sat smt.Sat, state *state.State) {
	test := TestCase{}

	for _, p := range o.Suite.Function.Go.Params {
		z3v, ok := state.Locals.Get(p)
		if !ok {
			continue
		}

		v := sat.Model.Eval(z3v, true /*completion*/)
		test.Args = append(test.Args, Argument{
			Name:  p.Name(),
			Value: v.String(),
		})
	}

	o.Suite.Cases = append(o.Suite.Cases, test)
}
