package smt

import (
	"time"

	"github.com/ebukreev/go-z3/z3"
)

const (
	RandomSeedDefault        = 0
	LightCheckTimeoutDefault = 100 * time.Millisecond
	HeavyCheckTimeoutDefault = 5 * time.Second
)

type Z3Config struct {
	RandomSeed        uint
	LightCheckTimeout time.Duration
	HeavyCheckTimeout time.Duration
}

type Z3 struct {
	Ctx  *z3.Context
	Conf Z3Config
}

func NewZ3(conf Z3Config) *Z3 {
	if conf.LightCheckTimeout.Milliseconds() == 0 {
		conf.LightCheckTimeout = LightCheckTimeoutDefault
	}

	if conf.HeavyCheckTimeout.Milliseconds() == 0 {
		conf.HeavyCheckTimeout = HeavyCheckTimeoutDefault
	}

	// see https://github.com/vityaman-edu/gosvm/issues/12
	zconf := z3.NewContextConfig()

	return &Z3{
		Ctx:  z3.NewContext(zconf),
		Conf: conf,
	}
}
