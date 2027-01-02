package ut

import (
	"fmt"

	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type UTObserver struct {
	Z3    *smt.Z3
	Suite TestSuite
}

func (o *UTObserver) OnTermination(term event.TerminationEvent) {
	switch term.Kind {
	case event.TerminationExit,
		event.TerminationPanic,
		event.TerminationUnsupported:
		// accept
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
	test := TestCase{
		Args:        []Argument{},
		Setup:       []string{},
		PanicSafety: panicSafety(term.Kind),
	}

	recon := newReconstructor(sat.Model, term.State.Memory)

	entry := root(term.State)

	for _, param := range o.Suite.Function.Go.Params {
		z3v, ok := entry.Locals.Get(param)
		if !ok {
			continue
		}

		value, err := recon.Value(param.Type(), z3v)
		if err != nil {
			panic(fmt.Sprintf(
				"reconstruct %s param %s: %s",
				o.Suite.Function.Go.Name(),
				param.Name(),
				err,
			))
		}

		test.Args = append(test.Args, Argument{
			Name:  param.Name(),
			Value: value,
		})
	}

	test.Setup = recon.setup

	o.Suite.Cases = append(o.Suite.Cases, test)
}

func root(s *state.State) *state.State {
	for s.Parent != nil {
		s = s.Parent
	}

	return s
}

func panicSafety(kind event.TerminationKind) TestPanicSafety {
	switch kind {
	case event.TerminationPanic:
		return TestPanicUnsafe
	case event.TerminationUnsupported:
		return TestPanicUnknown
	default:
		return TestPanicSafe
	}
}
