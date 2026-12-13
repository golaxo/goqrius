// Package goqrius
package goqrius

// Parse the input filter expression to a goqrius Expression.
func Parse(input string) (Expression, error) {
	return ParseWithLimits(input, ParseLimits{})
}

// ParseLimits optionally bounds the resources used to parse a filter. Zero
// values leave the corresponding limit unlimited.
type ParseLimits struct {
	// MaxInputBytes limits the input length in bytes.
	MaxInputBytes uint64
}

// ParseWithLimits parses an expression with the specified resource limits.
func ParseWithLimits(input string, limits ParseLimits) (Expression, error) {
	if limits.MaxInputBytes > 0 && uint64(len(input)) > limits.MaxInputBytes {
		return nil, &ParseLimitError{Limit: "input bytes", Max: limits.MaxInputBytes}
	}

	if input == "" {
		//nolint:nilnil // TODO think about returning something like EmptyExpression{}, nil.
		return nil, nil
	}

	return parseInput(input)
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
