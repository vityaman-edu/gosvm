package interpreter

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretJump(state *State, _ *gossa.Jump) []*State {
	succs := state.Succs()

	then := state.Clone(ReasonJump)
	then.GoTo(succs[0])

	return []*State{then}
}

func (interp *Interpreter) interpretIf(state *State, instr *gossa.If) []*State {
	condV, err := interp.translateValue(state, instr.Cond)
	if err != nil {
		return interp.unsupported(state)
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return interp.unsupported(state)
	}

	succs := state.Succs()

	brThen := state.Clone(ReasonThen)
	brThen.PC = interp.z3.Simplify(brThen.PC.And(cond))
	brThen.GoTo(succs[0])

	brElse := state.Clone(ReasonElse)
	brElse.PC = interp.z3.Simplify(brElse.PC.And(cond.Not()))
	brElse.GoTo(succs[1])

	nexts := []*State{}

	for _, branch := range []*State{brThen, brElse} {
		if interp.z3.IsMaybeSAT(branch.Condition()) {
			nexts = append(nexts, branch)
		} else {
			interp.observer.OnTermination(event.TerminationEvent{State: branch, Kind: event.TerminationUnsat})
		}
	}

	return nexts
}

func (interp *Interpreter) interpretCall(state *State, instr *gossa.Call) []*State {
	callee := instr.Call.StaticCallee()
	if callee == nil {
		return interp.unsupported(state)
	}

	frame := state.Clone(ReasonCall)
	frame.Caller = state
	frame.Locals = NewLocals()
	frame.GoTo(ssa.Function{Go: callee}.Entry())

	params := callee.Params
	args := instr.Call.Args

	if len(params) != len(args) {
		return interp.unsupported(state)
	}

	for index := range args {
		param, arg := params[index], args[index]

		argV, err := interp.translateValue(state, arg)
		if err != nil {
			return interp.unsupported(state)
		}

		interp.store(frame, param, argV)
	}

	return []*State{frame}
}

func (interp *Interpreter) interpretReturn(state *State, instr *gossa.Return) []*State {
	caller := state.Caller

	if caller == nil {
		return interp.terminate(state, event.TerminationExit)
	}

	callee, ok := caller.IP.Instr().(*gossa.Call)
	if !ok {
		return interp.unsupported(state)
	}

	if 1 < len(instr.Results) {
		return interp.unsupported(state)
	}

	resume := caller.Clone(ReasonReturn)
	resume.Parent = state

	if len(instr.Results) == 1 {
		ssaV := instr.Results[0]

		smtV, err := interp.translateValue(state, ssaV)
		if err != nil {
			return interp.unsupported(state)
		}

		interp.store(resume, callee, smtV)
	}

	resume.Memory = state.Memory

	resume.PC = state.PC

	return interp.next(resume)
}

func (interp *Interpreter) interpretPanic(state *State, _ *gossa.Panic) []*State {
	return interp.terminate(state, event.TerminationPanic)
}
