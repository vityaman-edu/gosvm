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
	"github.com/vityaman-edu/gosvm/internal/ut"
)

type loopInput struct {
	Function ssa.Function
	FileSet  *token.FileSet
	Limit    int
	Seed     uint64
	LogConf  LogConfig
}

func loop(input loopInput) {
	solver := newZ3(&input)

	logging := &LogObserver{f: input.FileSet, conf: input.LogConf}
	testing := &ut.UTObserver{Suite: ut.TestSuite{
		Function: input.Function,
		Cases:    []ut.TestCase{},
	}, Z3: solver}
	observer := event.Seq(logging, testing)

	inner := scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched := scheduler.NewLimited(input.Limit, inner)

	sched.Submit(state.Entrypoint(input.Function.Entry(), solver))

	interp := interpreter.New(solver, observer)

	for {
		pred, ok := sched.Poll()
		if !ok {
			break
		}

		next := interp.Interpret(pred)

		for _, ctx := range next {
			sched.Submit(ctx)
		}
	}

	for {
		interrupted, ok := inner.Poll()
		if !ok {
			break
		}

		observer.OnTermination(event.TerminationEvent{
			State: interrupted,
			Kind:  event.TerminationInterrupted,
		})
	}
}

func newZ3(input *loopInput) *smt.Z3 {
	return smt.NewZ3(smt.Z3Config{
		RandomSeed:        uint(input.Seed),
		LightCheckTimeout: smt.LightCheckTimeoutDefault,
		HeavyCheckTimeout: smt.HeavyCheckTimeoutDefault,
	})
}
