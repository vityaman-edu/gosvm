package ut

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type UTObserver struct {
	Z3    *smt.Z3
	Suite TestSuite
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

func (o *UTObserver) OnLocalStore(_ event.LocalStoreEvent) {
}

func (o *UTObserver) OnSsaBlock(_ event.SsaBlockEvent) {
}

func (o *UTObserver) OnSsaInstr(_ event.SsaInstrEvent) {
}

func (o *UTObserver) OnSAT(sat smt.Sat, st *state.State) {
	test := TestCase{Args: nil}

	for _, param := range o.Suite.Function.Go.Params {
		z3v, ok := st.Locals.Get(param)
		if !ok {
			continue
		}

		v := sat.Model.Eval(z3v, true /*completion*/)
		test.Args = append(test.Args, Argument{
			Name:  param.Name(),
			Value: goLiteral(v),
		})
	}

	o.Suite.Cases = append(o.Suite.Cases, test)
}
