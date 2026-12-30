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

// TODO(vityaman): add constraint when store or load != nil
type Bank struct {
	z3 *types.Z3

	typs map[types.Key]gotypes.Type

	nils    map[types.Key]z3.Value
	freshes map[types.Key][]z3.Value

	segments      map[types.Key]z3.Array // array : ptr_<key> -> <key>
	entrySegments map[types.Key]z3.Array

	fields      map[types.Key]map[FieldName]z3.Array // array : ptr_<key> -> ptr_<field_key>
	entryFields map[types.Key]map[FieldName]z3.Array

	keys typeutil.Map // types.Key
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
)

func New(solver *types.Z3) *Bank {
	return &Bank{
		z3:            solver,
		keys:          typeutil.Map{},
		typs:          make(map[types.Key]gotypes.Type),
		freshes:       make(map[types.Key][]z3.Value),
		nils:          make(map[types.Key]z3.Value),
		segments:      make(map[types.Key]z3.Array),
		entrySegments: make(map[types.Key]z3.Array),
		fields:        make(map[types.Key]map[FieldName]z3.Array),
		entryFields:   make(map[types.Key]map[FieldName]z3.Array),
	}
}

func (bank *Bank) Clone() *Bank {
	return &Bank{
		z3: bank.z3,
		keys: func() typeutil.Map {
			clone := typeutil.Map{}

			bank.keys.Iterate(func(typ gotypes.Type, key any) {
				clone.Set(typ, key)
			})

			return clone
		}(),
		typs: maps.Clone(bank.typs),
		freshes: func() map[types.Key][]z3.Value {
			xs := make(map[types.Key][]z3.Value, len(bank.freshes))
			for k, v := range bank.freshes {
				xs[k] = slices.Clone(v)
			}

			return xs
		}(),
		nils:          maps.Clone(bank.nils),
		segments:      maps.Clone(bank.segments),
		entrySegments: bank.entrySegments,
		fields: func() map[types.Key]map[FieldName]z3.Array {
			xs := make(map[types.Key]map[FieldName]z3.Array, len(bank.fields))
			for k, v := range bank.fields {
				xs[k] = maps.Clone(v)
			}

			return xs
		}(),
		entryFields: bank.entryFields,
	}
}

func (bank *Bank) Condition() z3.Bool {
	v := bank.z3.Bool(true)
	for _, distincts := range bank.freshes {
		v = v.And(bank.z3.Ctx.Distinct(distincts...))
	}

	return v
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

func (bank *Bank) Nil(typ gotypes.Type) (z3.Value, error) {
	key, err := bank.typeKey(typ)
	if err != nil {
		return nil, err
	}

	null, ok := bank.nils[key]
	if !ok {
		return nil, fmt.Errorf("nil: %w %s", ErrNoNilForType, typ)
	}

	return null, nil
}

func (bank *Bank) Load(ptr z3.Value) (z3.Value, error) {
	// TODO: assume ptr not null
	key, err := ptrKey(ptr)
	if err != nil {
		return nil, err
	}

	typ, found := bank.typs[key]
	if !found {
		return nil, fmt.Errorf("load: %w %s", ErrNoTypeFor, key)
	}

	if structTyp, isStruct := typ.Underlying().(*gotypes.Struct); isStruct {
		return bank.cloneStruct(structTyp, key, ptr)
	}

	arr, found := bank.segments[key]
	if !found {
		return nil, fmt.Errorf("load: %w %s", ErrNoSegmentFor, key)
	}

	return arr.Select(ptr), nil
}

func (bank *Bank) Store(ptr, val z3.Value) error {
	// TODO: assume ptr not null
	key, err := ptrKey(ptr)
	if err != nil {
		return err
	}

	typ, found := bank.typs[key]
	if !found {
		return fmt.Errorf("store: %w %s", ErrNoTypeFor, key)
	}

	if structTyp, isStruct := typ.Underlying().(*gotypes.Struct); isStruct {
		return bank.assignStruct(structTyp, ptr, val)
	}

	arr, found := bank.segments[key]
	if !found {
		return fmt.Errorf("store: %w %s", ErrNoSegmentFor, key)
	}

	arr = arr.Store(ptr, val)

	bank.segments[key] = arr

	return nil
}

func (bank *Bank) FieldAddr(ptr z3.Value, field FieldName) (z3.Value, error) {
	// TODO: assume ptr not null
	key, err := ptrKey(ptr)
	if err != nil {
		return nil, err
	}

	fields, found := bank.fields[key]
	if !found {
		return nil, fmt.Errorf("fieladdr: %w %s", ErrNoFieldsFor, key)
	}

	arr, hasField := fields[field]
	if !hasField {
		return nil, fmt.Errorf("fieladdr: %w %s field %s", ErrNoArrayFor, key, field)
	}

	return arr.Select(ptr), nil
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

func (bank *Bank) zero(typ gotypes.Type, key types.Key) (z3.Value, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.zeroBasic(typ)
	case *gotypes.Pointer:
		return bank.zeroPointer(typ, key)
	case *gotypes.Struct:
		return nil, fmt.Errorf("undefined: %w %s", ErrUndefinedForStruct, typ)
	case *gotypes.Named:
		return bank.zeroNamed(typ, key)
	default:
		return nil, fmt.Errorf("undefined: %w %s", ErrUnsupportedGoType, typ)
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

func ptrKey(ptr z3.Value) (types.Key, error) {
	return types.KeyPtr(ptr.Sort())
}
