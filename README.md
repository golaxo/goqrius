# GoQrius

[![version](https://img.shields.io/github/v/release/golaxo/goqrius)](https://img.shields.io/github/v/release/golaxo/goqrius)
[![CI](https://github.com/golaxo/goqrius/actions/workflows/ci.yml/badge.svg)](https://github.com/golaxo/goqrius/actions/workflows/ci.yml)
[![PR checks](https://github.com/golaxo/goqrius/actions/workflows/pr-checks.yml/badge.svg)](https://github.com/golaxo/goqrius/actions/workflows/pr-checks.yml)

> [!WARNING]
> GoQrius is under heavy development.

A powerful `filter` query parameter implementation based on [Microsoft API Guidelines][api-guidelines]
and [OData filter][odata-filter]
for filtering and querying data with expressive syntax.

> [!NOTE]
> This repository only contains the lexer-parser.
>
> To check the current data-layer implementations, check [Implementations](#-implementations).

## 🚀 Features

GoQrius provides a comprehensive set of logical operators for building complex filter expressions:

### Comparison Operators

- `eq`: to check for equality, e.g. `name eq 'John'`.
- `ne`: to check not equality, e.g. `name ne 'John'`.
- `gt`: to check greater than, e.g. `age gt 18`.
- `ge`: to check greater than or equal, e.g. `age ge 18`.
- `lt`: to check lower than, e.g. `age lt 21`.
- `le`: to check lower than or equal, e.g. `age le 21`.

### Logical Operators

- `not`: to negate the next check, e.g. `not name eq 'John'`.
- `and`: to AND concatenate conditions, e.g. `name eq 'John' and age gt 18`
- `or`: to OR concatenate conditions, e.g. `age le 18 or age ge 65`

## 📚 Examples

Imagine the following users

| Id | Name   | Surname | Age  | Email                     |
|----|--------|---------|------|---------------------------|
| 1  | John   | Doe     | 20   | <john.doe@example.com>    |
| 2  | Jane   | Doe     | 10   |                           |
| 3  | Alice  | Smith   | 66   | <alice.smith@example.com> |
| 4  | Bob    | Smith   | 30   |                           |

Then it's expected to filter the following conditions:

| Filter                    |      John(1)       |      Jane(2)       |      Alice(3)      |       Bob(4)       |
|---------------------------|:------------------:|:------------------:|:------------------:|:------------------:|
| `name eq 'John'`          | :white_check_mark: |        :x:         |        :x:         |        :x:         |
| `name ne 'John'`          |        :x:         | :white_check_mark: | :white_check_mark: | :white_check_mark: |
| `not name eq 'John'`      |        :x:         | :white_check_mark: | :white_check_mark: | :white_check_mark: |
| `age gt 18 and age lt 65` | :white_check_mark: |        :x:         |        :x:         | :white_check_mark: |
| `age le 18 or age gt 65`  |        :x:         | :white_check_mark: | :white_check_mark: |        :x:         |
| `email eq null`           |        :x:         | :white_check_mark: |        :x:         | :white_check_mark: |

## Policies

Policies validate a parsed expression before it is used. `Validate` visits every node,
collects all policy violations, and returns `nil` if there are none.

The built-in policies are:

- `AllowKeys("name", "age")`: allow only the specified filter keys. An empty list rejects every filter key.
- `DenyKeys("password")`: reject the specified filter keys. An empty list allows every filter key.
- `AllowAll()`: allow every node.

Key matching is case-sensitive. A rejected key produces a `KeyNotAllowedError` containing
the key and its position in the input.

```go
import (
    "errors"
    "fmt"

    "github.com/golaxo/goqrius"
)

func validateFilter(input string) error {
    expr, err := goqrius.Parse(input)
    if err != nil {
        return err
    }

    if err := goqrius.Validate(expr, goqrius.AllowKeys("name", "age")); err != nil {
        var keyErr goqrius.KeyNotAllowedError
        if errors.As(err, &keyErr) {
            fmt.Printf("Disallowed key %q at position %d\n", keyErr.Key, keyErr.Position)
        }
        return err
    }
    return nil
}
```

Validation errors are returned as a `PolicyError`; use `errors.As` to access its
`ValidationErrors` slice. `errors.Is` and `errors.As` also inspect the individual
violations directly. If several violations match, `errors.As` returns the first.

For custom rules, a `Policy` is a function that receives each expression node and
returns an error when that node is not allowed. For example, to reject `not`:

```go
noNot := func(n goqrius.Expression) error {
    if _, ok := n.(*goqrius.NotExpr); ok {
        return errors.New("not is not allowed")
    }
    return nil
}

err := goqrius.Validate(expr, noNot)
```

## Grammar

The filter-expression grammar is defined in [`grammar.ebnf`](grammar.ebnf), using
the [egg EBNF dialect][egg]. The lexer and parser in `parser_generated.go` are
generated from this grammar. After changing it, run `go generate ./...` with
Go 1.25 or newer and commit the regenerated file. `parser.go` converts the
generated syntax tree to the public AST and checks required spaces and null
comparisons.

Identifiers and keywords are case-sensitive, identifiers are matched as whole
tokens, and only ASCII spaces are accepted as spacing.

String values are enclosed in single quotes. Double an apostrophe to include it
in a value: `name eq 'O''Brien'` parses to the value `O'Brien`. Calling `String`
on the expression escapes apostrophes in the same way.

At least one space must separate operators from adjacent tokens: comparison
operators (`eq`, `ne`, `gt`, `ge`, `lt`, `le`) and binary logical operators
(`and`, `or`) require spaces on both sides, while unary `not` requires a space
after it.

`Parse` does not impose resource limits. For untrusted filters, use
`ParseWithLimits` and choose limits appropriate for the application:

```go
expr, err := goqrius.ParseWithLimits(filter, goqrius.ParseLimits{
    MaxInputBytes:  4096,
})
```

Zero means unlimited. `MaxInputBytes` counts bytes; exceeding the limit returns
a `*ParseLimitError`. The previous `MaxExpressions` limit was removed because
egg's predictive parser does not expose a parsing-work limit. Limit input bytes
for untrusted filters and bound downstream processing as appropriate.

Syntax errors are returned as `*ParseError`, with a human-readable `Message`
and byte `Offset`. Error messages and positions can differ from earlier versions.

Run parser benchmarks with `go test -run '^$' -bench '^BenchmarkParse$' -benchmem`.

## 🔧 Implementations

GoQrius is designed to be easily integrated into your REST API endpoints.
By using:

```go
filter := "name eq 'John'" // e.g. value retrieved from a query parameter.
e, err := goqrius.Parse(filter)
if err != nil {
 ...
}
...
```

You get the GoQrius expression that can be transformed to a filtering clause in your data layer.

The current data layers implementations for GoQrius are:

- [GormGoQrius](https://github.com/golaxo/gormgoqrius)

[api-guidelines]: https://github.com/microsoft/api-guidelines/blob/vNext/graph/Guidelines-deprecated.md#971-filter-operations
[egg]: https://pkg.go.dev/modernc.org/egg
[odata-filter]: https://www.odata.org/getting-started/basic-tutorial/#filter
