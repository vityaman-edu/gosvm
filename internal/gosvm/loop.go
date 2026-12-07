package gosvm

import (
	"github.com/vityaman-edu/gosvm/internal/gosched"
	"github.com/vityaman-edu/gosvm/internal/gosmt"
	"github.com/vityaman-edu/gosvm/internal/gossa"
)

type loopInput struct {
	Function gossa.Function
	Limit    int
	PrintSMT bool
}

func loop(input loopInput) error {
	var sched gosched.Scheduler[*ExecutionContext]

	sched = gosched.NewEisenhowerScheduler(gosched.NewBfsEisenhower[*ExecutionContext]())
	sched = gosched.NewLimitedScheduler(input.Limit, sched)

	start := Entrypoint(InterpreterArgs{
		Entry:    input.Function.Entry(),
		Z3:       gosmt.NewZ3(),
		PrintSMT: input.PrintSMT,
	})

	sched.Submit(&start)

	for {
		pred, ok := sched.Poll()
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
			sched.Submit(&interpreter)
		}
	}

	return nil
}
