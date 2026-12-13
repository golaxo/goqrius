package goqrius

//go:generate go run modernc.org/egg@v1.6.1 -package goqrius -type grammarParser -typeprefix grammar -constprefix grammar -varprefix grammar -start Input -o parser_generated.go grammar.ebnf
//go:generate gofmt -w parser_generated.go
