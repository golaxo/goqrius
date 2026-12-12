package goqrius

//go:generate sh -c "go run github.com/mna/pigeon@v1.3.0 -o parser_generated.go grammar.peg && sed -i -E 's/\\bParseFile\\b/parseFileRaw/g; s/\\bParseReader\\b/parseReaderRaw/g; s/\\bParse\\b/parseRaw/g' parser_generated.go"
