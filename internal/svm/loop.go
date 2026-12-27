package svm

import (
	"bytes"
	"fmt"
	"go/token"
	"math/rand/v2"
	"os"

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
	UTPath   string
	Limit    int
	Seed     uint64
	LogConf  LogConfig
}

func loop(input loopInput) error {
	solver := newZ3(&input)

	logging := &LogObserver{f: input.FileSet, conf: input.LogConf}
	testing := &ut.UTObserver{Suite: ut.TestSuite{
		Function: input.Function,
		Cases:    []ut.TestCase{},
	}, Z3: solver}
	observer := event.Seq(logging, testing)

	inner := scheduler.NewEisenhower(scheduler.NewRandom[*State](rand.NewPCG(input.Seed, 0)))
	sched := scheduler.NewLimited(input.Limit, inner)

	sched.Submit(entrypoint(input.Function, solver))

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

	return writeUT(testing.Suite, input.UTPath)
}

func entrypoint(function ssa.Function, solver *smt.Z3) *State {
	entry := state.Entrypoint(function.Entry(), solver)

	for _, param := range function.Go.Params {
		value, err := solver.TranslateValue(param, entry.Locals)
		if err != nil {
			panic(err)
		}

		entry.Locals.Set(param, value)

		constraint := solver.SelfEqual(value)
		entry.PC = solver.Simplify(entry.PC.And(constraint))
	}

	return entry
}

func writeUT(suite ut.TestSuite, path string) error {
	var buf bytes.Buffer

	_, err := suite.WriteTo(&buf)
	if err != nil {
		return fmt.Errorf("render unit test file %q: %w", path, err)
	}

	file, err := os.Create(path) //nolint:gosec // The path is a user-provided argument.
	if err != nil {
		return fmt.Errorf("create unit test file %q: %w", path, err)
	}
	defer file.Close() //nolint:errcheck // The write result is checked explicitly.

	_, err = file.Write(buf.Bytes())
	if err != nil {
		return fmt.Errorf("write unit test file %q: %w", path, err)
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
