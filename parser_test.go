package goqrius

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParseExpressions(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input          string
		expectedString string
	}{
		"simple ident eq null": {
			input:          "name eq null",
			expectedString: "(name eq null)",
		},
		"simple ident ne null": {
			input:          "name ne null",
			expectedString: "(name ne null)",
		},
		"ident eq string": {
			input:          "name eq 'john'",
			expectedString: "(name eq 'john')",
		},
		"gt and le with precedence": {
			input:          "age gt 0 and age le 18",
			expectedString: "((age gt 0) and (age le 18))",
		},
		"or has lower precedence than and": {
			input:          "name eq 'John' or age gt 0 and age le 18",
			expectedString: "((name eq 'John') or ((age gt 0) and (age le 18)))",
		},
		"parentheses grouping": {
			input:          "(age gt 0 and age le 18)",
			expectedString: "((age gt 0) and (age le 18))",
		},
		"not binds tighter than and": {
			input:          "not name eq 'john' and age le 50",
			expectedString: "((not (name eq 'john')) and (age le 50))",
		},
		"identifier with dot": {
			input:          "user.name eq 'john'",
			expectedString: "(user.name eq 'john')",
		},
		"identifier named NULL stays ident (case-sensitive)": {
			input:          "NULL eq 1",
			expectedString: "(NULL eq 1)",
		},
		"identifier named Null stays ident (case-sensitive)": {
			input:          "Null eq 1",
			expectedString: "(Null eq 1)",
		},
		"identifier with dash": {
			input:          "user-name eq 1",
			expectedString: "(user-name eq 1)",
		},
		"mixed precedence with null": {
			input:          "name eq null or not age ge 18",
			expectedString: "((name eq null) or (not (age ge 18)))",
		},
		"identifier mixing characters and number": {
			input:          "nam3 eq 'John'",
			expectedString: "(nam3 eq 'John')",
		},
		"empty string": {
			input:          "name eq ''",
			expectedString: "(name eq '')",
		},
		"unicode string": {
			input:          "name eq 'José'",
			expectedString: "(name eq 'José')",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.input, err)
			}

			if e == nil {
				t.Fatal("expected non-nil expression")
			}

			if got := e.String(); got != tt.expectedString {
				t.Errorf("e.String() = %q, unexpected AST string: want %q", got, tt.expectedString)
			}
		})
	}
}

func TestParseRejectsUnterminatedStrings(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"unterminated single quote":                  "name eq '",
		"unterminated single quote with value":       "name eq 'John",
		"unterminated single quote with unicode":     "name eq 'José",
		"unterminated single quote with and":         "name eq 'John' and age eq '18",
		"unterminated single quote with parentheses": "(name eq 'John)",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("Parse(%q) error = %v, want *ParseError", input, err)
			}
		})
	}
}

func TestParseEmptyInput(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"", " ", "  "} {
		e, err := Parse(input)
		if err != nil {
			t.Fatalf("Parse(%q): %v", input, err)
		}

		if e != nil {
			t.Errorf("Parse(%q) = %v, want nil", input, e)
		}
	}
}

func TestMustParseEmptyInput(t *testing.T) {
	t.Parallel()

	if e := MustParse(""); e != nil {
		t.Errorf("MustParse(\"\") = %v, want nil", e)
	}
}

func TestParseWhitespace(t *testing.T) {
	t.Parallel()

	e, err := Parse("  name   eq   1  ")
	if err != nil {
		t.Fatalf("Parse with spaces: %v", err)
	}

	if got, want := e.String(), "(name eq 1)"; got != want {
		t.Errorf("expression = %q, want %q", got, want)
	}
}

