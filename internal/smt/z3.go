package smt

import (
	"github.com/ebukreev/go-z3/z3"
)

type Z3 struct {
	ctx    *z3.Context
	config *z3.Config
}

func NewZ3() *Z3 {
	config := &z3.Config{}
	ctx := z3.NewContext(config)

	return &Z3{
		ctx:    ctx,
		config: config,
	}
}
