package svm

import (
	"math/rand/v2"

	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/interpreter"
	"github.com/vityaman-edu/gosvm/internal/scheduler"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type loopInput struct {
	Function ssa.Function
	Limit    int
	Seed     uint64
	PrintSMT bool
}

func loop(input loopInput) error {
	inner := scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched := scheduler.NewLimited(input.Limit, inner)

	sched.Submit(state.Entrypoint(input.Function.Entry(), smt.NewZ3()))

	interp := interpreter.New(input.PrintSMT, event.NilObserver{})

	for {
		pred, ok := sched.Poll()
		if !ok {
			break
		}

		// dump false path prunning
		if v, isLiteral := pred.PC.AsBool(); isLiteral && !v {
			continue
		}

		next, err := interp.Interpret(pred)
		if err != nil {
			return err
		}

		if interpreter.IsExit(next) {
			continue
		}

		for _, ctx := range next {
			sched.Submit(ctx)
		}
	}

	for {
		interrupted, ok := inner.Poll()
		if !ok {
			break
		}

		interp.Observer.OnTermination(event.TerminationEvent{
			State: interrupted,
			Kind:  event.TerminationInterrupted,
		})
	}

	return nil
}
