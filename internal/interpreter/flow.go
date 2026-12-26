package interpreter

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretJump(state *State, _ *gossa.Jump) ([]*State, error) {
	succs := state.Succs()

	then := state.Clone(ReasonJump)
	then.GoTo(succs[0])

	return []*State{then}, nil
}

func (interp *Interpreter) interpretIf(state *State, instr *gossa.If) ([]*State, error) {
	condV, err := translateValue(state, instr.Cond)
	if err != nil {
		return nil, err
	}

	cond, okk := condV.(z3.Bool)
	if !okk {
		return nil, ssa.Errorf("expected Bool If condition, got %s", instr.Pos(), cond.Sort())
	}

	succs := state.Succs()

	brThen := state.Clone(ReasonThen)
	brThen.PC = state.Z3.Simplify(brThen.PC.And(cond))
	brThen.GoTo(succs[0])

	brElse := state.Clone(ReasonElse)
	brElse.PC = state.Z3.Simplify(brElse.PC.And(cond.Not()))
	brElse.GoTo(succs[1])

	return []*State{brThen, brElse}, nil
}

func (interp *Interpreter) interpretCall(state *State, instr *gossa.Call) ([]*State, error) {
	callee := instr.Call.StaticCallee()
	if callee == nil {
		return nil, ssa.Errorf("Call to statically unknown calee is not supported", instr.Pos())
	}

	frame := state.Clone(ReasonCall)
	frame.Caller = state
	frame.Locals = NewLocals()
	frame.GoTo(ssa.Function{Go: callee}.Entry())

	params := callee.Params
	args := instr.Call.Args

	if len(params) != len(args) {
		return nil, ssa.Errorf("Call arguments count mismatch, expected %s, got %s", instr.Pos(), len(params), len(args))
	}

	for index := range args {
		param, arg := params[index], args[index]

		argV, err := translateValue(state, arg)
		if err != nil {
			return nil, err
		}

		interp.store(frame, param, argV)
	}

	return []*State{frame}, nil
}

func (interp *Interpreter) interpretReturn(state *State, instr *gossa.Return) ([]*State, error) {
	caller := state.Caller

	if caller == nil {
		interp.Observer.OnTermination(event.TerminationEvent{State: state, Kind: event.TerminationExit})

		return []*State{nil}, nil
	}

	callee, ok := caller.IP.Instr().(*gossa.Call)
	if !ok {
		return nil, ssa.Errorf("Return not to callee: wtf?!", instr.Pos())
	}

	if 1 < len(instr.Results) {
		return nil, ssa.Errorf("Multiple return values are not supported", instr.Pos())
	}

	resume := caller.Clone(ReasonReturn)
	resume.Parent = state

	if len(instr.Results) == 1 {
		ssaV := instr.Results[0]

		smtV, err := translateValue(state, ssaV)
		if err != nil {
			return nil, err
		}

		interp.store(resume, callee, smtV)
	}

	resume.IP.Inc()
	resume.PC = state.PC

	return []*State{resume}, nil
}

func (interp *Interpreter) interpretPanic(state *State, _ *gossa.Panic) ([]*State, error) {
	interp.Observer.OnTermination(event.TerminationEvent{State: state, Kind: event.TerminationPanic})

	return []*State{nil}, nil
}
