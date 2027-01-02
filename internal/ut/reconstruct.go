package ut

import (
	"errors"
	"fmt"
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/memory"
	"github.com/vityaman-edu/gosvm/internal/types"
)

var (
	errUnsupportedType  = errors.New("unsupported go type")
	errUnsupportedValue = errors.New("unsupported model value")
	errSharedCell       = errors.New("cell is shared between locations")
	errValueCycle       = errors.New("value cycle")
)

type location struct {
	name string
	addr uint64
}

type reconstructor struct {
	model    *z3.Model
	bank     *memory.Bank
	vars     map[uint64]string
	slots    map[uint64]string
	counts   map[string]int
	visiting map[uint64]bool
	setup    []string
}

func newReconstructor(model *z3.Model, bank *memory.Bank) *reconstructor {
	return &reconstructor{
		model:    model,
		bank:     bank,
		setup:    []string{},
		vars:     make(map[uint64]string),
		slots:    make(map[uint64]string),
		counts:   make(map[string]int),
		visiting: make(map[uint64]bool),
	}
}

func (r *reconstructor) Value(typ gotypes.Type, value z3.Value) (string, error) {
	switch typ.Underlying().(type) {
	case *gotypes.Basic:
		return goLiteral(r.eval(value)), nil

	case *gotypes.Pointer:
		return r.pointer(typ, value)

	case *gotypes.Struct:
		return r.structValue(typ, value)

	default:
		return "", fmt.Errorf("%w: %s", errUnsupportedType, typ)
	}
}

func (r *reconstructor) structValue(typ gotypes.Type, value z3.Value) (string, error) {
	return r.structure(typ, value)
}

func (r *reconstructor) pointer(typ gotypes.Type, value z3.Value) (string, error) {
	pointer, ok := typ.Underlying().(*gotypes.Pointer)
	if !ok {
		return "", fmt.Errorf("%w: %s", errUnsupportedType, typ)
	}

	elem := pointer.Elem()

	key, err := types.ToKey(elem)
	if err != nil {
		return "", err
	}

	null, err := r.bank.Nil(key)
	if err != nil {
		return "", err
	}

	isNull, err := r.same(value, null)
	if err != nil {
		return "", err
	}

	if isNull {
		return "nil", nil
	}

	if _, ok := elem.Underlying().(*gotypes.Struct); ok {
		return r.structPointer(elem, value)
	}

	return r.cellPointer(elem, value)
}

func (r *reconstructor) structPointer(elem gotypes.Type, value z3.Value) (string, error) {
	expr, err := r.structure(elem, value)
	if err != nil {
		return "", err
	}

	return "&" + expr, nil
}

func (r *reconstructor) cellPointer(elem gotypes.Type, value z3.Value) (string, error) {
	expr, err := r.cell(elem, value)
	if err != nil {
		return "", err
	}

	return "&" + expr, nil
}

func (r *reconstructor) cell(typ gotypes.Type, value z3.Value) (string, error) {
	loc, err := r.known(value)
	if err != nil {
		return "", err
	}

	if loc.name != "" {
		return loc.name, nil
	}

	if r.visiting[loc.addr] {
		return "", errValueCycle
	}

	untouched, err := r.untouched(value)
	if err != nil {
		return "", err
	}

	if untouched {
		return r.zero(typ, loc.addr), nil
	}

	content, err := r.content(typ, value)
	if err != nil {
		return "", err
	}

	err = r.claim(loc.addr, typeName(typ))
	if err != nil {
		return "", err
	}

	return r.typedCell(typ, loc.addr, content)
}

func (r *reconstructor) typedCell(
	typ gotypes.Type,
	addr uint64,
	content z3.Value,
) (string, error) {
	switch typ.Underlying().(type) {
	case *gotypes.Basic:
		return r.basicCell(typ, addr, content)

	case *gotypes.Pointer:
		return r.pointerCell(typ, addr, content)

	default:
		return "", fmt.Errorf("%w: %s", errUnsupportedType, typ)
	}
}

func (r *reconstructor) basicCell(
	typ gotypes.Type,
	addr uint64,
	content z3.Value,
) (string, error) {
	name := r.fresh(typ)

	r.vars[addr] = name

	r.emitf("var %s %s = %s", name, goType(typ), goLiteral(r.eval(content)))

	return name, nil
}

func (r *reconstructor) pointerCell(
	typ gotypes.Type,
	addr uint64,
	content z3.Value,
) (string, error) {
	r.visiting[addr] = true

	expr, err := r.pointer(typ, content)

	delete(r.visiting, addr)

	if err != nil {
		return "", err
	}

	name := r.fresh(typ)

	r.vars[addr] = name

	r.emitf("var %s %s = %s", name, goType(typ), expr)

	return name, nil
}

