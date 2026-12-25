package smt

import (
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

//nolint:cyclop,gocyclo,funlen // Each SSA value type dispatches to its own handler.
func (z *Z3) TranslateValue(value gossa.Value, symbols Symbols) (z3.Value, error) {
	switch value := value.(type) {
	case *gossa.Alloc:
		return z.translateAlloc(value, symbols)
	case *gossa.BinOp:
		return z.translateBinOp(value, symbols)
	case *gossa.Builtin:
		return z.translateBuiltin(value, symbols)
	case *gossa.Call:
		return z.translateCall(value, symbols)
	case *gossa.ChangeInterface:
		return z.translateChangeInterface(value, symbols)
	case *gossa.ChangeType:
		return z.translateChangeType(value, symbols)
	case *gossa.Const:
		return z.translateConst(value, symbols)
	case *gossa.Convert:
		return z.translateConvert(value, symbols)
	case *gossa.Extract:
		return z.translateExtract(value, symbols)
	case *gossa.Field:
		return z.translateField(value, symbols)
	case *gossa.FieldAddr:
		return z.translateFieldAddr(value, symbols)
	case *gossa.FreeVar:
		return z.translateFreeVar(value, symbols)
	case *gossa.Function:
		return z.translateFunction(value, symbols)
	case *gossa.Global:
		return z.translateGlobal(value, symbols)
	case *gossa.Index:
		return z.translateIndex(value, symbols)
	case *gossa.IndexAddr:
		return z.translateIndexAddr(value, symbols)
	case *gossa.Lookup:
		return z.translateLookup(value, symbols)
	case *gossa.MakeChan:
		return z.translateMakeChan(value, symbols)
	case *gossa.MakeClosure:
		return z.translateMakeClosure(value, symbols)
	case *gossa.MakeInterface:
		return z.translateMakeInterface(value, symbols)
	case *gossa.MakeMap:
		return z.translateMakeMap(value, symbols)
	case *gossa.MakeSlice:
		return z.translateMakeSlice(value, symbols)
	case *gossa.MultiConvert:
		return z.translateMultiConvert(value, symbols)
	case *gossa.Next:
		return z.translateNext(value, symbols)
	case *gossa.Parameter:
		return z.translateParameter(value, symbols)
	case *gossa.Phi:
		return z.translatePhi(value, symbols)
	case *gossa.Range:
		return z.translateRange(value, symbols)
	case *gossa.Select:
		return z.translateSelect(value, symbols)
	case *gossa.Slice:
		return z.translateSlice(value, symbols)
	case *gossa.SliceToArrayPointer:
		return z.translateSliceToArrayPointer(value, symbols)
	case *gossa.TypeAssert:
		return z.translateTypeAssert(value, symbols)
	case *gossa.UnOp:
		return z.translateUnOp(value, symbols)
	default:
		return nil, ssa.ErrorVf("unsupported SSA value type %T", value)
	}
}

func (z *Z3) translateAlloc(v *gossa.Alloc, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Alloc is not supported", v)
}

func (z *Z3) translateBinOp(operation *gossa.BinOp, symbols Symbols) (z3.Value, error) {
	lhs, err := z.TranslateValue(operation.X, symbols)
	if err != nil {
		return nil, err
	}

	rhs, err := z.TranslateValue(operation.Y, symbols)
	if err != nil {
		return nil, err
	}

	if float, ok := lhs.(z3.Float); ok {
		return applyFloatBinOp(operation, float, rhs)
	}

	switch operation.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		return z.applyIntBinOp(operation, lhs, rhs)
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return applyComparison(operation, lhs, rhs)
	case token.AND, token.OR, token.XOR, token.SHL, token.SHR:
		if _, ok := lhs.(z3.Bool); ok {
			return applyBoolBinOp(operation, lhs, rhs)
		}

		return applyIntBitwise(operation, lhs, rhs)
	case token.AND_NOT:
		return nil, ssa.ErrorVf("BinOp %s is not supported", operation, operation.Op)
	default:
		return nil, ssa.ErrorVf("unknown BinOp %s", operation, operation.Op)
	}
}

