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

	dom := bank.z3.SortPtr(key)

	bank.isLazy[key] = bank.z3.Ctx.ConstArray(dom, bank.z3.Bool(true))
	bank.isExternal[key] = bank.z3.Ctx.FuncDecl("isExternal_"+string(key), []z3.Sort{dom}, bank.z3.Ctx.BoolSort())

	null, err := bank.allocateExternalPtr(key)
	if err != nil {
		return err
	}

	bank.nils[key] = null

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
	receiver, err := bank.allocateInternalPtr(key)
	if err != nil {
		return nil, err
	}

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

func (bank *Bank) allocateLazyStruct(typ *gotypes.Struct, key types.Key) (z3.Value, error) {
	receiver := bank.allocatePtr("lazy", key)

	fields := bank.fields[key]
	entry := bank.entryFields[key]

	for field := range typ.Fields() {
		typ := field.Type()

		fieldKey, err := bank.typeKey(typ)
		if err != nil {
			return nil, err
		}

		ptr, err := bank.allocateLazy(typ, fieldKey)
		if err != nil {
			return nil, err
		}

		name := FieldName(field.Name())

		// exception unsafe, unlucky :o)
		fields[name] = fields[name].Store(receiver, ptr)
		entry[name] = entry[name].Store(receiver, ptr)
	}

	err := bank.deriveExternalStruct(typ, receiver, key)
	if err != nil {
		return nil, err
	}

	return receiver, nil
}

func (bank *Bank) deriveExternalStruct(typ *gotypes.Struct, ptr z3.Value, key types.Key) error {
	for field := range typ.Fields() {
		if _, ok := field.Type().Underlying().(*gotypes.Pointer); !ok {
			continue
		}

		member := bank.fields[key][FieldName(field.Name())].Select(ptr)

		err := bank.AssumeExternal(member)
		if err != nil {
			return err
		}
	}

	return nil
}

func (fork Fork) loadStruct(typ *gotypes.Struct, key types.Key, ptr z3.Value) (Forks, error) {
	return fork.Memory.cloneStruct(typ, key, ptr)
}

func (fork Fork) storeStruct(typ *gotypes.Struct, ptr, val z3.Value) (Forks, error) {
	assigned, err := fork.Memory.assignStruct(typ, ptr, val)
	if err != nil {
		return nil, err
	}

	stored := make(Forks, 0, len(assigned))

	for _, assign := range assigned {
		stored = append(stored, assign.fork())
	}

	return stored, nil
}

func (bank *Bank) cloneStruct(typ *gotypes.Struct, key types.Key, src z3.Value) (Forks, error) {
	dst, err := bank.allocateStruct(typ, key)
	if err != nil {
		return nil, err
	}

	assigned, err := bank.assignStruct(typ, dst, src)
	if err != nil {
		return nil, err
	}

	clones := make(Forks, 0, len(assigned))

	for _, b := range assigned {
		clone := b.fork()
		clone.Value = dst

		clones = append(clones, clone)
	}

	return clones, nil
}

func (bank *Bank) assignStruct(typ *gotypes.Struct, dst, src z3.Value) ([]*Bank, error) {
	banks := []*Bank{bank}

	for field := range typ.Fields() {
		name := FieldName(field.Name())

		assigned := make([]*Bank, 0, len(banks))

		for _, b := range banks {
			copied, err := b.copyField(dst, src, name)
			if err != nil {
				return nil, err
			}

			assigned = append(assigned, copied...)
		}

		banks = assigned
	}

	return banks, nil
}

func (bank *Bank) copyField(dst, src z3.Value, name FieldName) ([]*Bank, error) {
	srcAddrs, err := bank.FieldAddr(src, name)
	if err != nil {
		return nil, err
	}

	banks := make([]*Bank, 0, len(srcAddrs))

	for _, srcAddr := range srcAddrs {
		copied, err := bank.copyValue(dst, name, srcAddr)
		if err != nil {
			return nil, err
		}

		banks = append(banks, copied...)
	}

	return banks, nil
}

func (bank *Bank) copyValue(dst z3.Value, name FieldName, srcAddr Fork) ([]*Bank, error) {
	loads, err := srcAddr.Memory.Load(srcAddr.Value)
	if err != nil {
		return nil, err
	}

	banks := make([]*Bank, 0, len(loads))

	for _, load := range loads {
		stored, err := bank.storeField(dst, name, load)
		if err != nil {
			return nil, err
		}

		banks = append(banks, stored...)
	}

	return banks, nil
}

func (bank *Bank) storeField(dst z3.Value, name FieldName, load Fork) ([]*Bank, error) {
	dstAddrs, err := load.Memory.FieldAddr(dst, name)
	if err != nil {
		return nil, err
	}

	banks := make([]*Bank, 0, len(dstAddrs))

	for _, dstAddr := range dstAddrs {
		stores, err := dstAddr.Memory.Store(dstAddr.Value, load.Value)
		if err != nil {
			return nil, err
		}

		for _, store := range stores {
			banks = append(banks, store.Memory)
		}
	}

	return banks, nil
}
