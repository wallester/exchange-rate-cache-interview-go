package main

import "context"

// A read-only external provider fixture. It contains no cache or request deduplication.
type FixtureProvider struct{}

func (FixtureProvider) GetRate(ctx context.Context, p Pair) (float64, error) {
	quotes := map[Pair]float64{
		{From: "EUR", To: "USD"}: 1.10,
		{From: "EUR", To: "GBP"}: 0.85,
		{From: "USD", To: "EUR"}: 0.90,
	}
	if value, ok := quotes[p]; ok {
		return value, nil
	}
	return 0, ErrUnsupportedPair
}
