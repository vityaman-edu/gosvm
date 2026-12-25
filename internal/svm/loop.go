package svm

import (
	"github.com/vityaman-edu/gosvm/internal/sched"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
)

type loopInput struct {
	Function ssa.Function
	Limit    int
	PrintSMT bool
}

func loop(input loopInput) error {
	var scheduler sched.Scheduler[*ExecutionContext]

	scheduler = sched.NewEisenhowerScheduler(sched.NewBfsEisenhower[*ExecutionContext]())
	scheduler = sched.NewLimitedScheduler(input.Limit, scheduler)

	start := Entrypoint(InterpreterArgs{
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

		next, err := pred.Interpret()
		if err != nil {
			return err
		}

		for _, interpreter := range next {
			scheduler.Submit(&interpreter)
		}
	}

	return nil
}