func applyFloatBinOp(operation *gossa.BinOp, lhs z3.Float, rhs z3.Value) (z3.Value, error) {
	right, ok := rhs.(z3.Float)
	if !ok {
		return nil, ssa.ErrorVf("BinOp %s expects float operands, got %T and %T", operation, operation.Op, lhs, rhs)
	}

	switch operation.Op {
	case token.ADD:
		return lhs.Add(right), nil
	case token.SUB:
		return lhs.Sub(right), nil
	case token.MUL:
		return lhs.Mul(right), nil
	case token.QUO:
		return lhs.Div(right), nil
	default:
		return applyFloatComparison(operation, lhs, right)
	}
}

func applyFloatComparison(operation *gossa.BinOp, lhs, right z3.Float) (z3.Bool, error) {
	switch operation.Op {
	case token.EQL:
		return lhs.IEEEEq(right), nil
	case token.NEQ:
		return lhs.IEEEEq(right).Not(), nil
	case token.LSS:
		return lhs.LT(right), nil
	case token.LEQ:
		return lhs.LE(right), nil
	case token.GTR:
		return lhs.GT(right), nil
	case token.GEQ:
		return lhs.GE(right), nil
	default:
		return z3.Bool{}, ssa.ErrorVf("unsupported float BinOp %s", operation, operation.Op)
	}
}

type intOperands struct {
	lhs, rhs z3.Int
}

func checkedIntOperands(operation *gossa.BinOp, lhs, rhs z3.Value) (intOperands, error) {
	intLHS, lhsOK := lhs.(z3.Int)
	intRHS, rhsOK := rhs.(z3.Int)

	if !lhsOK || !rhsOK {
		return intOperands{}, ssa.ErrorVf(
			"BinOp %s expects integer operands, got %T and %T", operation, operation.Op, lhs, rhs,
		)
	}

	return intOperands{lhs: intLHS, rhs: intRHS}, nil
}

func (z *Z3) applyIntBinOp(operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
	operands, err := checkedIntOperands(operation, lhs, rhs)
	if err != nil {
		return z3.Int{}, err
	}

	switch operation.Op {
	case token.ADD:
		return operands.lhs.Add(operands.rhs), nil

	case token.SUB:
		return operands.lhs.Sub(operands.rhs), nil

	case token.MUL:
		return operands.lhs.Mul(operands.rhs), nil

	case token.QUO, token.REM: // https://go.dev/ref/spec#Integer_operators
		zero, ok := z.ctx.FromInt(0, z.ctx.IntSort()).(z3.Int)
		if !ok {
			return nil, ssa.ErrorVf("expected integer zero", operation)
		}

		opd := z3.Int.Div
		if operation.Op == token.REM {
			opd = z3.Int.Mod
		}

		x, y := operands.lhs, operands.rhs

		return x.LT(zero).IfThenElse(opd(x.Neg(), y).Neg(), opd(x, y)), nil

	default:
		return nil, ssa.ErrorVf("unknown Int BinOp %s", operation, operation.Op)
	}
}

func applyIntBitwise(operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
	pos := operation.Pos()

	lhsBV, err := toBV(lhs, operation.X.Type(), pos)
	if err != nil {
		return nil, err
	}

	rhsBV, err := toBV(rhs, operation.Y.Type(), pos)
	if err != nil {
		return nil, err
	}

	cast := func(v z3.Value) (z3.Value, error) {
		return fromBV(v, operation.Type(), pos)
	}

	switch operation.Op {
	case token.AND:
		return cast(lhsBV.And(rhsBV))
	case token.OR:
		return cast(lhsBV.Or(rhsBV))
	case token.XOR:
		return cast(lhsBV.Xor(rhsBV))
	case token.SHL, token.SHR:
		return shiftBV(operation, lhsBV, rhsBV)
	default:
		return nil, ssa.ErrorVf("unknown bitwise Int BinOp %s", operation, operation.Op)
	}
}

