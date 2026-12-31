package memory

import (
	"maps"

	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

type FieldName string

func (bank *Bank) registerStruct(typ *gotypes.Struct, key types.Key) error {
	for f := range typ.Fields() {
		err := bank.Register(f.Type())
		if err != nil {
			return err
		}
	}

	bank.nils[key] = bank.allocatePtr("nil", key)
	bank.nonNils[key] = make(map[uint64]z3.Value)

	dom := bank.z3.SortPtr(key)

	fields := make(map[FieldName]z3.Array)

	for f := range typ.Fields() {
		name := FieldName(f.Name())

		typ := f.Type()

		fieldKey, err := types.ToKey(typ)
		if err != nil {
			return err
		}

		sort := bank.z3.Ctx.ArraySort(dom, bank.z3.SortPtr(fieldKey))

		arr, err := bank.freshArray("field_"+string(key)+"_"+string(name), sort)
		if err != nil {
			return err
		}

		fields[name] = arr
	}

	bank.fields[key] = fields
	bank.entryFields[key] = maps.Clone(fields)

	return nil
}

func (bank *Bank) allocateStruct(typ *gotypes.Struct, key types.Key) (z3.Value, error) {
	receiver := bank.allocatePtr("alloc", key)

	fields := bank.fields[key]

	for field := range typ.Fields() {
		typ := field.Type()

		ptr, err := bank.Allocate(typ)
		if err != nil {
			return nil, err
		}

		name := FieldName(field.Name())

		// exception unsafe, unlucky :o)
		fields[name] = fields[name].Store(receiver, ptr)
	}

	return receiver, nil
}

func (bank *Bank) cloneStruct(typ *gotypes.Struct, key types.Key, src z3.Value) (z3.Value, error) {
	dst, err := bank.allocateStruct(typ, key)
	if err != nil {
		return nil, err
	}

	err = bank.assignStruct(typ, dst, src)
	if err != nil {
		return nil, err
	}

	return dst, nil
}

func (bank *Bank) assignStruct(typ *gotypes.Struct, dst, src z3.Value) error {
	for f := range typ.Fields() {
		name := FieldName(f.Name())

		srcP, err := bank.FieldAddr(src, name)
		if err != nil {
			return err
		}

		dstP, err := bank.FieldAddr(dst, name)
		if err != nil {
			return err
		}

		srcV, err := bank.Load(srcP)
		if err != nil {
			return err
		}

		err = bank.Store(dstP, srcV)
		if err != nil {
			return err
		}
	}

	return nil
}
