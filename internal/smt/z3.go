package smt

import (
	"time"

	"github.com/ebukreev/go-z3/z3"
)

const (
	LightCheckTimeoutDefault = 100 * time.Millisecond
	HeavyCheckTimeoutDefault = 5 * time.Second
)

type Z3Config struct {
	LightCheckTimeout time.Duration
	HeavyCheckTimeout time.Duration
}

type Z3 struct {
	ctx  *z3.Context
	conf Z3Config
}

func NewZ3(conf Z3Config) *Z3 {
	if conf.LightCheckTimeout.Milliseconds() == 0 {
		conf.LightCheckTimeout = LightCheckTimeoutDefault
	}

	if conf.HeavyCheckTimeout.Milliseconds() == 0 {
		conf.HeavyCheckTimeout = HeavyCheckTimeoutDefault
	}

	return &Z3{
		ctx:  z3.NewContext(z3.NewContextConfig()),
		conf: conf,
	}
}
