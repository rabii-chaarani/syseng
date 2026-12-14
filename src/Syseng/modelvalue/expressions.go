package modelvalue

import (
	"fmt"
	"slices"
)

func boolean(value Value) (bool, error) {
	result, ok := scalar(value).(bool)
	if !ok {
		return false, fmt.Errorf("expected Boolean, got %T", scalar(value))
	}
	return result, nil
}

func integer(value Value) (int64, error) {
	number, ok := scalar(value).(int64)
	if !ok {
		return 0, fmt.Errorf("expected Integer, got %T", scalar(value))
	}
	return number, nil
}

func lazy(scope Scope, operation string, args []Expr) (Value, error) {
	value, err := args[0](scope)
	if err != nil {
		return nil, err
	}
	b, err := boolean(value)
	if err != nil {
		return nil, err
	}
	switch operation {
	case "if":
		if b {
			return args[1](scope)
		}
		return args[2](scope)
	case "and":
		if !b {
			return false, nil
		}
	case "or":
		if b {
			return true, nil
		}
	}
	right, err := args[1](scope)
	if err != nil {
		return nil, err
	}
	return boolean(right)
}

func arity(operation string, count int) bool {
	switch operation {
	case "size", "isEmpty", "notEmpty", "not":
		return count == 1
	case "and", "or", "==", "!=", "includes", "index", "+", ">", "<", "<=":
		return count == 2
	case "if":
		return count == 3
	case ",":
		return count >= 2
	case "-":
		return count == 1 || count == 2
	default:
		return false
	}
}

func Apply(scope Scope, operation string, args ...Expr) (Value, error) {
	if !arity(operation, len(args)) {
		return nil, fmt.Errorf("unsupported %q with %d arguments", operation, len(args))
	}
	if operation == "if" || operation == "and" || operation == "or" {
		return lazy(scope, operation, args)
	}

	values := make(Sequence, len(args))
	for i, arg := range args {
		value, err := arg(scope)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	switch operation {
	case "size":
		return int64(len(elements(values[0]))), nil
	case "isEmpty":
		return len(elements(values[0])) == 0, nil
	case "notEmpty":
		return len(elements(values[0])) != 0, nil
	case "not":
		value, err := boolean(values[0])
		return !value, err
	case "==":
		return equal(values[0], values[1]), nil
	case "!=":
		return !equal(values[0], values[1]), nil
	case "includes":
		available := elements(values[0])
		for _, requested := range elements(values[1]) {
			if !slices.ContainsFunc(available, func(entry Value) bool { return equal(entry, requested) }) {
				return false, nil
			}
		}
		return true, nil
	case ",":
		result := make(Sequence, 0, len(values))
		for _, value := range values {
			result = append(result, elements(value)...)
		}
		return result, nil
	case "index":
		index, err := integer(values[1])
		if err != nil {
			return nil, err
		}
		entries := elements(values[0])
		if index < 1 || index > int64(len(entries)) {
			return nil, fmt.Errorf("sequence index %d is outside 1..%d", index, len(entries))
		}
		return entries[index-1], nil
	case "+", "<", "<=", ">":
		if left, ok := scalar(values[0]).(string); ok {
			right, ok := scalar(values[1]).(string)
			if !ok {
				return nil, fmt.Errorf("expected String, got %T", scalar(values[1]))
			}
			switch operation {
			case "+":
				return left + right, nil
			case "<":
				return left < right, nil
			case "<=":
				return left <= right, nil
			case ">":
				return left > right, nil
			}
		}
	}
	return integers(operation, values)
}

func integers(operation string, values Sequence) (Value, error) {
	a, err := integer(values[0])
	if err != nil {
		return nil, err
	}
	b := int64(0)
	if len(values) == 2 {
		b, err = integer(values[1])
		if err != nil {
			return nil, err
		}
	} else {
		a, b = 0, a
	}
	switch operation {
	case ">":
		return a > b, nil
	case "<":
		return a < b, nil
	case "<=":
		return a <= b, nil
	}
	const min = -1 << 63
	const max = 1<<63 - 1
	switch operation {
	case "+":
		if (b > 0 && a > max-b) || (b < 0 && a < min-b) {
			return nil, fmt.Errorf("Integer addition is outside the Go int64 range")
		}
		return a + b, nil
	case "-":
		if (b > 0 && a < min+b) || (b < 0 && a > max+b) {
			return nil, fmt.Errorf("Integer subtraction is outside the Go int64 range")
		}
		return a - b, nil
	default:
		return nil, fmt.Errorf("unsupported Integer operation %q", operation)
	}
}