func shiftBV(binop *gossa.BinOp, value, count z3.BV) (z3.Value, error) {
	if valueW, countW := width(binop.X.Type()), width(binop.Y.Type()); countW != valueW {
		return nil, ssa.ErrorVf(
			"shift %s requires equal widths, got value width %d and count width %d",
			binop, binop.Op, valueW, countW)
	}

	switch binop.Op {
	case token.SHL:
		value = value.Lsh(count)
	case token.SHR:
		switch sign(binop.X.Type()) {
		case -1:
			value = value.SRsh(count)
		case +1:
			value = value.URsh(count)
		default:
			return nil, ssa.ErrorVf("unexpected lhs sign on %s", binop, binop.Op)
		}
	default:
		return nil, ssa.ErrorVf("unexpected shift op %s", binop, binop.Op)
	}

	return fromBV(value, binop.Type(), binop.Pos())
}

func applyComparison(operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
	if operation.Op == token.EQL || operation.Op == token.NEQ {
		if _, ok := lhs.(z3.Bool); ok {
			return applyBoolBinOp(operation, lhs, rhs)
		}
	}

	return applyIntComparison(operation, lhs, rhs)
}

func applyIntComparison(operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
	operands, err := checkedIntOperands(operation, lhs, rhs)
	if err != nil {
		return z3.Bool{}, err
	}

	switch operation.Op {
	case token.EQL:
		return operands.lhs.Eq(operands.rhs), nil
	case token.NEQ:
		return operands.lhs.NE(operands.rhs), nil
	case token.LSS:
		return operands.lhs.LT(operands.rhs), nil
	case token.LEQ:
		return operands.lhs.LE(operands.rhs), nil
	case token.GTR:
		return operands.lhs.GT(operands.rhs), nil
	case token.GEQ:
		return operands.lhs.GE(operands.rhs), nil
	default:
		panic("unexpected integer comparison operator")
	}
}

func applyBoolBinOp(operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
	boolLHS, lhsOK := lhs.(z3.Bool)
	boolRHS, rhsOK := rhs.(z3.Bool)

	if !lhsOK || !rhsOK {
		return z3.Bool{}, ssa.ErrorVf(
			"BinOp %s expects boolean operands, got %T and %T", operation, operation.Op, lhs, rhs,
		)
	}

	switch operation.Op {
	case token.AND:
		return boolLHS.And(boolRHS), nil
	case token.OR:
		return boolLHS.Or(boolRHS), nil
	case token.EQL:
		return boolLHS.Eq(boolRHS), nil
	case token.NEQ:
		return boolLHS.NE(boolRHS), nil
	default:
		panic("unexpected boolean operator")
	}
}

func (z *Z3) translateBuiltin(v *gossa.Builtin, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Builtin is not supported", v)
}

func (z *Z3) translateCall(v *gossa.Call, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(v); ok {
		return cached, nil
	}

	return nil, ssa.Errorf("Call is unresolved", v.Pos())
}

func (z *Z3) translateChangeInterface(v *gossa.ChangeInterface, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeInterface is not supported", v)
}

func (z *Z3) translateChangeType(v *gossa.ChangeType, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("ChangeType is not supported", v)
}

func (z *Z3) translateConst(literal *gossa.Const, _ Symbols) (z3.Value, error) {
	switch literal.Value.Kind() {
	case constant.Unknown:
		return nil, ssa.ErrorVf("unknown constant kind", literal)

	case constant.Bool:
		x := constant.BoolVal(literal.Value)

		return z.Bool(x), nil

	case constant.String:
		return z.Bool(false), nil // dummy

	case constant.Int:
		x, ok := constant.Int64Val(literal.Value)
		if !ok {
			return nil, ssa.ErrorVf("Too large Int constant", literal)
		}

		return z.ctx.FromInt(x, z.ctx.IntSort()), nil

	case constant.Float:
		return z.translateConstFloat(literal)

	case constant.Complex:
		return nil, ssa.ErrorVf("Complex constant is not supported", literal)

	default:
		return nil, ssa.ErrorVf("unsupported constant kind %d", literal, literal.Value.Kind())
	}
}

