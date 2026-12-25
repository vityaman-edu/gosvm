package svm

import (
	"github.com/vityaman-edu/gosvm/internal/interpreter"
	"github.com/vityaman-edu/gosvm/internal/sched"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type loopInput struct {
	Function ssa.Function
	Limit    int
	PrintSMT bool
}

func loop(input loopInput) error {
	var scheduler sched.Scheduler[*state.ExecutionContext]

	scheduler = sched.NewEisenhowerScheduler(sched.NewBfsEisenhower[*state.ExecutionContext]())
	scheduler = sched.NewLimitedScheduler(input.Limit, scheduler)

	start := interpreter.Entrypoint(interpreter.InterpreterArgs{
		Entry:    input.Function.Entry(),
		Z3:       smt.NewZ3(),
		PrintSMT: input.PrintSMT,
	})

	scheduler.Submit(&start)

	for {
		pred, ok := scheduler.Poll()
		if !ok {
			break
		}

		// dump false path prunning
		if v, isLiteral := pred.PathCondition.AsBool(); isLiteral && !v {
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
