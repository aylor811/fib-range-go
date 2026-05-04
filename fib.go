package main

import (
	"errors"
	"math/big"
	"strings"
)

// ErrNegativeCount is returned when a caller asks for a negative number of
// terms. Zero is allowed and yields an empty slice.
var ErrNegativeCount = errors.New("count must be non-negative")

// ErrBadLimit is returned when a --limit value cannot be parsed as a
// non-negative decimal integer.
var ErrBadLimit = errors.New("limit must be a non-negative integer")

// Sequence generates Fibonacci terms and stops once a term would exceed the
// configured ceiling. A nil limit means the sequence is unbounded.
type Sequence struct {
	limit *big.Int
}

// NewSequence builds a generator. The ceiling is copied, so later mutation of
// the caller's value cannot change the generator.
func NewSequence(limit *big.Int) *Sequence {
	if limit == nil {
		return &Sequence{}
	}
	return &Sequence{limit: new(big.Int).Set(limit)}
}

// Generate returns up to count terms starting at F(0) = 0. Generation stops
// early when the next term would pass the ceiling.
func (s *Sequence) Generate(count int) ([]*big.Int, error) {
	if count < 0 {
		return nil, ErrNegativeCount
	}
	terms := make([]*big.Int, 0, count)
	a := big.NewInt(0)
	b := big.NewInt(1)
	for i := 0; i < count; i++ {
		if s.limit != nil && a.Cmp(s.limit) > 0 {
			break
		}
		terms = append(terms, new(big.Int).Set(a))
		next := new(big.Int).Add(a, b)
		a, b = b, next
	}
	return terms, nil
}

// ParseLimit converts a decimal string into a ceiling value.
func ParseLimit(raw string) (*big.Int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrBadLimit
	}
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok || value.Sign() < 0 {
		return nil, ErrBadLimit
	}
	return value, nil
}

// Sum adds every term and returns a fresh value.
func Sum(terms []*big.Int) *big.Int {
	total := big.NewInt(0)
	for _, term := range terms {
		total.Add(total, term)
	}
	return total
}

// Render joins the terms with sep, without a trailing separator.
func Render(terms []*big.Int, sep string) string {
	parts := make([]string, len(terms))
	for i, term := range terms {
		parts[i] = term.String()
	}
	return strings.Join(parts, sep)
}
