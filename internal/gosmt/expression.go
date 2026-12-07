package gosmt

import (
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/gossa"
	"golang.org/x/tools/go/ssa"
)

//nolint:cyclop,gocyclo,funlen // Each SSA value type dispatches to its own handler.
func (z *Z3) TranslateValue(value ssa.Value, symbols Symbols) (z3.Value, error) {
	switch value := value.(type) {
	case *ssa.Alloc:
		return z.translateAlloc(value, symbols)
	case *ssa.BinOp:
		return z.translateBinOp(value, symbols)
	case *ssa.Builtin:
		return z.translateBuiltin(value, symbols)
	case *ssa.Call:
		return z.translateCall(value, symbols)
	case *ssa.ChangeInterface:
		return z.translateChangeInterface(value, symbols)
	case *ssa.ChangeType:
		return z.translateChangeType(value, symbols)
	case *ssa.Const:
		return z.translateConst(value, symbols)
	case *ssa.Convert:
		return z.translateConvert(value, symbols)
	case *ssa.Extract:
		return z.translateExtract(value, symbols)
	case *ssa.Field:
		return z.translateField(value, symbols)
	case *ssa.FieldAddr:
		return z.translateFieldAddr(value, symbols)
	case *ssa.FreeVar:
		return z.translateFreeVar(value, symbols)
	case *ssa.Function:
		return z.translateFunction(value, symbols)
	case *ssa.Global:
		return z.translateGlobal(value, symbols)
	case *ssa.Index:
		return z.translateIndex(value, symbols)
	case *ssa.IndexAddr:
		return z.translateIndexAddr(value, symbols)
	case *ssa.Lookup:
		return z.translateLookup(value, symbols)
	case *ssa.MakeChan:
		return z.translateMakeChan(value, symbols)
	case *ssa.MakeClosure:
		return z.translateMakeClosure(value, symbols)
	case *ssa.MakeInterface:
		return z.translateMakeInterface(value, symbols)
	case *ssa.MakeMap:
		return z.translateMakeMap(value, symbols)
	case *ssa.MakeSlice:
		return z.translateMakeSlice(value, symbols)
	case *ssa.MultiConvert:
		return z.translateMultiConvert(value, symbols)
	case *ssa.Next:
		return z.translateNext(value, symbols)
	case *ssa.Parameter:
		return z.translateParameter(value, symbols)
	case *ssa.Phi:
		return z.translatePhi(value, symbols)
	case *ssa.Range:
		return z.translateRange(value, symbols)
	case *ssa.Select:
		return z.translateSelect(value, symbols)
	case *ssa.Slice:
		return z.translateSlice(value, symbols)
	case *ssa.SliceToArrayPointer:
		return z.translateSliceToArrayPointer(value, symbols)
	case *ssa.TypeAssert:
		return z.translateTypeAssert(value, symbols)
	case *ssa.UnOp:
		return z.translateUnOp(value, symbols)
	default:
		return nil, gossa.ErrorVf("unsupported SSA value type %T", value)
	}
}

func (z *Z3) translateAlloc(v *ssa.Alloc, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Alloc is not supported", v)
}

func (z *Z3) translateBinOp(operation *ssa.BinOp, symbols Symbols) (z3.Value, error) {
	lhs, err := z.TranslateValue(operation.X, symbols)
	if err != nil {
		return nil, err
	}

	rhs, err := z.TranslateValue(operation.Y, symbols)
	if err != nil {
		return nil, err
	}

	var result z3.Value

	switch operation.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		result, err = applyIntArithmetic(operation, lhs, rhs)
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		result, err = applyComparison(operation, lhs, rhs)
	case token.AND, token.OR:
		result, err = applyBoolBinOp(operation, lhs, rhs)
	case token.XOR, token.SHL, token.SHR, token.AND_NOT:
		return nil, gossa.ErrorVf("BinOp %s is not supported", operation, operation.Op)
	default:
		return nil, gossa.ErrorVf("unknown BinOp %s", operation, operation.Op)
	}

	if err != nil {
		return nil, err
	}

	return result, nil
}

type intOperands struct {
	lhs, rhs z3.Int
}

