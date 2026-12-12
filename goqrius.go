// Package goqrius
package goqrius

import (
	"fmt"
)

// Parse the input filter expression to a goqrius Expression.
func Parse(input string) (Expression, error) {
	if input == "" {
		//nolint:nilnil // TODO think about returning something like EmptyExpression{}, nil.
		return nil, nil
	}

	return parseGenerated(input)
}

// MustParse the input filter expression to a goqrius Expression.
// It panics if the expression is invalid.
func MustParse(input string) Expression {
	e, err := Parse(input)
	if err != nil {
		panic(err)
	}

	return e
}

func parseGenerated(input string) (Expression, error) {
	value, err := parseRaw("", []byte(input))
	if err != nil {
		return nil, newParseError(err)
	}

	if value == nil {
		//nolint:nilnil // cover above
		return nil, nil
	}

	expression, ok := value.(Expression)
	if !ok {
		return nil, fmt.Errorf("unexpected parser result %T", value)
	}

	return expression, nil
}
