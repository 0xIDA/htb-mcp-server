package tools

import (
	"fmt"
	"math"
)

func positiveIntArg(args map[string]interface{}, name string, fallback, maximum int) (int, error) {
	value, exists := args[name]
	if !exists {
		return fallback, nil
	}

	number, ok := value.(float64)
	if !ok || number != math.Trunc(number) {
		return 0, fmt.Errorf("%s must be an integer", name)
	}

	result := int(number)
	if result < 1 || result > maximum {
		return 0, fmt.Errorf("%s must be between 1 and %d", name, maximum)
	}

	return result, nil
}
