// Package goqrius
package goqrius

import (
	"errors"
	"fmt"
)

// Parse the input filter expression to a goqrius Expression.
func Parse(input string) (Expression, error) {
	return ParseWithLimits(input, ParseLimits{})
}

// ParseLimits optionally bounds the resources used to parse a filter. Zero
// values leave the corresponding limit unlimited.
type ParseLimits struct {
	// MaxInputBytes limits the input length in bytes.
	MaxInputBytes uint64
	// MaxExpressions limits parser operations, not the number of AST nodes.
	// Its required value depends on the grammar and may change between releases.
	MaxExpressions uint64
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

	return parseGenerated(input, limits)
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

func parseGenerated(input string, limits ParseLimits) (Expression, error) {
	value, err := parseRaw("", []byte(input), MaxExpressions(limits.MaxExpressions))
	if err != nil {
		var list errList
		if errors.As(err, &list) {
			for _, item := range list {
				var generatedErr *parserError
				if errors.As(item, &generatedErr) && errors.Is(generatedErr.Inner, errMaxExprCnt) {
					return nil, &ParseLimitError{Limit: "parser expressions", Max: limits.MaxExpressions}
				}
			}
		}

		return nil, newParseError(input, err)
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
