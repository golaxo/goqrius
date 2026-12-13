package goqrius

import (
	"fmt"
)

// ParseLimitError indicates that a configured parsing resource limit was exceeded.
type ParseLimitError struct {
	// Limit identifies the exceeded limit as "input bytes".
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
}

// Error returns a human-readable description of the parse error.
func (e *ParseError) Error() string {
	return fmt.Sprintf("%d (%d): %s", e.Column, e.Offset, e.Message)
}