func checkedIntOperands(operation *ssa.BinOp, lhs, rhs z3.Value) (intOperands, error) {
	intLHS, lhsOK := lhs.(z3.Int)
	intRHS, rhsOK := rhs.(z3.Int)

	if !lhsOK || !rhsOK {
		return intOperands{}, gossa.ErrorVf(
			"BinOp %s expects integer operands, got %T and %T", operation, operation.Op, lhs, rhs,
		)
	}

	return intOperands{lhs: intLHS, rhs: intRHS}, nil
}

func applyIntArithmetic(operation *ssa.BinOp, lhs, rhs z3.Value) (z3.Int, error) {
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
	case token.QUO:
		return operands.lhs.Div(operands.rhs), nil
	case token.REM:
		return operands.lhs.Mod(operands.rhs), nil
	default:
		panic("unexpected integer arithmetic operator")
	}
}

func applyComparison(operation *ssa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
	if operation.Op == token.EQL || operation.Op == token.NEQ {
		if _, ok := lhs.(z3.Bool); ok {
			return applyBoolBinOp(operation, lhs, rhs)
		}
	}

	return applyIntComparison(operation, lhs, rhs)
}

func applyIntComparison(operation *ssa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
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

func applyBoolBinOp(operation *ssa.BinOp, lhs, rhs z3.Value) (z3.Bool, error) {
	boolLHS, lhsOK := lhs.(z3.Bool)
	boolRHS, rhsOK := rhs.(z3.Bool)

	if !lhsOK || !rhsOK {
		return z3.Bool{}, gossa.ErrorVf(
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

func (z *Z3) translateBuiltin(v *ssa.Builtin, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Builtin is not supported", v)
}

func (z *Z3) translateCall(v *ssa.Call, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols[v]; ok {
		return cached, nil
	}

	return nil, gossa.Errorf("Call is unresolved", v.Pos())
}

func (z *Z3) translateChangeInterface(v *ssa.ChangeInterface, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("ChangeInterface is not supported", v)
}

func (z *Z3) translateChangeType(v *ssa.ChangeType, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("ChangeType is not supported", v)
}

func (z *Z3) translateConst(literal *ssa.Const, _ Symbols) (z3.Value, error) {
	switch literal.Value.Kind() {
	case constant.Unknown:
		return nil, gossa.ErrorVf("unknown constant kind", literal)

	case constant.Bool:
		x := constant.BoolVal(literal.Value)

		return z.ctx.FromBool(x), nil

	case constant.String:
		return nil, gossa.ErrorVf("String constant is not supported", literal)

	case constant.Int:
		x, ok := constant.Int64Val(literal.Value)
		if !ok {
			return nil, gossa.ErrorVf("Too large Int constant", literal)
		}

		return z.ctx.FromInt(x, z.ctx.IntSort()), nil

	case constant.Float:
		return nil, gossa.ErrorVf("Float constant is not supported", literal)

	case constant.Complex:
		return nil, gossa.ErrorVf("Complex constant is not supported", literal)

	default:
		return nil, gossa.ErrorVf("unsupported constant kind %d", literal, literal.Value.Kind())
	}
}

func (z *Z3) translateConvert(v *ssa.Convert, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Convert is not supported", v)
}

func (z *Z3) translateExtract(v *ssa.Extract, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Extract is not supported", v)
}

func (z *Z3) translateField(v *ssa.Field, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Field is not supported", v)
}

func (z *Z3) translateFieldAddr(v *ssa.FieldAddr, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("FieldAddr is not supported", v)
}

func (z *Z3) translateFreeVar(v *ssa.FreeVar, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("FreeVar is not supported", v)
}

func (z *Z3) translateFunction(v *ssa.Function, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Function is not supported", v)
}

func (z *Z3) translateGlobal(v *ssa.Global, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Global %s is not supported", v, v.Name())
}

func (z *Z3) translateIndex(v *ssa.Index, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Index is not supported", v)
}

func (z *Z3) translateIndexAddr(v *ssa.IndexAddr, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("IndexAddr is not supported", v)
}

func (z *Z3) translateLookup(v *ssa.Lookup, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Lookup is not supported", v)
}

func (z *Z3) translateMakeChan(v *ssa.MakeChan, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MakeChan is not supported", v)
}

func (z *Z3) translateMakeClosure(v *ssa.MakeClosure, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MakeClosure is not supported", v)
}

func (z *Z3) translateMakeInterface(v *ssa.MakeInterface, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MakeInterface is not supported", v)
}

func (z *Z3) translateMakeMap(v *ssa.MakeMap, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MakeMap is not supported", v)
}

func (z *Z3) translateMakeSlice(v *ssa.MakeSlice, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MakeSlice is not supported", v)
}

func (z *Z3) translateMultiConvert(v *ssa.MultiConvert, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("MultiConvert is not supported", v)
}

func (z *Z3) translateNext(v *ssa.Next, _ Symbols) (z3.Value, error) {
	return nil, gossa.ErrorVf("Next is not supported", v)
}

func (z *Z3) translateParameter(parameter *ssa.Parameter, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols[parameter]; ok {
		return cached, nil
	}

	basic, ok := parameter.Type().Underlying().(*types.Basic)
	if !ok {
		return nil, gossa.ErrorVf("Parameter type is not supported", parameter)
	}

	var sort z3.Sort

	switch basic.Kind() {
	case types.Int:
		sort = z.ctx.IntSort()
	case types.Bool:
		sort = z.ctx.BoolSort()
	default:
		return nil, gossa.ErrorVf("Parameter type is not supported", parameter)
	}

	x := z.ctx.Const(parameter.Name(), sort)
	symbols[parameter] = x

	return x, nil
}

func (z *Z3) translatePhi(v *ssa.Phi, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols[v]; ok {
		return cached, nil
	}

	return nil, gossa.Errorf("Phi is unresolved", v.Pos())
}

func (z *Z3) translateRange(v *ssa.Range, _ Symbols) (z3.Value, error) {
	return nil, gossa.Errorf("Range is not supported", v.Pos())
}

func (z *Z3) translateSelect(v *ssa.Select, _ Symbols) (z3.Value, error) {
	return nil, gossa.Errorf("Select is not supported", v.Pos())
}

func (z *Z3) translateSlice(v *ssa.Slice, _ Symbols) (z3.Value, error) {
	return nil, gossa.Errorf("Slice is not supported", v.Pos())
}

func (z *Z3) translateSliceToArrayPointer(v *ssa.SliceToArrayPointer, _ Symbols) (z3.Value, error) {
	return nil, gossa.Errorf("SliceToArrayPointer is not supported", v.Pos())
}

func (z *Z3) translateTypeAssert(v *ssa.TypeAssert, _ Symbols) (z3.Value, error) {
	return nil, gossa.Errorf("TypeAssert is not supported", v.Pos())
}

//nolint:cyclop // no way
func (z *Z3) translateUnOp(operation *ssa.UnOp, symbols Symbols) (z3.Value, error) {
	operandV := operation.X
	operandT := operandV.Type()

	operand, err := z.TranslateValue(operandV, symbols)
	if err != nil {
		return nil, err
	}

	switch operation.Op {
	case token.NOT:
		boolean, ok := operand.(z3.Bool)
		if !ok {
			return nil, gossa.Errorf("UnOp %s expects a boolean operand, got %T", operation.Pos(), operation.Op, operand)
		}

		return boolean.Not(), nil

	case token.SUB:
		integer, ok := operand.(z3.Int)
		if !ok {
			return nil, gossa.Errorf("UnOp %s expects an integer operand, got %T", operation.Pos(), operation.Op, operand)
		}

		return integer.Neg(), nil

	case token.ARROW:
		return nil, gossa.Errorf("ARROW UnOp is not supported", operation.Pos())

	case token.MUL:
		return nil, gossa.Errorf("MUL UnOp is not supported", operation.Pos())

	case token.XOR:
		integer, ok := operand.(z3.Int)
		if !ok {
			return nil, gossa.Errorf("UnOp %s expects an integer operand, got %T", operation.Pos(), operation.Op, operand)
		}

		width := width(operandT)
		if width == 0 {
			return nil, gossa.Errorf("UnOp %s has unsupported operand type %s", operation.Pos(), operation.Op, operandT)
		}

		bits := integer.ToBV(width).Not()

		sign := sign(operandT)
		if sign == 0 {
			return nil, gossa.Errorf("UnOp %s has unsupported operand type %s", operation.Pos(), operation.Op, operandT)
		}

		if sign < 0 {
			return bits.SToInt(), nil
		}

		return bits.UToInt(), nil

	default:
		return nil, gossa.Errorf("unknown UnOp %s", operation.Pos(), operation.Op)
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
