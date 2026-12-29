package smt

import (
	"github.com/ebukreev/go-z3/z3"
)

const (
	RandomSeedDefault       = 0
	LightCheckRlimitDefault = 150_000
	HeavyCheckRlimitDefault = 7_500_000
)

type Z3Config struct {
	RandomSeed       uint
	LightCheckRlimit uint
	HeavyCheckRlimit uint
}

type Z3 struct {
	Ctx  *z3.Context
	Conf Z3Config
}

func NewZ3(conf Z3Config) *Z3 {
	if conf.LightCheckRlimit == 0 {
		conf.LightCheckRlimit = LightCheckRlimitDefault
	}

	if conf.HeavyCheckRlimit == 0 {
		conf.HeavyCheckRlimit = HeavyCheckRlimitDefault
	}

	// see https://github.com/vityaman-edu/gosvm/issues/12
	zconf := z3.NewContextConfig()

	return &Z3{
		Ctx:  z3.NewContext(zconf),
		Conf: conf,
	}
}
