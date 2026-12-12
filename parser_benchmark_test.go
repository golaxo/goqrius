package goqrius

import (
	"strings"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	tests := map[string]struct {
		input   string
		wantErr bool
	}{
		"simple": {
			input: "name eq 'John'",
		},
		"escaped string": {
			input: "name eq 'O''Brien'",
		},
		"mixed operators": {
			input: "name eq 'John' or (age ge 18 and not deleted eq null)",
		},
		"nested": {
			input: strings.Repeat("(", 50) + "age gt 18" + strings.Repeat(")", 50),
		},
		"long expression": {
			input: strings.Repeat("age gt 18 and ", 49) + "age gt 18",
		},
		"long string": {
			input: "name eq '" + strings.Repeat("a", 1024) + "'",
		},
		"invalid syntax": {
			input:   "name eq 'John' and age gt",
			wantErr: true,
		},
		"invalid comparison": {
			input:   "name gt null",
			wantErr: true,
		},
	}

	for name, tt := range tests {
		b.Run(name, func(b *testing.B) {
			stats := Stats{}

			_, errRaw := parseRaw("", []byte(tt.input), Statistics(&stats, "no match"))
			if (errRaw != nil) != tt.wantErr {
				b.Fatalf("parseRaw(%q) error = %v, want error %t", tt.input, errRaw, tt.wantErr)
			}

			b.ReportAllocs()
			b.SetBytes(int64(len(tt.input)))

			for b.Loop() {
				_, err := Parse(tt.input)
				if (err != nil) != tt.wantErr {
					b.Fatalf("Parse(%q) error = %v, want error %t", tt.input, err, tt.wantErr)
				}
			}

			b.ReportMetric(float64(stats.ExprCnt), "parser-exprs/op")
		})
	}
}
