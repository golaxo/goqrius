package goqrius

import (
	"errors"
	"strings"
	"testing"
)

func TestStringLiteralEscaping(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input string
	}{
		"empty string": {
			input: "",
		},
		"single quote": {
			input: "'",
		},
		"double single quotes": {
			input: "''",
		},
		"single quote in string": {
			input: "O'Brien",
		},
		"quoted string": {
			input: "'quoted'",
		},
		"unicode string": {
			input: "José's",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			literal := &StringLiteral{Value: tt.input}

			e, err := Parse("name eq " + literal.String())
			if err != nil {
				t.Fatal(err)
			}

			got := e.(*FilterExpr).Right.(*StringLiteral).Value
			if got != tt.input {
				t.Fatalf("decoded value = %q, want %q", got, tt.input)
			}

			if e.String() != "(name eq "+literal.String()+")" {
				t.Fatalf("unexpected expression string: %s", e)
			}
		})
	}
}

func TestParseLimits(t *testing.T) {
	t.Parallel()

	const input = "name eq 'José'"

	stats := Stats{}
	if _, err := parseRaw("", []byte(input), Statistics(&stats, "no match")); err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		limits ParseLimits
		limit  string
	}{
		"unlimited":                 {ParseLimits{}, ""},
		"byte boundary":             {ParseLimits{MaxInputBytes: uint64(len(input))}, ""},
		"byte limit exceeded":       {ParseLimits{MaxInputBytes: uint64(len(input) - 1)}, "input bytes"},
		"expression boundary":       {ParseLimits{MaxExpressions: stats.ExprCnt}, ""},
		"expression limit exceeded": {ParseLimits{MaxExpressions: stats.ExprCnt - 1}, "parser expressions"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expr, err := ParseWithLimits(input, tt.limits)
			if tt.limit == "" {
				if err != nil || expr == nil {
					t.Fatalf("ParseWithLimits() = %v, %v", expr, err)
				}

				return
			}

			var limitErr *ParseLimitError
			if expr != nil || !errors.As(err, &limitErr) || limitErr.Limit != tt.limit {
				t.Fatalf("ParseWithLimits() = %v, %v; want %s limit error", expr, err, tt.limit)
			}
		})
	}

	// A limit error takes precedence even if a semantic error was already recorded.
	_, err := ParseWithLimits(
		"name gt null and "+strings.Repeat("x eq 1 and ", 50)+"x eq 1",
		ParseLimits{MaxExpressions: 500},
	)

	var limitErr *ParseLimitError
	if !errors.As(err, &limitErr) || limitErr.Limit != "parser expressions" {
		t.Fatalf("got %v, want parser expression limit error", err)
	}
}

func TestParseErrorMessages(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input string
		want  []string
	}{
		"using is instead of eq": {
			input: "name is null",
			want:  []string{"unexpected character 'i'", "comparison operator"},
		},
		"name eq": {
			input: "name eq",
			want:  []string{"unexpected end of input", "single quote", "integer", "'null'"},
		},
		"missing single quote at the end": {
			input: "name eq 'John",
			want:  []string{"unexpected end of input", "single quote"},
		},
		"missing end parenthesis": {
			input: "(name eq 1",
			want:  []string{"unexpected end of input", "')'"},
		},
		"wrong token after filter expression": {
			input: "name eq 1 @",
			want:  []string{"unexpected character '@'", "end of input"},
		},
		"using null with gt": {
			input: "name gt null",
			want:  []string{"'null' cannot be used with comparison operator"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(tt.input)

			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("got %v, want *ParseError", err)
			}

			for _, want := range tt.want {
				if !strings.Contains(parseErr.Message, want) {
					t.Errorf("message %q does not contain %q", parseErr.Message, want)
				}
			}
		})
	}
}

func TestParseLongExpressions(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"nested parentheses": strings.Repeat("(", 200) + "name eq 1" + strings.Repeat(")", 200),
		"nested not":         strings.Repeat("not ", 200) + "name eq 1",
		"many filters":       strings.Repeat("name eq 1 and ", 400) + "name eq 1",
		"long string":        "name eq '" + strings.Repeat("a", 10000) + "'",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := Parse(input); err != nil {
				t.Fatalf("Parse() = %v", err)
			}

			if _, err := ParseWithLimits(input, ParseLimits{MaxExpressions: 100}); err == nil {
				t.Fatal("expected parser expression limit to reject long input")
			} else {
				var limitErr *ParseLimitError
				if !errors.As(err, &limitErr) {
					t.Fatalf("got %T, want *ParseLimitError", err)
				}
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	for _, input := range []string{
		"", "name eq 'O''Brien'", "name eq 'unterminated", "name eq 1 and",
		"((name eq null))", "not age gt 10", "\xff", "name eq ''''",
	} {
		f.Add(input)
	}

	f.Fuzz(func(t *testing.T, input string) {
		limits := ParseLimits{MaxInputBytes: 4096, MaxExpressions: 100000}

		e, err := ParseWithLimits(input, limits)
		if err != nil {
			var (
				syntaxErr *ParseError
				limitErr  *ParseLimitError
			)
			if !errors.As(err, &syntaxErr) && !errors.As(err, &limitErr) {
				t.Fatalf("unexpected error %T: %v", err, err)
			}

			if syntaxErr != nil && (strings.Contains(syntaxErr.Message, "runtime error:") ||
				strings.Contains(syntaxErr.Message, "interface conversion:")) {
				t.Fatalf("parser panic: %v", err)
			}

			return
		}

		if e == nil {
			return
		}

		formatted := e.String()

		roundTrip, err := ParseWithLimits(formatted, ParseLimits{MaxInputBytes: 16384, MaxExpressions: 400000})
		if err != nil {
			t.Fatalf("Parse(%q) succeeded, but formatted expression %q failed: %v", input, formatted, err)
		}

		if roundTrip == nil || roundTrip.String() != formatted {
			t.Fatalf("round trip = %v, want %q", roundTrip, formatted)
		}
	})
}
