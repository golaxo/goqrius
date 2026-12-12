#!/bin/sh
set -eu

go run github.com/mna/pigeon@v1.3.0 -o parser_generated.go grammar.peg
sed \
  -e 's/ParseFile/parseFileRaw/g' \
  -e 's/ParseReader/parseReaderRaw/g' \
  -e 's/Parse(/parseRaw(/g' \
  -e 's@// Parse parses@// parseRaw parses@g' \
  parser_generated.go > parser_generated.go.tmp
mv parser_generated.go.tmp parser_generated.go
