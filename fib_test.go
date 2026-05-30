package main

import (
	"bytes"
	"math/big"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	tests := []struct {
		name    string
		count   int
		limit   string
		want    []string
		wantErr bool
	}{
		{name: "first ten terms", count: 10, want: []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}},
		{name: "zero count", count: 0, want: []string{}},
		{name: "limit stops early", count: 100, limit: "50", want: []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}},
		{name: "limit zero keeps first term", count: 5, limit: "0", want: []string{"0"}},
		{name: "negative count", count: -1, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var limit *big.Int
			if tc.limit != "" {
				parsed, err := ParseLimit(tc.limit)
				if err != nil {
					t.Fatalf("ParseLimit(%q): %v", tc.limit, err)
				}
				limit = parsed
			}
			terms, err := NewSequence(limit).Generate(tc.count)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error for a negative count")
				}
				return
			}
			if err != nil {
				t.Fatalf("Generate(%d): %v", tc.count, err)
			}
			if got, want := Render(terms, ","), strings.Join(tc.want, ","); got != want {
				t.Fatalf("terms = %q, want %q", got, want)
			}
		})
	}
}

func TestParseLimit(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "plain", raw: "50", want: "50"},
		{name: "padded", raw: " 50 ", want: "50"},
		{name: "zero", raw: "0", want: "0"},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "word", raw: "many", wantErr: true},
		{name: "empty", raw: "   ", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseLimit(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseLimit(%q) accepted a bad value", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLimit(%q): %v", tc.raw, err)
			}
			if got.String() != tc.want {
				t.Fatalf("limit = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSumAndRender(t *testing.T) {
	terms := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(1), big.NewInt(2)}
	if got := Sum(terms).String(); got != "4" {
		t.Fatalf("Sum = %s, want 4", got)
	}
	if got := Render(terms, ", "); got != "0, 1, 1, 2" {
		t.Fatalf("Render = %q", got)
	}
	if got := Render(nil, ","); got != "" {
		t.Fatalf("Render(nil) = %q, want empty", got)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{name: "default count", args: []string{"5"}, wantCode: 0, wantOut: "0 1 1 2 3\n"},
		{name: "limit stops early", args: []string{"100", "--limit", "50"}, wantCode: 0, wantOut: "0 1 1 2 3 5 8 13 21 34\n"},
		{name: "sum flag", args: []string{"4", "--sum"}, wantCode: 0, wantOut: "0 1 1 2\nsum: 4\n"},
		{name: "separator flag", args: []string{"4", "--sep=, "}, wantCode: 0, wantOut: "0, 1, 1, 2\n"},
		{name: "missing count", args: nil, wantCode: 2, wantErr: "count"},
		{name: "bad limit", args: []string{"5", "--limit", "-2"}, wantCode: 2, wantErr: "limit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tc.args, &out, &errOut); code != tc.wantCode {
				t.Fatalf("exit = %d, want %d (stderr %q)", code, tc.wantCode, errOut.String())
			}
			if tc.wantOut != "" && out.String() != tc.wantOut {
				t.Fatalf("stdout = %q, want %q", out.String(), tc.wantOut)
			}
			if tc.wantErr != "" && !strings.Contains(errOut.String(), tc.wantErr) {
				t.Fatalf("stderr = %q, want it to mention %q", errOut.String(), tc.wantErr)
			}
		})
	}
}
