package main

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrNotImplemented  = errors.New("not implemented")
	ErrInvalidPair     = errors.New("invalid currency pair")
	ErrUnsupportedPair = errors.New("unsupported currency pair")
	ErrProvider        = errors.New("provider unavailable")
)

type Pair struct{ From, To string }
type Entry struct {
	Rate      float64
	ExpiresAt time.Time
}
type Clock interface{ Now() time.Time }
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }

type RateProvider interface {
	GetRate(context.Context, Pair) (float64, error)
}
type RateGetter interface {
	GetRate(context.Context, Pair) (float64, error)
}

// Input normalization is supplied infrastructure, not part of the exercise.
func ParsePair(from, to string) (Pair, error) {
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	if len(from) != 3 || len(to) != 3 {
		return Pair{}, ErrInvalidPair
	}
	p := Pair{strings.ToUpper(from), strings.ToUpper(to)}
	if err := p.Validate(); err != nil {
		return Pair{}, err
	}
	return p, nil
}
func (p Pair) Validate() error {
	for _, code := range []string{p.From, p.To} {
		if len(code) != 3 {
			return ErrInvalidPair
		}
		for i := range code {
			if code[i] < 'A' || code[i] > 'Z' {
				return ErrInvalidPair
			}
		}
	}
	return nil
}
