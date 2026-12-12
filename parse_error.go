package goqrius

import (
	"errors"
	"fmt"
)

// ParseError describes a filter expression syntax or validation error.
type ParseError struct {
	// Column is the 1-based column number where parsing failed.
	Column int
	// Offset is the 0-based byte offset where parsing failed.
	Offset int
	// Message describes the parsing error.
	Message string
	// Expected contains the parser tokens expected at the failure position.
	Expected []string
}

// Error returns a human-readable description of the parse error.
func (e *ParseError) Error() string {
	return fmt.Sprintf("%d (%d): %s", e.Column, e.Offset, e.Message)
}

func newParseError(err error) *ParseError {
	parseErr := &ParseError{Message: err.Error()}

	var (
		errorList errList
		list      errList
	)
	if errors.As(err, &list) {
		errorList = list
	}

	for _, item := range errorList {
		var generatedErr *parserError
		if errors.As(item, &generatedErr) {
			parseErr.Column = generatedErr.pos.col
			parseErr.Offset = generatedErr.pos.offset
			parseErr.Message = generatedErr.Inner.Error()
			parseErr.Expected = append([]string(nil), generatedErr.expected...)

			return parseErr
		}
	}

	return parseErr
}
