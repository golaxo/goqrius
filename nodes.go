package goqrius

import (
	"fmt"
	"strings"
)

// FilterOperator is the type of filter operator.
type FilterOperator string

// NULL is the string representation of a null value in a filter expression.
const NULL = "null"

// Filter operators, used by the external libraries to compare operators.
const (
	// Eq is the equality operator.
	Eq FilterOperator = "eq"
	// NotEq is the inequality operator.
	NotEq FilterOperator = "ne"
	// GreaterThan is the greater than operator.
	GreaterThan FilterOperator = "gt"
	// GreaterThanOrEqual is the greater than or equal operator.
	GreaterThanOrEqual FilterOperator = "ge"
	// LessThan is the less than operator.
	LessThan FilterOperator = "lt"
	// LessThanOrEqual is the less than or equal operator.
	LessThanOrEqual FilterOperator = "le"
)

var (
	_ LogicalOperator = new(AndExpr)
	_ LogicalOperator = new(OrExpr)
	_ LogicalOperator = new(NotExpr)
	_ Value           = new(IntegerLiteral)
	_ Value           = new(Null)
	_ Value           = new(StringLiteral)
)

type (
	// Node is a marker interface to group tokens.
	Node interface {
		String() string
	}

	// Expression is a marker interface to indicate that the node is an expression.
	Expression interface {
		Node
		expressionNode()
	}

	// LogicalOperator is a marker interface to indicate that the node is a logical operator:
	// and, or and not.
	LogicalOperator interface {
		logicalOperatorExpression()
	}

	// Value is a marker interface to indicate that the node is a value, e.g., null, 'John', 5, etc.
	Value interface {
		Expression
		valueNode()
	}

	// AndExpr and concatenates FilterExpr.
	AndExpr struct {
		Left  Expression
		Right Expression
	}

	// OrExpr or concatenates FilterExpr.
	OrExpr struct {
		Left  Expression
		Right Expression
	}

	// NotExpr negates an Expression.
	NotExpr struct {
		Right Expression
	}

	// FilterExpr represents a key and operator and a value in a filter clause.
	FilterExpr struct {
		Left     *Identifier
		Operator FilterOperator
		Right    Value
	}

	// Identifier is the Expression to indicate the key of a filter clause, e.g. `name`.
	Identifier struct {
		Value    string
		Position int
	}

	// IntegerLiteral is the Expression to indicate an int value of a filter clause, e.g. `1`.
	IntegerLiteral struct {
		Value string
	}

	// Null is the Expression to indicate a value that is null.
	Null struct{}

	// StringLiteral is the Expression to indicate an int value of a filter clause, e.g. `'John'`.
	StringLiteral struct {
		Value string
	}
)

// String representation of the node.
func (ae *AndExpr) String() string {
	return fmt.Sprintf("(%s and %s)", ae.Left.String(), ae.Right.String())
}
func (ae *AndExpr) expressionNode()            {}
func (ae *AndExpr) logicalOperatorExpression() {}

// String representation of the node.
func (oe *OrExpr) String() string {
	return fmt.Sprintf("(%s or %s)", oe.Left.String(), oe.Right.String())
}
func (oe *OrExpr) expressionNode()            {}
func (oe *OrExpr) logicalOperatorExpression() {}

// String representation of the node.
func (ne *NotExpr) String() string             { return fmt.Sprintf("(not %s)", ne.Right.String()) }
func (ne *NotExpr) expressionNode()            {}
func (ne *NotExpr) logicalOperatorExpression() {}

// String representation of the node.
func (ie *FilterExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", ie.Left.String(), string(ie.Operator), ie.Right.String())
}
func (ie *FilterExpr) expressionNode() {}

// String representation of the node.
func (i *Identifier) String() string  { return i.Value }
func (i *Identifier) expressionNode() {}

// String representation of the node.
func (il *IntegerLiteral) String() string  { return il.Value }
func (il *IntegerLiteral) expressionNode() {}
func (il *IntegerLiteral) valueNode()      {}

// String representation of the node.
func (n *Null) String() string  { return NULL }
func (n *Null) expressionNode() {}
func (n *Null) valueNode()      {}

// String representation of the node.
func (sl *StringLiteral) String() string  { return "'" + strings.ReplaceAll(sl.Value, "'", "''") + "'" }
func (sl *StringLiteral) expressionNode() {}
func (sl *StringLiteral) valueNode()      {}