func (z *Z3) translateConstFloat(literal *gossa.Const) (z3.Value, error) {
	switch literal.Type().Underlying() {
	case types.Typ[types.Float32]:
		x, _ := constant.Float32Val(literal.Value)

		return z.ctx.FromFloat32(x, z.ctx.FloatSort(8, 24)), nil //nolint:mnd // IEEE 754 binary32.

	case types.Typ[types.Float64]:
		x, _ := constant.Float64Val(literal.Value)

		return z.ctx.FromFloat64(x, z.ctx.FloatSort(11, 53)), nil //nolint:mnd // IEEE 754 binary64.

	default:
		return nil, ssa.ErrorVf("unsupported float constant type %s", literal, literal.Type())
	}
}

func (z *Z3) translateConvert(v *gossa.Convert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Convert is not supported", v)
}

func (z *Z3) translateExtract(v *gossa.Extract, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Extract is not supported", v)
}

func (z *Z3) translateField(v *gossa.Field, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Field is not supported", v)
}

func (z *Z3) translateFieldAddr(v *gossa.FieldAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FieldAddr is not supported", v)
}

func (z *Z3) translateFreeVar(v *gossa.FreeVar, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("FreeVar is not supported", v)
}

func (z *Z3) translateFunction(v *gossa.Function, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Function is not supported", v)
}

func (z *Z3) translateGlobal(v *gossa.Global, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Global %s is not supported", v, v.Name())
}

func (z *Z3) translateIndex(v *gossa.Index, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Index is not supported", v)
}

func (z *Z3) translateIndexAddr(v *gossa.IndexAddr, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("IndexAddr is not supported", v)
}

func (z *Z3) translateLookup(v *gossa.Lookup, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Lookup is not supported", v)
}

func (z *Z3) translateMakeChan(v *gossa.MakeChan, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeChan is not supported", v)
}

func (z *Z3) translateMakeClosure(v *gossa.MakeClosure, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeClosure is not supported", v)
}

func (z *Z3) translateMakeInterface(v *gossa.MakeInterface, symbols Symbols) (z3.Value, error) {
	return z.TranslateValue(v.X, symbols)
}

func (z *Z3) translateMakeMap(v *gossa.MakeMap, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeMap is not supported", v)
}

func (z *Z3) translateMakeSlice(v *gossa.MakeSlice, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MakeSlice is not supported", v)
}

func (z *Z3) translateMultiConvert(v *gossa.MultiConvert, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("MultiConvert is not supported", v)
}

func (z *Z3) translateNext(v *gossa.Next, _ Symbols) (z3.Value, error) {
	return nil, ssa.ErrorVf("Next is not supported", v)
}

func (z *Z3) translateParameter(parameter *gossa.Parameter, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(parameter); ok {
		return cached, nil
	}

	basic, ok := parameter.Type().Underlying().(*types.Basic)
	if !ok {
		return nil, ssa.ErrorVf("Parameter type is not supported", parameter)
	}

	var sort z3.Sort

	switch basic.Kind() {
	case types.Float32:
		sort = z.ctx.FloatSort(8, 24) //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		sort = z.ctx.FloatSort(11, 53) //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		sort = z.ctx.IntSort()
	case types.Bool:
		sort = z.ctx.BoolSort()
	default:
		return nil, ssa.ErrorVf("Parameter type is not supported", parameter)
	}

	x := z.ctx.Const(parameter.Name(), sort)
	symbols.Set(parameter, x)

	return x, nil
}

