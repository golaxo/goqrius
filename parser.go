package goqrius

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"modernc.org/scanner"
)

type syntaxNode struct {
	symbol   grammarSymbol
	token    scanner.Token
	children []syntaxNode
}

//nolint:gocognit // Encoding, generated-parser, and tree errors are handled separately.
func parseInput(input string) (Expression, error) {
	if !utf8.ValidString(input) {
		for offset, r := range input {
			if r == utf8.RuneError {
				_, size := utf8.DecodeRuneInString(input[offset:])
				if size == 1 {
					return nil, inputError(input, offset, "invalid encoding")
				}
			}
		}
	}

	p := &grammarParser{}

	tree, err := p.Parse("", []byte(input))
	if err != nil {
		var list scanner.ErrList
		if errors.As(err, &list) && len(list) > 0 {
			return nil, inputError(input, list[0].Pos.Offset, list[0].Err.Error())
		}

		return nil, fmt.Errorf("generated parser: %w", err)
	}

	if spacingErr := validateSpacing(p, input); spacingErr != nil {
		return nil, spacingErr
	}

	root, rest, err := readSyntaxTree(p, tree)
	if err != nil {
		return nil, err
	}

	if len(rest) != 0 || root.symbol != grammarInput {
		return nil, errors.New("generated parser returned an invalid input tree")
	}

	if len(root.children) == 1 && root.children[0].symbol == grammarTOK_EOF {
		//nolint:nilnil // Space-only input represents no expression.
		return nil, nil
	}

	if len(root.children) != 2 || root.children[1].symbol != grammarTOK_EOF {
		return nil, errors.New("generated parser returned an invalid input tree")
	}

	return buildExpression(root.children[0], input)
}

func inputError(input string, offset int, message string) *ParseError {
	if offset < 0 || offset > len(input) {
		offset = 0
	}

	start := strings.LastIndex(input[:offset], "\n") + 1

	return &ParseError{
		Column: utf8.RuneCountInString(input[start:offset]) + 1,
		Offset: offset, Message: message,
	}
}

func validateSpacing(p *grammarParser, input string) error {
	for i := range p.sc.Len() {
		tok := p.Token(int32(i))

		symbol := grammarSymbol(tok.Ch)
		//nolint:exhaustive // Only operators require spacing checks.
		switch symbol {
		case grammarTOK_and, grammarTOK_or, grammarTOK_eq, grammarTOK_ne,
			grammarTOK_gt, grammarTOK_ge, grammarTOK_lt, grammarTOK_le, grammarTOK_not:
			if symbol != grammarTOK_not && tok.Sep() == "" {
				return inputError(input, tok.Position().Offset, "space required before operator")
			}

			if i+1 >= p.sc.Len() || p.Token(int32(i+1)).Sep() == "" {
				return inputError(input, tok.Position().Offset+len(tok.Src()), "space required after operator")
			}
		default:
			// Other tokens have no spacing requirements.
		}
	}

	return nil
}

func readSyntaxTree(p *grammarParser, tree []int32) (syntaxNode, []int32, error) {
	if len(tree) == 0 {
		return syntaxNode{}, nil, errors.New("generated parser returned a truncated tree")
	}

	if tree[0] >= 0 {
		if int(tree[0]) >= p.sc.Len() {
			return syntaxNode{}, nil, errors.New("generated parser returned an invalid token index")
		}

		tok := p.Token(tree[0])

		return syntaxNode{symbol: grammarSymbol(tok.Ch), token: tok}, tree[1:], nil
	}

	if len(tree) < 2 || tree[1] < 0 || int(tree[1]) > len(tree)-2 {
		return syntaxNode{}, nil, errors.New("generated parser returned an invalid node")
	}

	node := syntaxNode{symbol: grammarSymbol(-tree[0])}
	children := tree[2 : 2+tree[1]]
	rest := tree[2+tree[1]:]

	for len(children) > 0 {
		child, remaining, err := readSyntaxTree(p, children)
		if err != nil {
			return syntaxNode{}, nil, err
		}

		node.children = append(node.children, child)
		children = remaining
	}

	return node, rest, nil
}

//nolint:gocognit // Each generated expression node has a distinct tree shape.
func buildExpression(node syntaxNode, input string) (Expression, error) {
	//nolint:exhaustive // Only expression nodes can be converted here.
	switch node.symbol {
	case grammarOrExpr, grammarAndExpr:
		if len(node.children) == 0 || len(node.children)%2 == 0 {
			break
		}

		expression, err := buildExpression(node.children[0], input)
		if err != nil {
			return nil, err
		}

		for i := 1; i < len(node.children); i += 2 {
			right, rightErr := buildExpression(node.children[i+1], input)
			if rightErr != nil {
				return nil, rightErr
			}

			switch {
			case node.symbol == grammarOrExpr && node.children[i].symbol == grammarTOK_or:
				expression = &OrExpr{Left: expression, Right: right}
			case node.symbol == grammarAndExpr && node.children[i].symbol == grammarTOK_and:
				expression = &AndExpr{Left: expression, Right: right}
			default:
				return nil, errors.New("generated parser returned an invalid logical operator")
			}
		}

		return expression, nil
	case grammarNotExpr:
		if len(node.children) == 1 {
			return buildExpression(node.children[0], input)
		}

		if len(node.children) == 2 && node.children[0].symbol == grammarTOK_not {
			right, err := buildExpression(node.children[1], input)
			if err != nil {
				return nil, err
			}

			return &NotExpr{Right: right}, nil
		}
	case grammarPrimary:
		if len(node.children) == 1 {
			return buildExpression(node.children[0], input)
		}

		if len(node.children) == 3 && node.children[0].symbol == grammarTOK_0028 &&
			node.children[2].symbol == grammarTOK_0029 {
			return buildExpression(node.children[1], input)
		}
	case grammarFilter:
		return buildFilter(node, input)
	default:
		return nil, fmt.Errorf("generated parser returned an unexpected %s node", node.symbol)
	}

	return nil, fmt.Errorf("generated parser returned an invalid %s node", node.symbol)
}

func buildFilter(node syntaxNode, input string) (Expression, error) {
	if len(node.children) != 3 || node.children[0].symbol != grammaridentifier ||
		node.children[1].symbol != grammarComparison || len(node.children[1].children) != 1 ||
		node.children[2].symbol != grammarValue || len(node.children[2].children) != 1 {
		return nil, errors.New("generated parser returned an invalid filter")
	}

	identifier := node.children[0].token
	op := FilterOperator(node.children[1].children[0].token.Src())
	valueNode := node.children[2].children[0]

	var value Value

	//nolint:exhaustive // Other symbols are invalid values.
	switch valueNode.symbol {
	case grammarTOK_null:
		if op != Eq && op != NotEq {
			return nil, inputError(input, valueNode.token.Position().Offset, "'null' cannot be used with comparison operator")
		}

		value = &Null{}
	case grammarinteger:
		value = &IntegerLiteral{Value: valueNode.token.Src()}
	case grammarstring:
		raw := valueNode.token.Src()
		value = &StringLiteral{Value: strings.ReplaceAll(raw[1:len(raw)-1], "''", "'")}
	default:
		return nil, errors.New("generated parser returned an invalid value")
	}

	return &FilterExpr{
		Left:     &Identifier{Value: identifier.Src(), Position: identifier.Position().Offset},
		Operator: op, Right: value,
	}, nil
}
