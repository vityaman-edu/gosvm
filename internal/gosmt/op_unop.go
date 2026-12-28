package gosmt

import (
	"go/token"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (z Z3) translateUnOp(unop *gossa.UnOp, symbols Symbols) (z3.Value, error) {
	operand, err := z.TranslateValue(unop.X, symbols)
	if err != nil {
		return nil, err
	}

	switch operand := operand.(type) {
	case z3.Int:
		return z.translateUnOpInt(unop, operand)
	case z3.Float:
		return z.translateUnOpFloat(unop, operand)
	case z3.Bool:
		return z.translateUnOpBool(unop, operand)
	default:
		return nil, ssa.Errorf("UnOp %s has unsupported operand type %T", unop.Pos(), unop.Op, operand)
	}
}

func (Z3) translateUnOpInt(unop *gossa.UnOp, operand z3.Int) (z3.Value, error) {
	switch unop.Op {
	case token.SUB:
		return operand.Neg(), nil
	case token.XOR:
		typ := unop.X.Type()

		bits, err := toBV(operand, typ, unop.Pos())
		if err != nil {
			return nil, err
		}

		return fromBV(bits.Not(), typ, unop.Pos())
	case token.NOT:
		return nil, ssa.Errorf("UnOp %s expects a boolean operand, got %T", unop.Pos(), unop.Op, operand)
	case token.ARROW:
		return nil, ssa.Errorf("ARROW UnOp is not supported", unop.Pos())
	case token.MUL:
		return nil, ssa.Errorf("MUL UnOp is not supported", unop.Pos())
	default:
		return nil, ssa.Errorf("unknown UnOp %s", unop.Pos(), unop.Op)
	}
}

func (Z3) translateUnOpFloat(unop *gossa.UnOp, operand z3.Float) (z3.Value, error) {
	switch unop.Op {
	case token.SUB:
		return operand.Neg(), nil
	case token.NOT:
		return nil, ssa.Errorf("UnOp %s expects a boolean operand, got %T", unop.Pos(), unop.Op, operand)
	case token.XOR:
		return nil, ssa.Errorf("UnOp %s expects an integer operand, got %T", unop.Pos(), unop.Op, operand)
	case token.ARROW:
		return nil, ssa.Errorf("ARROW UnOp is not supported", unop.Pos())
	case token.MUL:
		return nil, ssa.Errorf("MUL UnOp is not supported", unop.Pos())
	default:
		return nil, ssa.Errorf("unknown UnOp %s", unop.Pos(), unop.Op)
	}
}

func (Z3) translateUnOpBool(unop *gossa.UnOp, operand z3.Bool) (z3.Value, error) {
	switch unop.Op {
	case token.NOT:
		return operand.Not(), nil
	case token.SUB:
		return nil, ssa.Errorf("UnOp %s expects a numeric operand, got %T", unop.Pos(), unop.Op, operand)
	case token.XOR:
		return nil, ssa.Errorf("UnOp %s expects an integer operand, got %T", unop.Pos(), unop.Op, operand)
	case token.ARROW:
		return nil, ssa.Errorf("ARROW UnOp is not supported", unop.Pos())
	case token.MUL:
		return nil, ssa.Errorf("MUL UnOp is not supported", unop.Pos())
	default:
		return nil, ssa.Errorf("unknown UnOp %s", unop.Pos(), unop.Op)
	}
}