func (z *Z3) translatePhi(v *gossa.Phi, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(v); ok {
		return cached, nil
	}

	return nil, ssa.Errorf("Phi is unresolved", v.Pos())
}

func (z *Z3) translateRange(v *gossa.Range, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Range is not supported", v.Pos())
}

func (z *Z3) translateSelect(v *gossa.Select, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Select is not supported", v.Pos())
}

func (z *Z3) translateSlice(v *gossa.Slice, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("Slice is not supported", v.Pos())
}

func (z *Z3) translateSliceToArrayPointer(v *gossa.SliceToArrayPointer, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", v.Pos())
}

func (z *Z3) translateTypeAssert(v *gossa.TypeAssert, _ Symbols) (z3.Value, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", v.Pos())
}

//nolint:cyclop // Each unary operator validates its operand.
func (z *Z3) translateUnOp(operation *gossa.UnOp, symbols Symbols) (z3.Value, error) {
	operand, err := z.TranslateValue(operation.X, symbols)
	if err != nil {
		return nil, err
	}

	switch operation.Op {
	case token.NOT:
		boolean, ok := operand.(z3.Bool)
		if !ok {
			return nil, ssa.Errorf("UnOp %s expects a boolean operand, got %T", operation.Pos(), operation.Op, operand)
		}

		return boolean.Not(), nil

	case token.SUB:
		if float, ok := operand.(z3.Float); ok {
			return float.Neg(), nil
		}

		integer, ok := operand.(z3.Int)
		if !ok {
			return nil, ssa.Errorf("UnOp %s expects a numeric operand, got %T", operation.Pos(), operation.Op, operand)
		}

		return integer.Neg(), nil

	case token.XOR:
		typ := operation.X.Type()

		bits, err := toBV(operand, typ, operation.Pos())
		if err != nil {
			return nil, err
		}

		return fromBV(bits.Not(), typ, operation.Pos())

	case token.ARROW:
		return nil, ssa.Errorf("ARROW UnOp is not supported", operation.Pos())

	case token.MUL:
		return nil, ssa.Errorf("MUL UnOp is not supported", operation.Pos())

	default:
		return nil, ssa.Errorf("unknown UnOp %s", operation.Pos(), operation.Op)
	}
}

func toBV(value z3.Value, typ types.Type, pos token.Pos) (z3.BV, error) {
	integer, ok := value.(z3.Int)
	if !ok {
		return z3.BV{}, ssa.Errorf("expected integer operand, got %T", pos, value)
	}

	n := width(typ)
	if n == 0 {
		return z3.BV{}, ssa.Errorf("unsupported integer operand type %s", pos, typ)
	}

	return integer.ToBV(n), nil
}

func fromBV(value z3.Value, typ types.Type, pos token.Pos) (z3.Value, error) {
	bits, ok := value.(z3.BV)
	if !ok {
		return nil, ssa.Errorf("expected bitvector result, got %T", pos, value)
	}

	switch sign(typ) {
	case -1:
		return bits.SToInt(), nil
	case +1:
		return bits.UToInt(), nil
	default:
		return nil, ssa.Errorf("unsupported integer result type %s", pos, typ)
	}
}

func sign(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	i := basic.Info()
	switch {
	case i&types.IsUnsigned != 0:
		return +1
	case i&types.IsInteger != 0:
		return -1
	default:
		return 0
	}
}

func width(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	switch basic.Kind() {
	case types.Int8, types.Uint8:
		return 8 //nolint:mnd // no way
	case types.Int16, types.Uint16:
		return 16 //nolint:mnd // no way
	case types.Int32, types.Uint32:
		return 32 //nolint:mnd // no way
	case types.Int64, types.Uint64:
		return 64 //nolint:mnd // no way
	case types.Int, types.Uint, types.Uintptr:
		return strconv.IntSize
	default:
		return 0
	}
}
