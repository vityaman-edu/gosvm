package memory

import (
	"errors"
	"fmt"
	gotypes "go/types"
	"maps"
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
	"golang.org/x/tools/go/types/typeutil"
)

type Bank struct {
	z3 *types.Z3

	nils    map[types.Key]z3.Value
	nonNils map[types.Key]map[uint64]z3.Value // TODO: migrate to assume and pc
	freshes map[types.Key][]z3.Value

	segments   map[types.Key]z3.Array               // array : ptr_<key> -> <key>
	fields     map[types.Key]map[FieldName]z3.Array // array : ptr_<key> -> ptr_<field_key>
	isLazy     map[types.Key]z3.Array               // array : ptr_<key> -> Bool
	isExternal map[types.Key]z3.FuncDecl            // func  : ptr_<key> -> Bool

	entrySegments map[types.Key]z3.Array
	entryFields   map[types.Key]map[FieldName]z3.Array

	typs map[types.Key]gotypes.Type
	keys typeutil.Map // types.Key

	pc z3.Bool
}

var (
	ErrNoNilForType       = errors.New("no nil for type")
	ErrNoTypeFor          = errors.New("no type for")
	ErrNoSegmentFor       = errors.New("no segment for")
	ErrNoFieldsFor        = errors.New("no fields for")
	ErrNoArrayFor         = errors.New("no array for")
	ErrUnsupportedGoType  = errors.New("unsupported go type")
	ErrUndefinedForStruct = errors.New("undefined for struct is undefined")
	ErrUnregisteredType   = errors.New("unregistered type")
	ErrUnexpectedTypeKey  = errors.New("unexpected type key in bank")
	ErrUnexpectedValue    = errors.New("unexpected value in bank")
)

func New(solver *types.Z3) *Bank {
	return &Bank{
		z3: solver,

		nils:    make(map[types.Key]z3.Value),
		nonNils: make(map[types.Key]map[uint64]z3.Value),
		freshes: make(map[types.Key][]z3.Value),

		segments:   make(map[types.Key]z3.Array),
		fields:     make(map[types.Key]map[FieldName]z3.Array),
		isLazy:     make(map[types.Key]z3.Array),
		isExternal: make(map[types.Key]z3.FuncDecl),

		entrySegments: make(map[types.Key]z3.Array),
		entryFields:   make(map[types.Key]map[FieldName]z3.Array),

		typs: make(map[types.Key]gotypes.Type),
		keys: typeutil.Map{},

		pc: solver.Bool(true),
	}
}

func (bank *Bank) Clone() *Bank {
	return &Bank{
		z3: bank.z3,

		nils: maps.Clone(bank.nils),
		nonNils: func() map[types.Key]map[uint64]z3.Value {
			xs := make(map[types.Key]map[uint64]z3.Value, len(bank.nonNils))
			for k, v := range bank.nonNils {
				xs[k] = maps.Clone(v)
			}

			return xs
		}(),
		freshes: func() map[types.Key][]z3.Value {
			xs := make(map[types.Key][]z3.Value, len(bank.freshes))
			for k, v := range bank.freshes {
				xs[k] = slices.Clone(v)
			}

			return xs
		}(),

		segments: maps.Clone(bank.segments),
		fields: func() map[types.Key]map[FieldName]z3.Array {
			xs := make(map[types.Key]map[FieldName]z3.Array, len(bank.fields))
			for k, v := range bank.fields {
				xs[k] = maps.Clone(v)
			}

			return xs
		}(),
		isLazy:     maps.Clone(bank.isLazy),
		isExternal: maps.Clone(bank.isExternal),

		entrySegments: bank.entrySegments,
		entryFields:   bank.entryFields,

		typs: maps.Clone(bank.typs),
		keys: func() typeutil.Map {
			clone := typeutil.Map{}

			bank.keys.Iterate(func(typ gotypes.Type, key any) {
				clone.Set(typ, key)
			})

			return clone
		}(),

		pc: bank.pc,
	}
}