func TestParseRejectsNonSpaceWhitespace(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"using tab as spacing before operator":         "name\teq 1",
		"using tab as spacing after operator":          "name eq\t1",
		"using newline as spacing":                     "name eq 1\nand age eq 2",
		"using carriage return and newline as spacing": "name eq 1\r\nand age eq 2",
		"using newline at the beginning":               "\nname eq 1",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(input)
			if err == nil {
				t.Errorf("Parse(%q) succeeded, want an error", input)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		column          int
		offset          int
		messageContains string
		expected        []string
	}{
		"identifier cannot be a value": {
			input:           "name eq value",
			column:          9,
			offset:          8,
			messageContains: `"null"`,
			expected:        []string{`" "`, `"'"`, `"null"`, "[0-9]"},
		},
		"null cannot use ordering comparison": {
			input:           "name gt null",
			column:          1,
			offset:          0,
			messageContains: "'null' cannot be used with comparison operator",
		},
		"bare value is not an expression": {
			input:    "null",
			column:   5,
			offset:   4,
			expected: []string{"[A-Za-z0-9_.-]"},
		},
		"grouped bare value is not an expression": {
			input:    "(null)",
			column:   6,
			offset:   5,
			expected: []string{"[A-Za-z0-9_.-]"},
		},
		"left side must be an identifier": {
			input:    "1 gt 2",
			column:   1,
			offset:   0,
			expected: []string{`" "`, `"("`, `"not"`, "[A-Za-z_]", "EOF"},
		},
		"string cannot be left side": {
			input:    "'name' eq 'John'",
			column:   1,
			offset:   0,
			expected: []string{`" "`, `"("`, `"not"`, "[A-Za-z_]", "EOF"},
		},
		"missing closing parenthesis": {
			input:    "(name eq 1",
			column:   11,
			offset:   10,
			expected: []string{`" "`, `")"`, `"and"`, `"or"`, "[0-9]"},
		},
		"unexpected trailing token": {
			input:    "name eq 1 @",
			column:   11,
			offset:   10,
			expected: []string{`" "`, `"and"`, `"or"`, "EOF"},
		},
		"unknown comparison operator": {
			input:    "name is null",
			column:   6,
			offset:   5,
			expected: []string{`" "`, `"eq"`, `"ge"`, `"gt"`, `"le"`, `"lt"`, `"ne"`},
		},
		"not cannot be used as comparison operator": {
			input:    "name not null",
			column:   6,
			offset:   5,
			expected: []string{`" "`, `"eq"`, `"ge"`, `"gt"`, `"le"`, `"lt"`, `"ne"`},
		},
		"missing comparison value": {
			input:    "name eq",
			column:   8,
			offset:   7,
			expected: []string{`" "`, `"'"`, `"null"`, "[0-9]"},
		},
		"not cannot negate a bare value": {
			input:    "not null",
			column:   9,
			offset:   8,
			expected: []string{"[A-Za-z0-9_.-]"},
		},
		"comparison value cannot be an expression": {
			input:    "name eq (not null)",
			column:   9,
			offset:   8,
			expected: []string{`" "`, `"'"`, `"null"`, "[0-9]"},
		},
		"illegal character inside identifier": {
			input:    "n@me eq 'John'",
			column:   2,
			offset:   1,
			expected: []string{`" "`, `"eq"`, `"ge"`, `"gt"`, `"le"`, `"lt"`, `"ne"`, "[A-Za-z0-9_.-]"},
		},
		"negative integers are unsupported": {
			input:    "name eq -1",
			column:   9,
			offset:   8,
			expected: []string{`" "`, `"'"`, `"null"`, "[0-9]"},
		},
		"missing right side after and": {
			input:    "name eq 1 and",
			column:   14,
			offset:   13,
			expected: []string{`" "`, `"("`, `"not"`, "[A-Za-z_]"},
		},
		"extra closing parenthesis": {
			input:    "(name eq 1))",
			column:   12,
			offset:   11,
			expected: []string{`" "`, `"and"`, `"or"`, "EOF"},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(tt.input)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want an error", tt.input)
			}

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("error type = %T, want *ParseError", err)
			}

			if parseErr.Column != tt.column || parseErr.Offset != tt.offset {
				t.Errorf(
					"ParseError position = %d (%d), want %d (%d)",
					parseErr.Column, parseErr.Offset, tt.column, tt.offset,
				)
			}

			if tt.messageContains != "" && !strings.Contains(parseErr.Message, tt.messageContains) {
				t.Errorf("ParseError.Message %q does not include %q", parseErr.Message, tt.messageContains)
			}

			if !slices.Equal(parseErr.Expected, tt.expected) {
				t.Errorf("ParseError.Expected = %q, want %q", parseErr.Expected, tt.expected)
			}
		})
	}
}
