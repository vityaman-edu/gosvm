package svm

import (
	"math/rand/v2"

	"github.com/vityaman-edu/gosvm/internal/interpreter"
	"github.com/vityaman-edu/gosvm/internal/scheduler"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type State = state.State

type loopInput struct {
	Function ssa.Function
	Limit    int
	Seed     uint64
	PrintSMT bool
}

func loop(input loopInput) error {
	var sched scheduler.Scheduler[*State]

	sched = scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched = scheduler.NewLimited(input.Limit, sched)

	sched.Submit(state.Entrypoint(input.Function.Entry(), smt.NewZ3(), input.PrintSMT))

	for {
		pred, ok := sched.Poll()
		if !ok {
			break
		}

		if pred.IsExit() {
			continue
		}

		// dump false path prunning
		if v, isLiteral := pred.PC.AsBool(); isLiteral && !v {
			continue
		}

		next, err := interpreter.Interpret(pred)
		if err != nil {
			return err
		}

		for _, ctx := range next {
			sched.Submit(&ctx)
		}
	}

	return nil
}