func (bank *Bank) Register(typ gotypes.Type) error {
	if key := bank.keys.At(typ); key != nil {
		return nil
	}

	key, err := types.ToKey(typ)
	if err != nil {
		return err
	}

	bank.keys.Set(typ, key)
	bank.typs[key] = typ

	return bank.register(typ, key)
}

func (bank *Bank) Allocate(typ gotypes.Type) (z3.Value, error) {
	key, err := bank.typeKey(typ)
	if err != nil {
		return nil, err
	}

	return bank.allocate(typ, key)
}

func (bank *Bank) AssumeExternal(ptr z3.Value) error {
	return bank.assumeExternal(ptr, true)
}

func (bank *Bank) Nil(key types.Key) (z3.Value, error) {
	null, ok := bank.nils[key]
	if !ok {
		return nil, fmt.Errorf("nil: %w %s", ErrNoNilForType, key)
	}

	return null, nil
}

func (bank *Bank) Load(ptr z3.Value) (Forks, error) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return nil, err
	}

	typ, found := bank.typs[key]
	if !found {
		return nil, fmt.Errorf("load: %w %s", ErrNoTypeFor, key)
	}

	bank.assumeNonNil(ptr, key)

	forks, err := bank.split(ptr, key)
	if err != nil {
		return nil, err
	}

	return forks.load(typ, key, ptr)
}

func (bank *Bank) Store(ptr, val z3.Value) (Forks, error) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return nil, err
	}

	typ, found := bank.typs[key]
	if !found {
		return nil, fmt.Errorf("store: %w %s", ErrNoTypeFor, key)
	}

	bank.assumeNonNil(ptr, key)

	forks, err := bank.split(ptr, key)
	if err != nil {
		return nil, err
	}

	return forks.store(typ, key, ptr, val)
}

func (bank *Bank) FieldAddr(ptr z3.Value, field FieldName) (Forks, error) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return nil, err
	}

	bank.assumeNonNil(ptr, key)

	forks, err := bank.split(ptr, key)
	if err != nil {
		return nil, err
	}

	return forks.fieldAddr(ptr, key, field)
}

func (bank *Bank) EntrySegment(key types.Key) (z3.Array, bool) {
	arr, found := bank.entrySegments[key]

	return arr, found
}

func (bank *Bank) EntryField(key types.Key, field FieldName) (z3.Array, bool) {
	fields, found := bank.entryFields[key]
	if !found {
		return z3.Array{}, false
	}

	arr, hasField := fields[field]

	return arr, hasField
}

