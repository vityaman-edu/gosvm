package ut

import (
	"fmt"
	"strconv"

	"github.com/ebukreev/go-z3/z3"
)

func goLiteral(value z3.Value) string {
	switch value := value.(type) {
	case z3.Int:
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

	default:
		panic(fmt.Sprintf("unsupported value sort %s", value.Sort()))
	}
}
