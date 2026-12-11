package goqrius

import (
	"fmt"
	"slices"
)

var _ error = new(PolicyError)
var _ error = new(KeyNotAllowedError)

type (
	// Policy is a function that takes a node and
	// returns an error if the node is not allowed by the policy
	Policy func(n Node) error

	PolicyError struct {
		violations []error
	}

	KeyNotAllowedError struct {
		// Key of the policy that was violated
		Key string
		// Position of the key in the input string
		Position int
	}
)

// AllowAll returns a policy that allows all nodes.
func AllowAll() Policy {
	return func(n Node) error {
		return nil
	}
}

// AllowedKeys returns a policy that allows only the specified keys in filter expressions.
func AllowedKeys(keys []string) Policy {
	return func(n Node) error {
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

// NotAllowedKeys returns a policy that disallows the specified keys in filter expressions.
func NotAllowedKeys(keys []string) Policy {
	return func(n Node) error {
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

func (p PolicyError) Error() string {
	return fmt.Sprintf("Policy violations: %+v", p.violations)
}

func (k KeyNotAllowedError) Error() string {
	return fmt.Sprintf("Key %s (at position %d) is not allowed", k.Key, k.Position)
}