func (r *reconstructor) structure(typ gotypes.Type, value z3.Value) (string, error) {
	loc, err := r.known(value)
	if err != nil {
		return "", err
	}

	if loc.name != "" {
		return loc.name, nil
	}

	untouched, err := r.untouched(value)
	if err != nil {
		return "", err
	}

	if untouched {
		return r.zero(typ, loc.addr), nil
	}

	key, err := types.ToKey(typ)
	if err != nil {
		return "", err
	}

	name := r.fresh(typ)

	r.vars[loc.addr] = name

	r.emitf("var %s %s", name, goType(typ))

	err = r.structFields(typ, key, name, value)
	if err != nil {
		return "", err
	}

	return name, nil
}

func (r *reconstructor) structFields(
	typ gotypes.Type,
	key types.Key,
	name string,
	value z3.Value,
) error {
	structure, ok := typ.Underlying().(*gotypes.Struct)
	if !ok {
		return fmt.Errorf("%w: %s", errUnsupportedType, typ)
	}

	for field := range structure.Fields() {
		err := r.field(key, name, field, value)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *reconstructor) field(
	key types.Key,
	name string,
	field *gotypes.Var,
	value z3.Value,
) error {
	fieldKey, err := types.ToKey(field.Type())
	if err != nil {
		return err
	}

	fields, ok := r.bank.EntryField(key, memory.FieldName(field.Name()))
	if !ok {
		return fmt.Errorf("%w: no field %s in %s", errUnsupportedType, field.Name(), key)
	}

	cellAddr, err := r.id(fields.Select(value))
	if err != nil {
		return err
	}

	err = r.claim(cellAddr, name+"."+field.Name())
	if err != nil {
		return err
	}

	content, err := r.segment(fieldKey, fields.Select(value))
	if err != nil {
		return err
	}

	expr, err := r.Value(field.Type(), content)
	if err != nil {
		return err
	}

	r.emitf("%s.%s = %s", name, field.Name(), expr)

	return nil
}

func (r *reconstructor) content(typ gotypes.Type, value z3.Value) (z3.Value, error) {
	key, err := types.ToKey(typ)
	if err != nil {
		return nil, err
	}

	return r.segment(key, value)
}

func (r *reconstructor) segment(key types.Key, value z3.Value) (z3.Value, error) {
	arr, ok := r.bank.EntrySegment(key)
	if !ok {
		return nil, fmt.Errorf("%w: no segment for %s", errUnsupportedType, key)
	}

	return arr.Select(value), nil
}

func (r *reconstructor) zero(typ gotypes.Type, addr uint64) string {
	name := r.fresh(typ)

	r.vars[addr] = name

	r.emitf("var %s %s", name, goType(typ))

	return name
}

func (r *reconstructor) known(value z3.Value) (location, error) {
	addr, err := r.id(value)
	if err != nil {
		return location{}, err
	}

	return location{addr: addr, name: r.vars[addr]}, nil
}

func (r *reconstructor) untouched(value z3.Value) (bool, error) {
	state, err := r.bank.Entry(value, r.model)
	if err != nil {
		return false, err
	}

	return state == memory.EntryUntouched, nil
}

func (r *reconstructor) claim(addr uint64, slot string) error {
	if owner, ok := r.slots[addr]; ok && owner != slot {
		return fmt.Errorf("%w: %s and %s", errSharedCell, owner, slot)
	}

	r.slots[addr] = slot

	return nil
}

func (r *reconstructor) same(lhs, rhs z3.Value) (bool, error) {
	lhsAddr, err := r.id(lhs)
	if err != nil {
		return false, err
	}

	rhsAddr, err := r.id(rhs)
	if err != nil {
		return false, err
	}

	return lhsAddr == rhsAddr, nil
}

func (r *reconstructor) id(value z3.Value) (uint64, error) {
	evaled := r.eval(value)
	if evaled == nil {
		return 0, fmt.Errorf("%w: %s", errUnsupportedValue, value)
	}

	return evaled.AsAST().ID(), nil
}

func (r *reconstructor) eval(value z3.Value) z3.Value {
	return r.model.Eval(value, true /*completion*/)
}

func (r *reconstructor) fresh(typ gotypes.Type) string {
	base := typeName(typ)

	count := r.counts[base]
	r.counts[base] = count + 1

	return fmt.Sprintf("%s_%d", base, count)
}

func (r *reconstructor) emitf(format string, args ...any) {
	r.setup = append(r.setup, fmt.Sprintf(format, args...))
}

func goType(typ gotypes.Type) string {
	return gotypes.TypeString(typ, func(*gotypes.Package) string { return "" })
}

func typeName(typ gotypes.Type) string {
	switch typ := typ.(type) {
	case *gotypes.Basic:
		return typ.Name()
	case *gotypes.Pointer:
		return "ptr_" + typeName(typ.Elem())
	case *gotypes.Named:
		return typ.Obj().Name()
	case *gotypes.Struct:
		return "struct"
	default:
		return typ.String()
	}
}
