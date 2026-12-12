package goqrius

import (
	"fmt"
	"slices"
)

var (
	_ error = new(PolicyError)
	_ error = new(KeyNotAllowedError)
)

type (
	// Policy is a function that takes a node and
	// returns an error if the node is not allowed by the policy.
	Policy func(n Expression) error

	// PolicyError is an error that indicates a policy violation.
	PolicyError struct {
		ValidationErrors []error
	}

	// KeyNotAllowedError is an error that indicates a key in a filter expression
	// is not allowed by the policy.
	KeyNotAllowedError struct {
		// Key of the policy that was violated
		Key string
		// Position of the key in the input string
		Position int
	}
)

// Validate traverses the expression tree and applies the policy to each node.
// It returns a PolicyError containing all violations, or nil if there are none.
// It does not stop after the first violation, but continues to check all nodes in the tree.
func Validate(n Expression, policy Policy) error {
	var violations []error
	// traverse the expression tree and apply the policy to each node
	var traverse func(n Expression)

	traverse = func(n Expression) {
		if n == nil {
			return
		}

		if err := policy(n); err != nil {
			violations = append(violations, err)
		}

		switch node := n.(type) {
		case *AndExpr:
			traverse(node.Left)
			traverse(node.Right)
		case *OrExpr:
			traverse(node.Left)
			traverse(node.Right)
		case *NotExpr:
			traverse(node.Right)
		case *FilterExpr:
			traverse(node.Left)
			traverse(node.Right)
		case *Identifier, *IntegerLiteral, *Null, *StringLiteral:
			// leaf nodes, do nothing
		default:
			panic(fmt.Sprintf("unknown node type: %T", n))
		}
	}

	traverse(n)

	if len(violations) == 0 {
		return nil
	}

	return PolicyError{ValidationErrors: violations}
}

// AllowAll returns a policy that allows all nodes.
func AllowAll() Policy {
	return func(n Expression) error {
		return nil
	}
}

// AllowedKeys returns a policy that allows only the specified keys in filter expressions.
func AllowedKeys(keys ...string) Policy {
	return func(n Expression) error {
		fe, ok := n.(*FilterExpr)
		if !ok {
			return nil
		}

		if !slices.Contains(keys, fe.Left.Value) {
			return KeyNotAllowedError{
				Key:      fe.Left.Value,
				Position: fe.Left.Position,
			}
		}

		return nil
	}
}

// DenyKeys returns a policy that disallows the specified keys in filter expressions.
func DenyKeys(keys ...string) Policy {
	return func(n Expression) error {
		fe, ok := n.(*FilterExpr)
		if !ok {
			return nil
		}

		if slices.Contains(keys, fe.Left.Value) {
			return KeyNotAllowedError{
				Key:      fe.Left.Value,
				Position: fe.Left.Position,
			}
		}

		return nil
	}
}

// Error returns a string representation of the PolicyError.
func (p PolicyError) Error() string {
	return fmt.Sprintf("Validation Errors: %+v", p.ValidationErrors)
}

// Unwrap returns the individual policy violations.
func (p PolicyError) Unwrap() []error {
	return p.ValidationErrors
}

// Error returns a string representation of the KeyNotAllowedError.
func (k KeyNotAllowedError) Error() string {
	return fmt.Sprintf("Key %q (at position %d) is not allowed", k.Key, k.Position)
}
