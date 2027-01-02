package expr

import (
	"go/token"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gotypes "github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

func (z Z3) translateBinOp(binop *gossa.BinOp, symbols Symbols) (z3.Value, error) {
	lhs, err := z.TranslateValue(binop.X, symbols)
	if err != nil {
		return nil, err
	}

	rhs, err := z.TranslateValue(binop.Y, symbols)
	if err != nil {
		return nil, err
	}

	switch binop.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		return z.translateBinOpArith(binop, lhs, rhs)
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return z.translateBinOpCmp(binop, lhs, rhs)
	case token.AND, token.OR, token.XOR, token.SHL, token.SHR:
		return z.translateBinOpLogic(binop, lhs, rhs)
	case token.AND_NOT:
		return nil, ssa.ErrorVf("BinOp %s is not supported", binop, binop.Op)
	default:
		return nil, ssa.ErrorVf("unknown BinOp %s", binop, binop.Op)
	}
}

func (z Z3) translateBinOpArith(binop *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
	switch lhs := lhs.(type) {
	case z3.BV:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpArithBV)
	case z3.Float:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpArithFloat)
	case z3.Bool:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpArithBool)
	default:
		return nil, ssa.ErrorVf("BinOp %s has unsupported operand type %T", binop, binop.Op, lhs)
	}
}

func (z Z3) translateBinOpCmp(binop *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
	switch lhs := lhs.(type) {
	case z3.BV:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpCmpBV)
	case z3.Float:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpCmpFloat)
	case z3.Bool:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpCmpBool)
	case z3.Uninterpreted:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpCmpUninterpreted)
	default:
		return nil, ssa.ErrorVf("BinOp %s has unsupported operand type %T", binop, binop.Op, lhs)
	}
}

func (z Z3) translateBinOpLogic(binop *gossa.BinOp, lhs, rhs z3.Value) (z3.Value, error) {
	switch lhs := lhs.(type) {
	case z3.BV:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpLogicBV)
	case z3.Float:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpLogicFloat)
	case z3.Bool:
		return dispatchBinOp(binop, lhs, rhs, z.translateBinOpLogicBool)
	default:
		return nil, ssa.ErrorVf("BinOp %s has unsupported operand type %T", binop, binop.Op, lhs)
	}
}

func dispatchBinOp[T z3.Value](
	binop *gossa.BinOp,
	lhs T,
	rhs z3.Value,
	translate func(*gossa.BinOp, T, T) (z3.Value, error),
) (z3.Value, error) {
	r, ok := rhs.(T)
	if !ok {
		return nil, ssa.ErrorVf("BinOp %s expects %T operands, got %T", binop, binop.Op, lhs, rhs)
	}

	return translate(binop, lhs, r)
}

func (Z3) translateBinOpArithBV(binop *gossa.BinOp, lhs, rhs z3.BV) (z3.Value, error) {
	switch binop.Op {
	case token.ADD:
		return lhs.Add(rhs), nil
	case token.SUB:
		return lhs.Sub(rhs), nil
	case token.MUL:
		return lhs.Mul(rhs), nil
	case token.QUO, token.REM: // https://go.dev/ref/spec#Integer_operators
		divide, modulo := z3.BV.SDiv, z3.BV.SRem
		if gotypes.Sign(binop.X.Type()) > 0 {
			divide, modulo = z3.BV.UDiv, z3.BV.URem
		}

		if binop.Op == token.QUO {
			return divide(lhs, rhs), nil
		}

		return modulo(lhs, rhs), nil
	default:
		return nil, ssa.ErrorVf("unknown BV arithmetic BinOp %s", binop, binop.Op)
	}
}

func (z Z3) translateBinOpArithFloat(binop *gossa.BinOp, lhs, rhs z3.Float) (z3.Value, error) {
	switch binop.Op {
	case token.ADD:
		return lhs.Add(rhs), nil
	case token.SUB:
		return lhs.Sub(rhs), nil
	case token.MUL:
		return lhs.Mul(rhs), nil
	case token.QUO:
		return lhs.Div(rhs), nil
	case token.REM:
		return nil, ssa.ErrorVf("BinOp %s is not supported for float operands", binop, binop.Op)
	default:
		return nil, ssa.ErrorVf("unknown Float arithmetic BinOp %s", binop, binop.Op)
	}
}

func (Z3) translateBinOpArithBool(binop *gossa.BinOp, _, _ z3.Bool) (z3.Value, error) {
	return nil, ssa.ErrorVf("BinOp %s is not supported for boolean operands", binop, binop.Op)
}

func (Z3) translateBinOpCmpBV(binop *gossa.BinOp, lhs, rhs z3.BV) (z3.Value, error) {
	switch binop.Op {
	case token.EQL:
		return lhs.Eq(rhs), nil
	case token.NEQ:
		return lhs.NE(rhs), nil
	default:
		return compareBV(binop, lhs, rhs)
	}
}

