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

type EntryState uint8

const (
	EntryUntouched EntryState = iota
	EntryExternal
)

func (bank *Bank) Entry(ptr z3.Value, model *z3.Model) (EntryState, error) {
	isLazy, err := bank.lazy(ptr)
	if err != nil {
		return 0, err
	}

	untouched, err := bank.holds(isLazy, model)
	if err != nil {
		return 0, err
	}

	if untouched {
		return EntryUntouched, nil
	}

	isExternal, err := bank.external(ptr)
	if err != nil {
		return 0, err
	}

	external, err := bank.holds(isExternal, model)
	if err != nil {
		return 0, err
	}

	if !external {
		return 0, fmt.Errorf("%w: %s", ErrInternalReference, ptr)
	}

	return EntryExternal, nil
}

func (bank *Bank) holds(fact z3.Value, model *z3.Model) (bool, error) {
	flag, ok := model.Eval(fact, true /*completion*/).(z3.Bool)
	if !ok {
		return false, fmt.Errorf("holds: %w, expected bool, got %s", ErrUnexpectedValue, fact.Sort())
	}

	value, literal := flag.AsBool()

	return literal && value, nil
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

func (bank *Bank) assumeNonNil(ptr z3.Value, key types.Key) error {
	null, ok := bank.nils[key]
	if !ok {
		return fmt.Errorf("assume non nil: %w %s", ErrNoNilForType, key)
	}

	return bank.assume(bank.z3.Ctx.Distinct(ptr, null))
}
