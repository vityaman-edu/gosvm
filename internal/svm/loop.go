package svm

import (
	"go/token"
	"math/rand/v2"

	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/expr"
	"github.com/vityaman-edu/gosvm/internal/interpreter"
	"github.com/vityaman-edu/gosvm/internal/scheduler"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/state"
	"github.com/vityaman-edu/gosvm/internal/types"
	"github.com/vityaman-edu/gosvm/internal/ut"
	gossa "golang.org/x/tools/go/ssa"
)

type loopInput struct {
	Function         ssa.Function
	FileSet          *token.FileSet
	Limit            int
	Seed             uint64
	LightCheckRlimit uint
	HeavyCheckRlimit uint
	LogConf          LogConfig
}

func loop(input loopInput) ut.TestSuite {
	solver := expr.Z3{Z3: &types.Z3{Z3: newZ3(&input)}}

	logging := &LogObserver{f: input.FileSet, conf: input.LogConf}
	testing := &ut.UTObserver{Suite: ut.TestSuite{
		Function: input.Function,
		Cases:    []ut.TestCase{},
	}, Z3: solver.Z3.Z3}
	observer := event.Seq(logging, testing)

	inner := scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched := scheduler.NewLimited(input.Limit, inner)

	for _, entry := range entrypoint(input.Function, solver) {
		sched.Submit(entry)
	}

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

	return testing.Suite
}

func entrypoint(function ssa.Function, solver expr.Z3) []*State {
	entry := state.Entrypoint(function.Entry(), solver.Z3)

	var byValue []*gossa.Parameter

	for _, param := range function.Go.Params {
		value, err := solver.TranslateValue(param, entry.Locals)
		if err != nil {
			panic(err)
		}

		entry.Locals.Set(param, value)

		constraint := solver.SelfEqual(value)
		entry.PC = solver.Simplify(entry.PC.And(constraint))

		err = entry.Memory.Register(param.Type())
		if err != nil {
			panic(err)
		}

		if _, ok := value.(z3.Uninterpreted); !ok {
			continue
		}

		err = entry.Memory.AssumeExternal(value)
		if err != nil {
			panic(err)
		}

		if _, ok := param.Type().Underlying().(*gotypes.Struct); ok {
			byValue = append(byValue, param)
		}
	}

	states := []*state.State{entry}

	for _, param := range byValue {
		states = cloneParam(states, param)
	}

	return states
}

func cloneParam(states []*state.State, param *gossa.Parameter) []*state.State {
	cloned := make([]*state.State, 0, len(states))

	for _, entry := range states {
		src, _ := entry.Locals.Get(param)

		forks, err := entry.Memory.Copy(param.Type(), src)
		if err != nil {
			panic(err)
		}

		for _, fork := range forks {
			forked := entry.CloneWithMemory(state.ReasonMemory, fork.Memory)
			forked.Locals.Set(param, fork.Value)

			cloned = append(cloned, forked)
		}
	}

	return cloned
}

func newZ3(input *loopInput) *smt.Z3 {
	return smt.NewZ3(smt.Z3Config{
		RandomSeed:       uint(input.Seed),
		LightCheckRlimit: input.LightCheckRlimit,
		HeavyCheckRlimit: input.HeavyCheckRlimit,
	})
}
