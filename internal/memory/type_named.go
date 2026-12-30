package memory

import (
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) registerNamed(typ *gotypes.Named, key types.Key) error {
	return bank.register(typ.Underlying(), key)
}

func (bank *Bank) allocateNamed(typ *gotypes.Named, key types.Key) (z3.Value, error) {
	return bank.allocate(typ.Underlying(), key)
}

func (bank *Bank) zeroNamed(typ *gotypes.Named, key types.Key) (z3.Value, error) {
	return bank.zero(typ.Underlying(), key)
}
