package goqrius

import (
	"errors"
	"strings"
	"testing"
)

func TestGrammarKeywordsAndBoundaries(t *testing.T) {
	t.Parallel()

	for _, keyword := range []string{"null", "and", "or", "not", "eq", "ne", "gt", "ge", "lt", "le"} {
		if _, err := Parse(keyword + " eq 1"); err == nil {
			t.Fatalf("reserved keyword %q accepted as an identifier", keyword)
		}

		for _, suffix := range []string{"x", "0", "_", ".", "-"} {
			input := keyword + suffix + " eq 1"

			expression, err := Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", input, err)
			}

			if expression.(*FilterExpr).Left.Value != keyword+suffix {
				t.Fatalf("Parse(%q) = %v", input, expression)
			}
		}
	}

	for _, input := range []string{
		"name eq nullx", "name eqx 1", "name eq 1 andx eq 2",
		"notx name eq 1", "name eq 1 or-x eq 2", "name eq 1\t",
	} {
		if _, err := Parse(input); err == nil {
			t.Errorf("Parse(%q) succeeded, want an error", input)
		}
	}
}

func TestGrammarAssociativityAndPositions(t *testing.T) {
	t.Parallel()

	input := " name eq 'é\nx' or (age eq 1 or score eq 2) and active ne null "

	expression, err := Parse(input)
	if err != nil {
		t.Fatal(err)
	}

	want := "((name eq 'é\nx') or (((age eq 1) or (score eq 2)) and (active ne null)))"
	if got := expression.String(); got != want {
		t.Fatalf("expression = %q, want %q", got, want)
	}

	root := expression.(*OrExpr)
	and := root.Right.(*AndExpr)

	group := and.Left.(*OrExpr)
	for _, filter := range []*FilterExpr{
		root.Left.(*FilterExpr), group.Left.(*FilterExpr), group.Right.(*FilterExpr), and.Right.(*FilterExpr),
	} {
		wantPosition := strings.Index(input, filter.Left.Value)
		if filter.Left.Position != wantPosition {
			t.Errorf("identifier %q position = %d, want %d", filter.Left.Value, filter.Left.Position, wantPosition)
		}
	}

	expression, err = Parse("a eq 1 or b eq 2 or c eq 3 and d eq 4 and e eq 5")
	if err != nil {
		t.Fatal(err)
	}

	want = "(((a eq 1) or (b eq 2)) or (((c eq 3) and (d eq 4)) and (e eq 5)))"
	if got := expression.String(); got != want {
		t.Fatalf("expression = %q, want %q", got, want)
	}
}

func TestGrammarInvalidEncodingAndNewlineError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		column  int
		offset  int
		message string
	}{
		{"name eq 'é\xff'", 11, 11, "invalid encoding"},
		{"name eq '\n\xff'", 1, 10, "invalid encoding"},
	}

	for _, tt := range tests {
		_, err := Parse(tt.input)

		var parseErr *ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("Parse(%q) error = %v, want *ParseError", tt.input, err)
		}

		if parseErr.Column != tt.column || parseErr.Offset != tt.offset || parseErr.Message != tt.message {
			t.Errorf("Parse(%q) error = %+v, want column %d offset %d message %q",
				tt.input, parseErr, tt.column, tt.offset, tt.message)
		}
	}
}

func TestGrammarErrorLocations(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input   string
		offset  int
		message string
	}{
		"missing space before logical operator": {
			input: "name eq 'x'and age eq 1", offset: 11, message: "space required before operator",
		},
		"missing space after comparison": {
			input: "name eq'X'", offset: 7, message: "space required after operator",
		},
		"missing space after negation": {
			input: "not(name eq 1)", offset: 3, message: "space required after operator",
		},
		"null ordering after unicode string": {
			input: "name eq 'é' and age gt null", offset: 24,
			message: "'null' cannot be used with comparison operator",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(tt.input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("Parse(%q) error = %v, want *ParseError", tt.input, err)
			}

			if parseErr.Offset != tt.offset || parseErr.Message != tt.message {
				t.Errorf("Parse(%q) = %+v, want offset %d and message %q",
					tt.input, parseErr, tt.offset, tt.message)
			}
		})
	}
}
