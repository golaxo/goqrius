package goqrius

import (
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
		"identifier mixing characters and number, unterminated string": {
			input:          "nam3 eq 'John",
			expectedString: "(nam3 eq 'John')",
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

	expr, err := Parse("  name   eq   1  ")
	if err != nil {
		t.Fatalf("ParseExpression with spaces: %v", err)
	}

	if got, want := expr.String(), "(name eq 1)"; got != want {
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

			e, err := Parse(input)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want an error", input)
			}

			if e != nil {
				t.Errorf("Parse(%q) returned expression %v with an error", input, e)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input         string
		errorPosition string
		errorDetail   string
	}{
		"identifier cannot be a value": {
			input:         "name eq value",
			errorPosition: "1:9 (8)",
			errorDetail:   `"null"`,
		},
		"null cannot use ordering comparison": {
			input:         "name gt null",
			errorPosition: "1:1 (0)",
			errorDetail:   "'null' cannot be used with comparison operator",
		},
		"bare value is not an expression": {
			input:         "null",
			errorPosition: "1:5 (4)",
		},
		"grouped bare value is not an expression": {
			input:         "(null)",
			errorPosition: "1:6 (5)",
		},
		"left side must be an identifier": {
			input:         "1 gt 2",
			errorPosition: "1:1 (0)",
		},
		"string cannot be left side": {
			input:         "'name' eq 'John'",
			errorPosition: "1:1 (0)",
		},
		"missing closing parenthesis": {
			input:         "(name eq 1",
			errorPosition: "1:11 (10)",
			errorDetail:   `")"`,
		},
		"unexpected trailing token": {
			input:         "name eq 1 @",
			errorPosition: "1:11 (10)",
		},
		"unknown comparison operator": {
			input:         "name is null",
			errorPosition: "1:6 (5)",
		},
		"not cannot be used as comparison operator": {
			input:         "name not null",
			errorPosition: "1:6 (5)",
		},
		"missing comparison value": {
			input:         "name eq",
			errorPosition: "1:8 (7)",
			errorDetail:   `"null"`,
		},
		"not cannot negate a bare value": {
			input:         "not null",
			errorPosition: "1:9 (8)",
		},
		"comparison value cannot be an expression": {
			input:         "name eq (not null)",
			errorPosition: "1:9 (8)",
			errorDetail:   `"null"`,
		},
		"illegal character inside identifier": {
			input:         "n@me eq 'John'",
			errorPosition: "1:2 (1)",
		},
		"negative integers are unsupported": {
			input:         "name eq -1",
			errorPosition: "1:9 (8)",
			errorDetail:   `"null"`,
		},
		"missing right side after and": {
			input:         "name eq 1 and",
			errorPosition: "1:14 (13)",
		},
		"extra closing parenthesis": {
			input:         "(name eq 1))",
			errorPosition: "1:12 (11)",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e, err := Parse(tt.input)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want an error", tt.input)
			}

			if e != nil {
				t.Errorf("Parse(%q) returned expression %v with an error", tt.input, e)
			}

			if !strings.Contains(err.Error(), tt.errorPosition) {
				t.Errorf("error %q does not include position %q", err, tt.errorPosition)
			}

			if tt.errorDetail != "" && !strings.Contains(err.Error(), tt.errorDetail) {
				t.Errorf("error %q does not include detail %q", err, tt.errorDetail)
			}
		})
	}
}
