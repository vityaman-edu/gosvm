package ut

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/smt"
)

type UTObserver struct {
	Z3    *smt.Z3
	Suite TestSuite
}

func (o *UTObserver) OnTermination(term event.TerminationEvent) {
	switch term.Kind {
	case event.TerminationExit:
		// accept
	case event.TerminationPanic:
		// accept
	case event.TerminationUnsupported:
		return
	case event.TerminationUnsat:
		return
	case event.TerminationInterrupted:
		return
	}

	switch s := o.Z3.Check(term.State.Condition()).(type) {
	case smt.Unsat:
		// do nothing

	case smt.Sat:
		o.OnSAT(s, term)

	case smt.Unknown:
		// do nothing

	default:
		panic("unexpected satisfability")
	}
}

func (o *UTObserver) OnLocalStore(_ event.LocalStoreEvent) {
}

func (o *UTObserver) OnMemoryStore(_ event.MemoryStoreEvent) {
}

func (o *UTObserver) OnSsaBlock(_ event.SsaBlockEvent) {
}

func (o *UTObserver) OnSsaInstr(_ event.SsaInstrEvent) {
}

func (o *UTObserver) OnSAT(sat smt.Sat, term event.TerminationEvent) {
	test := TestCase{Args: nil, IsPanic: term.Kind == event.TerminationPanic}

	for _, param := range o.Suite.Function.Go.Params {
		z3v, ok := term.State.Locals.Get(param)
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