func compareBV(binop *gossa.BinOp, lhs, rhs z3.BV) (z3.Value, error) {
	signed := map[token.Token]func(z3.BV, z3.BV) z3.Bool{
		token.LSS: z3.BV.SLT,
		token.LEQ: z3.BV.SLE,
		token.GTR: z3.BV.SGT,
		token.GEQ: z3.BV.SGE,
	}

	unsigned := map[token.Token]func(z3.BV, z3.BV) z3.Bool{
		token.LSS: z3.BV.ULT,
		token.LEQ: z3.BV.ULE,
		token.GTR: z3.BV.UGT,
		token.GEQ: z3.BV.UGE,
	}

	var ops map[token.Token]func(z3.BV, z3.BV) z3.Bool

	switch gotypes.Sign(binop.X.Type()) {
	case -1:
		ops = signed
	case +1:
		ops = unsigned
	default:
		return nil, ssa.ErrorVf("unexpected operand sign on %s", binop, binop.Op)
	}

	op, ok := ops[binop.Op]
	if !ok {
		return nil, ssa.ErrorVf("unknown BV comparison BinOp %s", binop, binop.Op)
	}

	return op(lhs, rhs), nil
}

func (Z3) translateBinOpCmpFloat(binop *gossa.BinOp, lhs, rhs z3.Float) (z3.Value, error) {
	switch binop.Op {
	case token.EQL:
		return lhs.IEEEEq(rhs), nil
	case token.NEQ:
		return lhs.IEEEEq(rhs).Not(), nil
	case token.LSS:
		return lhs.LT(rhs), nil
	case token.LEQ:
		return lhs.LE(rhs), nil
	case token.GTR:
		return lhs.GT(rhs), nil
	case token.GEQ:
		return lhs.GE(rhs), nil
	default:
		return nil, ssa.ErrorVf("unknown Float comparison BinOp %s", binop, binop.Op)
	}
}

func (Z3) translateBinOpCmpBool(binop *gossa.BinOp, lhs, rhs z3.Bool) (z3.Value, error) {
	switch binop.Op {
	case token.EQL:
		return lhs.Eq(rhs), nil
	case token.NEQ:
		return lhs.NE(rhs), nil
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		return nil, ssa.ErrorVf("BinOp %s is not supported for boolean operands", binop, binop.Op)
	default:
		return nil, ssa.ErrorVf("unknown Bool comparison BinOp %s", binop, binop.Op)
	}
}

func (Z3) translateBinOpCmpUninterpreted(binop *gossa.BinOp, lhs, rhs z3.Uninterpreted) (z3.Value, error) {
	switch binop.Op {
	case token.EQL:
		return lhs.Eq(rhs), nil
	case token.NEQ:
		return lhs.NE(rhs), nil
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		return nil, ssa.ErrorVf("BinOp %s is not supported for pointer operands", binop, binop.Op)
	default:
		return nil, ssa.ErrorVf("unknown pointer comparison BinOp %s", binop, binop.Op)
	}
}

func (Z3) translateBinOpLogicBV(binop *gossa.BinOp, lhs, rhs z3.BV) (z3.Value, error) {
	switch binop.Op {
	case token.AND:
		return lhs.And(rhs), nil
	case token.OR:
		return lhs.Or(rhs), nil
	case token.XOR:
		return lhs.Xor(rhs), nil
	case token.SHL, token.SHR:
		return shiftBV(binop, lhs, rhs)
	default:
		return nil, ssa.ErrorVf("unknown BV bitwise BinOp %s", binop, binop.Op)
	}
}

func (Z3) translateBinOpLogicFloat(binop *gossa.BinOp, _, _ z3.Float) (z3.Value, error) {
	return nil, ssa.ErrorVf("BinOp %s is not supported for float operands", binop, binop.Op)
}

func (Z3) translateBinOpLogicBool(binop *gossa.BinOp, lhs, rhs z3.Bool) (z3.Value, error) {
	switch binop.Op {
	case token.AND:
		return lhs.And(rhs), nil
	case token.OR:
		return lhs.Or(rhs), nil
	case token.XOR, token.SHL, token.SHR:
		return nil, ssa.ErrorVf("BinOp %s is not supported for boolean operands", binop, binop.Op)
	default:
		return nil, ssa.ErrorVf("unknown Bool logic BinOp %s", binop, binop.Op)
	}
}

func shiftBV(binop *gossa.BinOp, value, count z3.BV) (z3.Value, error) {
	if valueW, countW := gotypes.Width(binop.X.Type()), gotypes.Width(binop.Y.Type()); countW != valueW {
		return nil, ssa.ErrorVf(
			"shift %s requires equal widths, got value width %d and count width %d",
			binop, binop.Op, valueW, countW)
	}

	switch binop.Op {
	case token.SHL:
		value = value.Lsh(count)
	case token.SHR:
		switch gotypes.Sign(binop.X.Type()) {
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

	return value, nil
}
