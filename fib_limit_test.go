package main

import (
	"math/big"
	"testing"
)

func TestLimitBoundary(t *testing.T) {
	tests := []struct {
		name  string
		limit string
		count int
		last  string
		size  int
	}{
		{name: "ceiling on a term", limit: "34", count: 20, last: "34", size: 10},
		{name: "ceiling between terms", limit: "33", count: 20, last: "21", size: 9},
		{name: "million ceiling", limit: "1000000", count: 40, last: "832040", size: 31},
		{name: "no terms requested", limit: "100", count: 0, last: "", size: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			limit, err := ParseLimit(tc.limit)
			if err != nil {
				t.Fatalf("ParseLimit(%q): %v", tc.limit, err)
			}
			terms, err := NewSequence(limit).Generate(tc.count)
			if err != nil {
				t.Fatalf("Generate(%d): %v", tc.count, err)
			}
			if len(terms) != tc.size {
				t.Fatalf("term count = %d, want %d", len(terms), tc.size)
			}
			if tc.size == 0 {
				return
			}
			if got := terms[len(terms)-1].String(); got != tc.last {
				t.Fatalf("last term = %s, want %s", got, tc.last)
			}
		})
	}
}

func TestLimitIsCopied(t *testing.T) {
	ceiling := big.NewInt(10)
	seq := NewSequence(ceiling)
	ceiling.SetInt64(0)
	terms, err := seq.Generate(10)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(terms) != 7 {
		t.Fatalf("term count = %d, want 7", len(terms))
	}
}
