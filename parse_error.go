package goqrius

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// ParseLimitError indicates that a configured parsing resource limit was exceeded.
type ParseLimitError struct {
	// Limit identifies the exceeded limit as "input bytes" or "parser expressions".
	Limit string
	// Max is the configured maximum for that limit.
	Max uint64
}

// Error returns a human-readable description of the limit.
func (e *ParseLimitError) Error() string {
	return fmt.Sprintf("%s limit exceeded (maximum %d)", e.Limit, e.Max)
}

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

func newParseError(input string, err error) *ParseError {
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
			var positionedErr *ParseError
			if errors.As(generatedErr.Inner, &positionedErr) {
				return positionedErr
			}
			parseErr.Column = generatedErr.pos.col
			parseErr.Offset = generatedErr.pos.offset
			parseErr.Message = generatedErr.Inner.Error()

			parseErr.Expected = append([]string(nil), generatedErr.expected...)
			if len(parseErr.Expected) > 0 {
				parseErr.Message = syntaxErrorMessage(input, parseErr.Offset, parseErr.Expected)
				if isBareNullFailure(input, parseErr.Offset, parseErr.Expected) {
					parseErr.Column -= len("null")
					parseErr.Offset -= len("null")
					parseErr.Message = "'null' cannot be used as a standalone expression"
				}
			}

			return parseErr
		}
	}

	return parseErr
}

func isBareNullFailure(input string, offset int, expected []string) bool {
	if !slices.Equal(expected, []string{"[A-Za-z0-9_.-]"}) ||
		offset < len("null") || offset > len(input) || input[offset-len("null"):offset] != "null" {
		return false
	}
	start := offset - len("null")
	isIdentifierChar := func(c byte) bool {
		return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' ||
			c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-'
	}
	return (start == 0 || !isIdentifierChar(input[start-1])) &&
		(offset == len(input) || !isIdentifierChar(input[offset]))
}

func syntaxErrorMessage(input string, offset int, expected []string) string {
	message := "unexpected end of input"

	if offset >= 0 && offset < len(input) {
		char, _ := utf8.DecodeRuneInString(input[offset:])
		message = fmt.Sprintf("unexpected character %q", char)
	}

	var descriptions []string

	add := func(description string) {
		if !slices.Contains(descriptions, description) {
			descriptions = append(descriptions, description)
		}
	}

	//nolint:goconst // no need for constants
	for _, token := range expected {
		switch token {
		case `"eq"`, `"ne"`, `"gt"`, `"ge"`, `"lt"`, `"le"`:
			add("a comparison operator (eq, ne, gt, ge, lt, or le)")
		case `"and"`, `"or"`:
			add("a logical operator ('and' or 'or')")
		case `"not"`:
			add("'not'")
		case `")"`:
			add("')'")
		case `"("`:
			add("'('")
		case `"'"`:
			add("a single quote")
		case `"null"`:
			add("'null'")
		case "[0-9]":
			add("an integer")
		case "[A-Za-z_]":
			add("an identifier")
		case "EOF":
			add("end of input")
		}
	}

	if len(descriptions) > 0 {
		message += "; expected " + strings.Join(descriptions, ", ")
	}

	return message
}
