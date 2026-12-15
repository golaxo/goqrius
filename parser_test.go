package goqrius

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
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
		"negative integers in a grouped expression": {
			input:          "not (temperature lt -10 or temperature ge -1)",
			expectedString: "(not ((temperature lt -10) or (temperature ge -1)))",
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
		"escaped apostrophes": {
			input:          "name eq 'O''Brien''s'",
			expectedString: "(name eq 'O''Brien''s')",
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

func TestParseNegativeIntegers(t *testing.T) {
	t.Parallel()

	for _, operator := range []FilterOperator{Eq, NotEq, GreaterThan, GreaterThanOrEqual, LessThan, LessThanOrEqual} {
		for _, value := range []string{"-1", "-0", "-001", "-9223372036854775808", "-999999999999999999999999999999"} {
			t.Run(string(operator)+"/"+value, func(t *testing.T) {
				t.Parallel()

				input := "temperature " + string(operator) + " " + value

				expression, err := Parse(input)
				if err != nil {
					t.Fatalf("Parse(%q): %v", input, err)
				}

				filter, ok := expression.(*FilterExpr)
				if !ok {
					t.Fatalf("expression type = %T, want *FilterExpr", expression)
				}

				literal, ok := filter.Right.(*IntegerLiteral)
				if !ok {
					t.Fatalf("value type = %T, want *IntegerLiteral", filter.Right)
				}

				if filter.Operator != operator || literal.Value != value {
					t.Errorf("filter = %#v, literal value = %q; want operator %q and value %q",
						filter, literal.Value, operator, value)
				}

				if got, want := expression.String(), "("+input+")"; got != want {
					t.Errorf("String() = %q, want %q", got, want)
				}

				roundTrip, err := Parse(expression.String())
				if err != nil || roundTrip == nil || roundTrip.String() != expression.String() {
					t.Errorf("round trip = %v, %v; want %v", roundTrip, err, expression)
				}
			})
		}
	}
}

func TestParseRejectsMalformedIntegers(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"minus without digits":   "value eq -",
		"space after minus":      "value eq - 1",
		"double minus":           "value eq --1",
		"plus and minus":         "value eq +-1",
		"plus sign":              "value eq +1",
		"decimal":                "value eq -1.5",
		"exponent":               "value eq -1e2",
		"minus followed by null": "value eq -null",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Errorf("Parse(%q) error = %v, want *ParseError", input, err)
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
		"unterminated escaped apostrophe":            "name eq 'O''",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Errorf("Parse(%q) error = %v, want *ParseError", input, err)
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

func TestMustParse(t *testing.T) {
	t.Parallel()

	e := MustParse("name eq 'John'")
	if e == nil || e.String() != "(name eq 'John')" {
		t.Fatalf("MustParse() = %v, want (name eq 'John')", e)
	}
}

func TestMustParseInvalidInput(t *testing.T) {
	t.Parallel()

	defer func() {
		r := recover()

		err, ok := r.(error)
		if !ok {
			t.Fatalf("MustParse() panic = %v, want *ParseError", r)
		}

		var parseErr *ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("MustParse() panic = %v, want *ParseError", r)
		}
	}()

	MustParse("name eq")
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

func TestParseRequiresSpacesAroundOperators(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"no space after eq":   "name eq'John'",
		"no space before eq":  "nameeq 'John'",
		"no space after and":  "name eq 'John'and surname eq 'Doe'",
		"no space before and": "name eq 'John' andsurname eq 'Doe'",
		"no space after not":  "not(name eq 1)",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := Parse(input); err == nil {
				t.Errorf("Parse(%q) succeeded, want an error", input)
			}
		})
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
		input string
		want  ParseError
	}{
		"identifier cannot be a value": {
			input: "name eq value",
			want: ParseError{
				Column: 9, Offset: 8,
				Message:  "unexpected character 'v'; expected a single quote, 'null', an integer",
				Expected: []string{`" "`, `"'"`, `"-"`, `"null"`, "[0-9]"},
			},
		},
		"null cannot use ordering comparison": {
			input: "name gt null",
			want: ParseError{
				Column: 9, Offset: 8,
				Message: "'null' cannot be used with comparison operator",
			},
		},
		"null comparison in nested expression": {
			input: "name eq 'José' and (age le null)",
			want: ParseError{
				Column: 28, Offset: 28,
				Message: "'null' cannot be used with comparison operator",
			},
		},
		"null ordering after spaces": {
			input: "  age   ge   null",
			want: ParseError{
				Column: 14, Offset: 13,
				Message: "'null' cannot be used with comparison operator",
			},
		},
		"bare value is not an expression": {
			input: "null",
			want: ParseError{
				Column: 5, Offset: 4,
				Message:  "unexpected end of input",
				Expected: []string{"[A-Za-z0-9_.-]"},
			},
		},
		"grouped bare value is not an expression": {
			input: "(null)",
			want: ParseError{
				Column: 6, Offset: 5,
				Message:  "unexpected character ')'",
				Expected: []string{"[A-Za-z0-9_.-]"},
			},
		},
		"bare null with leading spaces": {
			input: "  null ",
			want: ParseError{
				Column: 7, Offset: 6,
				Message:  "unexpected character ' '",
				Expected: []string{"[A-Za-z0-9_.-]"},
			},
		},
		"left side must be an identifier": {
			input: "1 gt 2",
			want: ParseError{
				Column:   1,
				Message:  "unexpected character '1'; expected '(', 'not', an identifier, end of input",
				Expected: []string{`" "`, `"("`, `"not"`, "[A-Za-z_]", "EOF"},
			},
		},
		"string cannot be left side": {
			input: "'name' eq 'John'",
			want: ParseError{
				Column:   1,
				Message:  `unexpected character '\''; expected '(', 'not', an identifier, end of input`,
				Expected: []string{`" "`, `"("`, `"not"`, "[A-Za-z_]", "EOF"},
			},
		},
		"missing closing parenthesis": {
			input: "(name eq 1",
			want: ParseError{
				Column: 11, Offset: 10,
				Message:  "unexpected end of input; expected ')', an integer",
				Expected: []string{`" "`, `")"`, "[0-9]"},
			},
		},
		"unexpected trailing token": {
			input: "name eq 1 @",
			want: ParseError{
				Column: 11, Offset: 10,
				Message:  "unexpected character '@'; expected a logical operator ('and' or 'or'), end of input",
				Expected: []string{`" "`, `"and"`, `"or"`, "EOF"},
			},
		},
		"unknown comparison operator": {
			input: "name is null",
			want: ParseError{
				Column: 6, Offset: 5,
				Message:  "unexpected character 'i'; expected a comparison operator (eq, ne, gt, ge, lt, or le)",
				Expected: []string{`" "`, `"eq"`, `"ge"`, `"gt"`, `"le"`, `"lt"`, `"ne"`},
			},
		},
		"not cannot be used as comparison operator": {
			input: "name not null",
			want: ParseError{
				Column: 6, Offset: 5,
				Message:  "unexpected character 'n'; expected a comparison operator (eq, ne, gt, ge, lt, or le)",
				Expected: []string{`" "`, `"eq"`, `"ge"`, `"gt"`, `"le"`, `"lt"`, `"ne"`},
			},
		},
		"missing comparison value": {
			input: "name eq",
			want: ParseError{
				Column: 8, Offset: 7,
				Message:  "unexpected end of input",
				Expected: []string{`" "`},
			},
		},
		"unterminated string": {
			input: "name eq 'John",
			want: ParseError{
				Column: 14, Offset: 13,
				Message:  "unexpected end of input; expected a single quote",
				Expected: []string{`"'"`, `"''"`, "."},
			},
		},
		"not cannot negate a bare value": {
			input: "not null",
			want: ParseError{
				Column: 9, Offset: 8,
				Message:  "unexpected end of input",
				Expected: []string{"[A-Za-z0-9_.-]"},
			},
		},
		"comparison value cannot be an expression": {
			input: "name eq (not null)",
			want: ParseError{
				Column: 9, Offset: 8,
				Message:  "unexpected character '('; expected a single quote, 'null', an integer",
				Expected: []string{`" "`, `"'"`, `"-"`, `"null"`, "[0-9]"},
			},
		},
		"illegal character inside identifier": {
			input: "n@me eq 'John'",
			want: ParseError{
				Column: 2, Offset: 1,
				Message:  "unexpected character '@'",
				Expected: []string{`" "`, "[A-Za-z0-9_.-]"},
			},
		},
		"minus sign requires digits": {
			input: "name eq -",
			want: ParseError{
				Column: 10, Offset: 9,
				Message:  "unexpected end of input; expected an integer",
				Expected: []string{"[0-9]"},
			},
		},
		"missing right side after and": {
			input: "name eq 1 and",
			want: ParseError{
				Column: 14, Offset: 13,
				Message:  "unexpected end of input",
				Expected: []string{`" "`},
			},
		},
		"extra closing parenthesis": {
			input: "(name eq 1))",
			want: ParseError{
				Column: 12, Offset: 11,
				Message:  "unexpected character ')'; expected end of input",
				Expected: []string{`" "`, "EOF"},
			},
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

			if diff := cmp.Diff(tt.want, *parseErr); diff != "" {
				t.Errorf("ParseError mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
