package memory

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) Condition() z3.Bool {
	condition := bank.pc

	for _, distincts := range bank.freshes {
		condition = condition.And(bank.z3.Ctx.Distinct(distincts...))
	}

	for key, ptrs := range bank.nonNils {
		for _, ptr := range ptrs {
			condition = condition.And(bank.z3.Ctx.Distinct(ptr, bank.nils[key]))
		}
	}

	return condition
}

func (bank *Bank) lazy(ptr z3.Value) (z3.Bool, error) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return z3.Bool{}, err
	}

	isLazy, ok := bank.isLazy[key].Select(ptr).(z3.Bool)
	if !ok {
		return z3.Bool{}, fmt.Errorf("is lazy: %w, expected bool, got %s", ErrUnexpectedValue, ptr.Sort())
	}

	return isLazy, nil
}

func (bank *Bank) external(ptr z3.Value) (z3.Bool, error) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return z3.Bool{}, err
	}

	isExternal, ok := bank.isExternal[key].Apply(ptr).(z3.Bool)
	if !ok {
		return z3.Bool{}, fmt.Errorf("is external: %w, expected bool, got %s", ErrUnexpectedValue, ptr.Sort())
	}

	return isExternal, nil
}

func (bank *Bank) assume(fact z3.Bool) error {
	bank.pc = bank.z3.Simplify(bank.pc.And(fact))

	return nil
}

func (bank *Bank) assumeEq(lhs, rhs z3.Value) error {
	lhsPtr, isPtr := lhs.(z3.Uninterpreted)
	if !isPtr {
		return fmt.Errorf("assume eq: %w, expected pointer, got %s", ErrUnexpectedValue, lhs.Sort())
	}

	rhsPtr, isPtr := rhs.(z3.Uninterpreted)
	if !isPtr {
		return fmt.Errorf("assume eq: %w, expected pointer, got %s", ErrUnexpectedValue, rhs.Sort())
	}

	return bank.assume(lhsPtr.Eq(rhsPtr))
}

func (bank *Bank) assumeExternal(ptr z3.Value, external bool) error {
	fact, err := bank.external(ptr)
	if err != nil {
		return err
	}

	if !external {
		fact = fact.Not()
	}

	return bank.assume(fact)
}

func (bank *Bank) assumeNonNil(ptr z3.Value, key types.Key) {
	id := ptr.AsAST().ID()
	bank.nonNils[key][id] = ptr
}
