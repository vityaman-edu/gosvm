package memory

import (
	"fmt"
	"go/types"
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
)

type Bank struct {
	z3        TZ3
	sorts     map[TypeKey]z3.Sort
	distincts map[TypeKey][]z3.Value
	segments  map[TypeKey]z3.Array
}

func New(solver *smt.Z3) *Bank {
	return &Bank{
		z3:        TZ3{Z3: solver},
		sorts:     make(map[TypeKey]z3.Sort),
		distincts: make(map[TypeKey][]z3.Value),
		segments:  make(map[TypeKey]z3.Array),
	}
}

func (bank *Bank) Clone() *Bank {
	return &Bank{
		z3:        bank.z3,
		sorts:     maps.Clone(bank.sorts),
		distincts: maps.Clone(bank.distincts),
		segments:  maps.Clone(bank.segments),
	}
}

func (bank *Bank) Condition() z3.Bool {
	v := bank.z3.Bool(true)
	for _, distincts := range bank.distincts {
		v.And(bank.z3.Ctx.Distinct(distincts...))
	}
	return v
}

func (bank *Bank) Alloc(t types.Type) (z3.Value, error) {
	key, err := bank.getTypeKey(t)
	if err != nil {
		return nil, nil
	}

	bank.sorts[key], err = bank.z3.Sort(t)
	if err != nil {
		return nil, nil
	}

	sort := bank.z3.PtrSort(key)
	addr := bank.z3.Ctx.FreshConst("alloc", sort)
	bank.distincts[key] = append(bank.distincts[key], addr)

	return addr, nil
}

func (bank *Bank) Load(addr z3.Value) (z3.Value, error) {
	key, err := GetElemTypeKey(addr)
	if err != nil {
		return nil, err
	}

	arr, err := bank.getSegment(key)
	if err != nil {
		return nil, err
	}

	return arr.Select(addr), nil
}

func (bank *Bank) Store(addr, val z3.Value) error {
	key, err := GetElemTypeKey(addr)
	if err != nil {
		return err
	}

	arr, err := bank.getSegment(key)
	if err != nil {
		return err
	}

	bank.segments[key] = arr.Store(addr, val)

	return nil
}

func (bank *Bank) getTypeKey(t types.Type) (TypeKey, error) {
	key, err := ToTypeKey(t)
	if err != nil {
		return "", nil
	}

	return key, nil
}

func (bank *Bank) getSegment(key TypeKey) (z3.Array, error) {
	arr, ok := bank.segments[key]
	if ok {
		return arr, nil
	}

	dom := bank.z3.PtrSort(key)

	codom, ok := bank.sorts[key]
	if !ok {
		return z3.Array{}, fmt.Errorf("unknown sort of %s", key)
	}

	fresh := bank.z3.Ctx.FreshConst("nil", codom)
	arr = bank.z3.Ctx.ConstArray(dom, fresh)

	return arr, nil
}
