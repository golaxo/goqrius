package goqrius

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestValidateTraversal(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input string
		want  []string
	}{
		"empty expression": {},
		"string filter": {
			input: "name eq 'John'",
			want:  []string{"*goqrius.FilterExpr:(name eq 'John')", "*goqrius.Identifier:name", "*goqrius.StringLiteral:'John'"},
		},
		"integer filter": {
			input: "age ge 18",
			want:  []string{"*goqrius.FilterExpr:(age ge 18)", "*goqrius.Identifier:age", "*goqrius.IntegerLiteral:18"},
		},
		"null filter": {
			input: "deleted eq null",
			want:  []string{"*goqrius.FilterExpr:(deleted eq null)", "*goqrius.Identifier:deleted", "*goqrius.Null:null"},
		},
		"nested logical expressions": {
			input: "name eq 'John' and (age ge 18 or not deleted eq null)",
			want: []string{
				"*goqrius.AndExpr:((name eq 'John') and ((age ge 18) or (not (deleted eq null))))",
				"*goqrius.FilterExpr:(name eq 'John')", "*goqrius.Identifier:name", "*goqrius.StringLiteral:'John'",
				"*goqrius.OrExpr:((age ge 18) or (not (deleted eq null)))",
				"*goqrius.FilterExpr:(age ge 18)", "*goqrius.Identifier:age", "*goqrius.IntegerLiteral:18",
				"*goqrius.NotExpr:(not (deleted eq null))",
				"*goqrius.FilterExpr:(deleted eq null)", "*goqrius.Identifier:deleted", "*goqrius.Null:null",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expr, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.input, err)
			}

			var visited []string

			got := Validate(expr, func(n Expression) error {
				visited = append(visited, fmt.Sprintf("%T:%s", n, n.String()))

				return nil
			})

			if !slices.Equal(visited, tt.want) {
				t.Errorf("visited nodes = %v, want %v", visited, tt.want)
			}

			if got != nil {
				t.Errorf("Validate() = %v, want nil", got)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input  string
		policy Policy
		want   []error
	}{
		"allow all empty expression": {policy: AllowAll()},
		"allow all nested expression": {
			input:  "name eq 'John' and (age ge 18 or not deleted eq null)",
			policy: AllowAll(),
		},
		"allowed keys all match": {
			input:  "name eq 'John' and age ge 18",
			policy: AllowedKeys("name", "age"),
		},
		"allowed keys rejects missing key": {
			input:  "name eq 'John' and age ge 18",
			policy: AllowedKeys("name"),
			want:   []error{KeyNotAllowedError{Key: "age", Position: 19}},
		},
		"allowed keys empty rejects every filter": {
			input:  "name eq null or age eq 1",
			policy: AllowedKeys(),
			want: []error{
				KeyNotAllowedError{Key: "name", Position: 0},
				KeyNotAllowedError{Key: "age", Position: 16},
			},
		},
		"allowed keys case sensitive": {
			input:  "Name eq 1",
			policy: AllowedKeys("name"),
			want:   []error{KeyNotAllowedError{Key: "Name", Position: 0}},
		},
		"allowed keys nested and repeated violations": {
			input:  "name eq 1 or (not secret eq null and secret eq 'x')",
			policy: AllowedKeys("name"),
			want: []error{
				KeyNotAllowedError{Key: "secret", Position: 18},
				KeyNotAllowedError{Key: "secret", Position: 37},
			},
		},
		"disallowed keys no matches": {
			input:  "name eq 'John' and age ge 18",
			policy: NotAllowedKeys("secret"),
		},
		"disallowed keys empty permits all": {
			input:  "name eq null or age eq 1",
			policy: NotAllowedKeys(),
		},
		"disallowed keys rejects matches": {
			input:  "name eq null or age eq 1",
			policy: NotAllowedKeys("name", "age"),
			want: []error{
				KeyNotAllowedError{Key: "name", Position: 0},
				KeyNotAllowedError{Key: "age", Position: 16},
			},
		},
		"disallowed keys case sensitive": {
			input:  "Name eq 1",
			policy: NotAllowedKeys("name"),
		},
		"disallowed keys nested and repeated violations": {
			input:  "name eq 1 or (not secret eq null and secret eq 'x')",
			policy: NotAllowedKeys("secret"),
			want: []error{
				KeyNotAllowedError{Key: "secret", Position: 18},
				KeyNotAllowedError{Key: "secret", Position: 37},
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expr, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.input, err)
			}

			got := Validate(expr, tt.policy)
			if len(tt.want) == 0 {
				if got != nil {
					t.Errorf("Validate() = %v, want nil", got)
				}

				return
			}

			var policyErr PolicyError
			if !errors.As(got, &policyErr) {
				t.Fatalf("Validate() error = %v (%T), want PolicyError", got, got)
			}

			//nolint:testcomments // bug
			if diff := cmp.Diff(tt.want, policyErr.ValidationErrors); diff != "" {
				t.Errorf("Validate() ValidationErrors mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateCollectsPolicyErrors(t *testing.T) {
	t.Parallel()

	rootErr := errors.New("root rejected")
	leftErr := errors.New("left rejected")
	rightErr := errors.New("right rejected")

	tests := map[string]struct {
		rejectRoot  bool
		rejectLeft  bool
		rejectRight bool
		want        []error
	}{
		"no violations": {},
		"parent and descendants": {
			rejectRoot: true, rejectLeft: true, rejectRight: true,
			want: []error{rootErr, leftErr, rightErr},
		},
		"descendants only": {
			rejectLeft: true, rejectRight: true,
			want: []error{leftErr, rightErr},
		},
		"right descendant only": {
			rejectRight: true,
			want:        []error{rightErr},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const input = "left eq 1 and not right eq 2"

			expr, err := Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", input, err)
			}

			got := Validate(expr, func(n Expression) error {
				switch node := n.(type) {
				case *AndExpr:
					if tt.rejectRoot {
						return rootErr
					}
				case *Identifier:
					if node.Value == "left" && tt.rejectLeft {
						return leftErr
					}

					if node.Value == "right" && tt.rejectRight {
						return rightErr
					}
				}

				return nil
			})
			if len(tt.want) == 0 {
				if got != nil {
					t.Errorf("Validate() = %v, want nil", got)
				}

				return
			}

			var policyErr PolicyError
			if !errors.As(got, &policyErr) {
				t.Fatalf("Validate() error = %v (%T), want PolicyError", got, got)
			}

			if !slices.Equal(policyErr.ValidationErrors, tt.want) {
				t.Errorf("ValidationErrors = %v, want original errors %v in order", policyErr.ValidationErrors, tt.want)
			}
		})
	}
}

func TestPolicyErrorUnwrap(t *testing.T) {
	t.Parallel()

	first := errors.New("first violation")
	second := errors.New("second violation")
	tests := map[string]struct {
		policy Policy
		check  func(t *testing.T, err error)
	}{
		"finds individual errors": {
			policy: func(n Expression) error {
				if node, ok := n.(*Identifier); ok {
					switch node.Value {
					case "name":
						return first
					case "age":
						return second
					}
				}

				return nil
			},
			check: func(t *testing.T, err error) {
				t.Helper()

				for _, want := range []error{first, second} {
					if !errors.Is(err, want) {
						t.Errorf("errors.Is(%v, %v) = false, want true", err, want)
					}
				}

				if errors.Is(err, errors.New("unrelated")) {
					t.Errorf("errors.Is(%v, unrelated error) = true, want false", err)
				}
			},
		},
		"finds individual error type": {
			policy: AllowedKeys("name"),
			check: func(t *testing.T, err error) {
				t.Helper()

				var keyErr KeyNotAllowedError
				if !errors.As(err, &keyErr) {
					t.Fatalf("errors.As(%v, *KeyNotAllowedError) = false, want true", err)
				}

				if want := (KeyNotAllowedError{Key: "age", Position: 14}); keyErr != want {
					t.Errorf("key error = %+v, want %+v", keyErr, want)
				}
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const input = "name eq 1 and age eq 2"

			expr, err := Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", input, err)
			}

			err = Validate(expr, tt.policy)
			if err == nil {
				t.Fatal("Validate() = nil, want policy violations")
			}

			tt.check(t, err)
		})
	}
}

