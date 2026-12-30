package memory

import (
	"fmt"
	gotypes "go/types"
	"maps"
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
	"golang.org/x/tools/go/types/typeutil"
)

// TODO(vityaman): Struct value copy
// TODO(vityaman): add constraint when store or load != nil
type Bank struct {
	z3 *types.Z3

	keys typeutil.Map // types.Key
	typs map[types.Key]gotypes.Type

	nils    map[types.Key]z3.Value
	freshes map[types.Key][]z3.Value

	segments map[types.Key]z3.Array // array : ptr_<key> -> <key>

	fields map[types.Key]map[FieldName]z3.Array // array : ptr_<key> -> ptr_<field_key>
}

func New(solver *types.Z3) *Bank {
	return &Bank{
		z3:       solver,
		keys:     typeutil.Map{},
		typs:     make(map[types.Key]gotypes.Type),
		freshes:  make(map[types.Key][]z3.Value),
		nils:     make(map[types.Key]z3.Value),
		segments: make(map[types.Key]z3.Array),
		fields:   make(map[types.Key]map[FieldName]z3.Array),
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
		nils:     maps.Clone(bank.nils),
		segments: maps.Clone(bank.segments),
		fields: func() map[types.Key]map[FieldName]z3.Array {
			xs := make(map[types.Key]map[FieldName]z3.Array, len(bank.fields))
			for k, v := range bank.fields {
				xs[k] = maps.Clone(v)
			}
			return xs
		}(),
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
		return nil, fmt.Errorf("nil: no nil for type %s", typ)
	}

	return null, nil
}

func (bank *Bank) Load(ptr z3.Value) (z3.Value, error) {
	// TODO: assume ptr not null

	key, err := ptrKey(ptr)
	if err != nil {
		return nil, err
	}

	typ, ok := bank.typs[key]
	if !ok {
		return nil, fmt.Errorf("load: no type for %s", key)
	}

	if typ, ok := typ.Underlying().(*gotypes.Struct); ok {
		return bank.cloneStruct(typ, key, ptr)
	}

	arr, ok := bank.segments[key]
	if !ok {
		return nil, fmt.Errorf("load: no segment for %s", key)
	}

	return arr.Select(ptr), nil
}

func (bank *Bank) Store(ptr, val z3.Value) error {
	// TODO: assume ptr not null

	key, err := ptrKey(ptr)
	if err != nil {
		return err
	}

	typ, ok := bank.typs[key]
	if !ok {
		return fmt.Errorf("store: no type for %s", key)
	}

	if typ, ok := typ.Underlying().(*gotypes.Struct); ok {
		return bank.assignStruct(typ, ptr, val)
	}

	arr, ok := bank.segments[key]
	if !ok {
		return fmt.Errorf("store: no segment for %s", key)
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

	fields, ok := bank.fields[key]
	if !ok {
		return nil, fmt.Errorf("fieladdr: no fields for %s", key)
	}

	arr, ok := fields[field]
	if !ok {
		return nil, fmt.Errorf("fieladdr: no arr for %s field %s", key, field)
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
		return fmt.Errorf("register: unsupported go type %s", typ)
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
		return nil, fmt.Errorf("allocate: unsupported go type %s", typ)
	}
}

func (bank *Bank) undefined(typ gotypes.Type, key types.Key) (z3.Value, error) {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return bank.undefinedBasic(typ, key)
	case *gotypes.Pointer:
		return bank.undefinedPointer(typ, key)
	case *gotypes.Struct:
		return nil, fmt.Errorf("undefined: undefined for struct is undefined %s", typ)
	case *gotypes.Named:
		return bank.undefinedNamed(typ, key)
	default:
		return nil, fmt.Errorf("undefined: unsupported go type %s", typ)
	}
}

func (bank *Bank) typeKey(typ gotypes.Type) (types.Key, error) {
	erased := bank.keys.At(typ)
	if erased == nil {
		return "", fmt.Errorf("key: unregistered type %s", typ)
	}

	key, ok := erased.(types.Key)
	if !ok {
		return "", fmt.Errorf("key: unexpected type key in bank %s", typ)
	}

	return key, nil
}

func ptrKey(ptr z3.Value) (types.Key, error) {
	sort := ptr.Sort()

	if sort.Kind() != z3.KindUninterpreted {
		return "", fmt.Errorf("ptr key: expected uninterpreted, got %s", sort)
	}

	underlying, err := types.Key(sort.String()).Elem()
	if err != nil {
		return "", err
	}

	return underlying, nil
}
