package ut

import (
	"fmt"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func goLiteral(value z3.Value) string {
	switch value := value.(type) {
	case z3.BV:
		n, _, ok := value.AsInt64()
		if !ok {
			panic(fmt.Sprintf("unsupported integer value %s", value))
		}

		return strconv.FormatInt(n, 10)

	case z3.Bool:
		b, ok := value.AsBool()
		if !ok {
			panic(fmt.Sprintf("unsupported boolean value %s", value))
		}

		return strconv.FormatBool(b)

	case z3.Float:
		return goFloatLiteral(value)

	case z3.Uninterpreted:
		key, err := types.KeyPtr(value.Sort())
		if err != nil {
			panic(err)
		}

		panic(fmt.Sprintf("unsupported value key %s", key))

	default:
		panic(fmt.Sprintf("unsupported value sort %s", value.Sort()))
	}
}

func goFloatLiteral(value z3.Float) string {
	bigValue, ok := value.AsBigFloat()
	if !ok {
		panic(fmt.Sprintf("unsupported float value %s", value))
	}

	if bigValue == nil {
		return "math.NaN()"
	}

	if bigValue.IsInf() {
		if bigValue.Signbit() {
			return "math.Inf(-1)"
		}

		return "math.Inf(1)"
	}

	floatValue, _ := bigValue.Float64()

	bits := 64
	if ebits, _ := value.Sort().FloatSize(); ebits == 8 { //nolint:mnd // IEEE 754 binary32.
		bits = 32
	}

	return strconv.FormatFloat(floatValue, 'g', -1, bits)
}
