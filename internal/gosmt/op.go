package gosmt

import (
	"go/constant"
	"go/token"
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func translatePhi(_ *smt.Z3, v *gossa.Phi, symbols Symbols) (z3.Value, error) {
	if cached, ok := symbols.Get(v); ok {
		return cached, nil
	}

	return nil, ssa.Errorf("Phi is unresolved", v.Pos())
}

func translateBinOp(solver *smt.Z3, operation *gossa.BinOp, symbols Symbols) (z3.Value, error) {
	lhs, err := TranslateValue(solver, operation.X, symbols)
	if err != nil {
		return nil, err
	}

	rhs, err := TranslateValue(solver, operation.Y, symbols)
	if err != nil {
		return nil, err
	}

	if float, ok := lhs.(z3.Float); ok {
		return applyFloatBinOp(operation, float, rhs)
	}

	switch operation.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		return applyIntBinOp(solver, operation, lhs, rhs)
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

func applyIntBinOp(solver *smt.Z3, operation *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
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
		zero, ok := solver.Ctx.FromInt(0, solver.Ctx.IntSort()).(z3.Int)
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

func translateConst(solver *smt.Z3, literal *gossa.Const, _ Symbols) (z3.Value, error) {
	switch literal.Value.Kind() {
	case constant.Unknown:
		return nil, ssa.ErrorVf("unknown constant kind", literal)

	case constant.Bool:
		x := constant.BoolVal(literal.Value)

		return solver.Bool(x), nil

	case constant.String:
		return solver.Bool(false), nil // dummy

	case constant.Int:
		x, ok := constant.Int64Val(literal.Value)
		if !ok {
			return nil, ssa.ErrorVf("Too large Int constant", literal)
		}

		return solver.Ctx.FromInt(x, solver.Ctx.IntSort()), nil

	case constant.Float:
		return translateConstFloat(solver, literal)

	case constant.Complex:
		return nil, ssa.ErrorVf("Complex constant is not supported", literal)

	default:
		return nil, ssa.ErrorVf("unsupported constant kind %d", literal, literal.Value.Kind())
	}
}

func translateConstFloat(solver *smt.Z3, literal *gossa.Const) (z3.Value, error) {
	switch literal.Type().Underlying() {
	case types.Typ[types.Float32]:
		x, _ := constant.Float32Val(literal.Value)

		return solver.Ctx.FromFloat32(x, solver.Ctx.FloatSort(8, 24)), nil //nolint:mnd // IEEE 754 binary32.

	case types.Typ[types.Float64]:
		x, _ := constant.Float64Val(literal.Value)

		return solver.Ctx.FromFloat64(x, solver.Ctx.FloatSort(11, 53)), nil //nolint:mnd // IEEE 754 binary64.

	default:
		return nil, ssa.ErrorVf("unsupported float constant type %s", literal, literal.Type())
	}
}

//nolint:cyclop // Each unary operator validates its operand.
func translateUnOp(solver *smt.Z3, operation *gossa.UnOp, symbols Symbols) (z3.Value, error) {
	operand, err := TranslateValue(solver, operation.X, symbols)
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