func TestKeyPoliciesIgnoreNonFilterNodes(t *testing.T) {
	t.Parallel()

	policies := map[string]Policy{
		"allow all":        AllowAll(),
		"allowed keys":     AllowedKeys("name"),
		"disallowed keys":  NotAllowedKeys("name"),
		"empty allow list": AllowedKeys(),
	}

	for name, policy := range policies {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const input = "name eq 'name' and (other eq 1 or not deleted eq null)"

			expr, err := Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", input, err)
			}

			visited := make(map[string]bool)

			got := Validate(expr, func(n Expression) error {
				if _, ok := n.(*FilterExpr); ok {
					return nil
				}

				visited[fmt.Sprintf("%T", n)] = true

				return policy(n)
			})
			if got != nil {
				t.Errorf("Validate = %v, want none", got)
			}

			for _, nodeType := range []string{
				"*goqrius.Identifier", "*goqrius.IntegerLiteral", "*goqrius.StringLiteral", "*goqrius.Null",
				"*goqrius.AndExpr", "*goqrius.OrExpr", "*goqrius.NotExpr",
			} {
				if !visited[nodeType] {
					t.Errorf("did not visit %s", nodeType)
				}
			}
		})
	}
}

func TestPolicyErrorMessages(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		err  error
		want string
	}{
		"no violations": {err: PolicyError{}, want: "Validation Errors: []"},
		"key not allowed": {
			err:  KeyNotAllowedError{Key: "secret", Position: 12},
			want: `Key "secret" (at position 12) is not allowed`,
		},
		"multiple violations": {
			err: PolicyError{ValidationErrors: []error{
				KeyNotAllowedError{Key: "secret", Position: 12},
				KeyNotAllowedError{Key: "age", Position: 25},
			}},
			want: `Validation Errors: [Key "secret" (at position 12) is not allowed Key "age" (at position 25) is not allowed]`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