func (fork Fork) load(typ gotypes.Type, key types.Key, ptr z3.Value) (Forks, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic, *gotypes.Pointer:
		arr, found := fork.Memory.segments[key]
		if !found {
			return nil, fmt.Errorf("load: %w %s", ErrNoSegmentFor, key)
		}

		fork.Value = arr.Select(ptr)

		return Forks{fork}, nil
	case *gotypes.Struct:
		return fork.loadStruct(typ, key, ptr)
	case *gotypes.Named:
		return fork.load(typ.Underlying(), key, ptr)
	default:
		return nil, fmt.Errorf("load: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (forks Forks) load(typ gotypes.Type, key types.Key, ptr z3.Value) (Forks, error) {
	loaded := make(Forks, 0, len(forks))

	for _, fork := range forks {
		xs, err := fork.load(typ, key, ptr)
		if err != nil {
			return nil, err
		}

		loaded = append(loaded, xs...)
	}

	return loaded, nil
}

func (fork Fork) store(typ gotypes.Type, key types.Key, ptr, val z3.Value) (Forks, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic, *gotypes.Pointer:
		arr, found := fork.Memory.segments[key]
		if !found {
			return nil, fmt.Errorf("store: %w %s", ErrNoSegmentFor, key)
		}

		fork.Memory.segments[key] = arr.Store(ptr, val)

		return Forks{fork}, nil
	case *gotypes.Struct:
		return fork.storeStruct(typ, ptr, val)
	case *gotypes.Named:
		return fork.store(typ.Underlying(), key, ptr, val)
	default:
		return nil, fmt.Errorf("store: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (forks Forks) store(typ gotypes.Type, key types.Key, ptr, val z3.Value) (Forks, error) {
	stored := make(Forks, 0, len(forks))

	for _, fork := range forks {
		xs, err := fork.store(typ, key, ptr, val)
		if err != nil {
			return nil, err
		}

		stored = append(stored, xs...)
	}

	return stored, nil
}

func (fork Fork) fieldAddr(ptr z3.Value, key types.Key, field FieldName) (Fork, error) {
	addr, err := fork.Memory.fieldAddr(ptr, key, field)
	if err != nil {
		return Fork{}, err
	}

	fork.Value = addr

	return fork, nil
}

func (forks Forks) fieldAddr(ptr z3.Value, key types.Key, field FieldName) (Forks, error) {
	for idx := range forks {
		addr, err := forks[idx].fieldAddr(ptr, key, field)
		if err != nil {
			return nil, err
		}

		forks[idx] = addr
	}

	return forks, nil
}

func (bank *Bank) fieldAddr(ptr z3.Value, key types.Key, field FieldName) (z3.Value, error) {
	fields, found := bank.fields[key]
	if !found {
		return nil, fmt.Errorf("fieldaddr: %w %s", ErrNoFieldsFor, key)
	}

	arr, hasField := fields[field]
	if !hasField {
		return nil, fmt.Errorf("fieldaddr: %w %s field %s", ErrNoArrayFor, key, field)
	}

	return arr.Select(ptr), nil
}

func (bank *Bank) register(typ gotypes.Type, key types.Key) error {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.registerBasic(typ, key)
	case *gotypes.Pointer:
		return bank.registerPointer(typ, key)
	case *gotypes.Struct:
		return bank.registerStruct(typ, key)
	case *gotypes.Named:
		return bank.registerNamed(typ, key)
	default:
		return fmt.Errorf("register: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (bank *Bank) allocate(typ gotypes.Type, key types.Key) (z3.Value, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.allocateBasic(typ, key)
	case *gotypes.Pointer:
		return bank.allocatePointer(typ, key)
	case *gotypes.Struct:
		return bank.allocateStruct(typ, key)
	case *gotypes.Named:
		return bank.allocateNamed(typ, key)
	default:
		return nil, fmt.Errorf("allocate: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (bank *Bank) allocateLazy(typ gotypes.Type, key types.Key) (z3.Value, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.allocateLazyBasic(typ, key)
	case *gotypes.Pointer:
		return bank.allocateLazyPointer(typ, key)
	case *gotypes.Struct:
		return bank.allocateLazyStruct(typ, key)
	case *gotypes.Named:
		return bank.allocateLazyNamed(typ, key)
	default:
		return nil, fmt.Errorf("allocate lazy: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (bank *Bank) deriveExternal(typ gotypes.Type, ptr z3.Value, key types.Key) error {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.deriveExternalBasic(typ, ptr, key)
	case *gotypes.Pointer:
		return bank.deriveExternalPointer(typ, ptr, key)
	case *gotypes.Struct:
		return bank.deriveExternalStruct(typ, ptr, key)
	case *gotypes.Named:
		return bank.deriveExternalNamed(typ, ptr, key)
	default:
		return fmt.Errorf("derive external: %w %s", ErrUnsupportedGoType, typ)
	}
}

func (bank *Bank) typeKey(typ gotypes.Type) (types.Key, error) {
	erased := bank.keys.At(typ)
	if erased == nil {
		return "", fmt.Errorf("key: %w %s", ErrUnregisteredType, typ)
	}

	key, ok := erased.(types.Key)
	if !ok {
		return "", fmt.Errorf("key: %w %s", ErrUnexpectedTypeKey, typ)
	}

	return key, nil
}
