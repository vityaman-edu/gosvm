package svm

import (
	"github.com/vityaman-edu/gosvm/internal/interpreter"
	"github.com/vityaman-edu/gosvm/internal/sched"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type State = state.State

type loopInput struct {
	Function ssa.Function
	Limit    int
	PrintSMT bool
}

func loop(input loopInput) error {
	var scheduler sched.Scheduler[*State]

	scheduler = sched.NewEisenhowerScheduler(sched.NewBfsEisenhower[*State]())
	scheduler = sched.NewLimitedScheduler(input.Limit, scheduler)

	scheduler.Submit(state.Entrypoint(input.Function.Entry(), smt.NewZ3(), input.PrintSMT))

	for {
		pred, ok := scheduler.Poll()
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
			scheduler.Submit(&ctx)
		}
	}

	return nil
}
