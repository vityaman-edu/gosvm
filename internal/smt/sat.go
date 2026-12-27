package smt

import "github.com/ebukreev/go-z3/z3"

type Unsat struct{}

type Sat struct {
	Model *z3.Model
}

type Unknown struct{}
