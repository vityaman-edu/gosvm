package svm

import (
	"go/token"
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
	FileSet  *token.FileSet
	Limit    int
	Seed     uint64
	LogConf  LogConfig
}

func loop(input loopInput) error {
	z3 := newZ3(&input)

	inner := scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched := scheduler.NewLimited(input.Limit, inner)

	sched.Submit(state.Entrypoint(input.Function.Entry(), z3))

	observer := &LogObserver{
		f:    input.FileSet,
		conf: input.LogConf,
	}

	interp := interpreter.New(observer)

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

func newZ3(input *loopInput) *smt.Z3 {
	return smt.NewZ3(smt.Z3Config{
		RandomSeed:        uint(input.Seed),
		LightCheckTimeout: smt.LightCheckTimeoutDefault,
		HeavyCheckTimeout: smt.HeavyCheckTimeoutDefault,
	})
}
