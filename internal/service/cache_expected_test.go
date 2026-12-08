package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestExpected_CacheAndPairs(t *testing.T) {
	quotes := map[Pair]float64{
		{From: "EUR", To: "USD"}: 1.10,
		{From: "EUR", To: "GBP"}: 0.85,
		{From: "USD", To: "EUR"}: 0.90,
	}

	provider := &testProvider{fn: func(_ context.Context, p Pair, _ int) (float64, error) {
		if rate, ok := quotes[p]; ok {
			return rate, nil
		}
		return 0, ErrUnsupportedPair
	}}

	s := makeService(t, provider, &testClock{now: baseTime()})

	for _, tc := range []struct {
		p    Pair
		want float64
	}{
		{Pair{"EUR", "USD"}, 1.1},
		{Pair{"EUR", "USD"}, 1.1},
		{Pair{"EUR", "GBP"}, .85},
		{Pair{"USD", "EUR"}, .9},
		{Pair{"EUR", "USD"}, 1.1},
	} {
		rate, err := s.GetExchangeRate(context.Background(), tc.p)
		if err != nil || rate != tc.want {
			t.Fatalf("pair=%+v rate=%v want=%v err=%v", tc.p, rate, tc.want, err)
		}
	}

	if provider.Calls() != 3 {
		t.Fatalf("provider calls=%d want=3", provider.Calls())
	}
}

func TestExpected_CacheSameCurrency(t *testing.T) {
	provider := &testProvider{fn: func(context.Context, Pair, int) (float64, error) {
		return 0, ErrProvider
	}}
	s := makeService(t, provider, &testClock{now: baseTime()})

	rate, err := s.GetExchangeRate(context.Background(), Pair{"EUR", "EUR"})
	if err != nil || rate != 1 || provider.Calls() != 0 {
		t.Fatalf("rate=%v err=%v calls=%d", rate, err, provider.Calls())
	}
}

func TestExpected_CacheTTLFromCompletion(t *testing.T) {
	clock := &testClock{now: baseTime()}
	provider := &testProvider{fn: func(_ context.Context, _ Pair, n int) (float64, error) {
		clock.Advance(15 * time.Second)
		return float64(n), nil
	}}
	s := makeService(t, provider, clock)
	p := Pair{"EUR", "USD"}

	if rate, err := s.GetExchangeRate(context.Background(), p); err != nil || rate != 1 {
		t.Fatalf("rate=%v err=%v", rate, err)
	}

	clock.Advance(time.Minute - time.Nanosecond)
	if rate, err := s.GetExchangeRate(context.Background(), p); err != nil || rate != 1 || provider.Calls() != 1 {
		t.Fatalf("early refresh: rate=%v err=%v calls=%d", rate, err, provider.Calls())
	}

	clock.Advance(time.Nanosecond)
	if rate, err := s.GetExchangeRate(context.Background(), p); err != nil || rate != 2 || provider.Calls() != 2 {
		t.Fatalf("expiry: rate=%v err=%v calls=%d", rate, err, provider.Calls())
	}
}

func TestExpected_CacheErrorRetry(t *testing.T) {
	provider := &testProvider{fn: func(_ context.Context, _ Pair, n int) (float64, error) {
		if n == 1 {
			return 0, fmt.Errorf("upstream: %w", ErrProvider)
		}
		return 1.1, nil
	}}
	s := makeService(t, provider, &testClock{now: baseTime()})
	p := Pair{"EUR", "USD"}

	if _, err := s.GetExchangeRate(context.Background(), p); !errors.Is(err, ErrProvider) {
		t.Fatalf("err=%v", err)
	}

	for i := 0; i < 2; i++ {
		if rate, err := s.GetExchangeRate(context.Background(), p); err != nil || rate != 1.1 {
			t.Fatalf("rate=%v err=%v", rate, err)
		}
	}

	if provider.Calls() != 2 {
		t.Fatalf("error cached or success not cached: calls=%d", provider.Calls())
	}
}

func TestExpected_CacheExpiredNoStale(t *testing.T) {
	clock := &testClock{now: baseTime()}
	provider := &testProvider{fn: func(_ context.Context, _ Pair, n int) (float64, error) {
		if n == 1 {
			return 1.1, nil
		}
		return 0, ErrProvider
	}}
	s := makeService(t, provider, clock)
	p := Pair{"EUR", "USD"}

	if _, err := s.GetExchangeRate(context.Background(), p); err != nil {
		t.Fatal(err)
	}

	clock.Advance(time.Minute)
	for i := 0; i < 2; i++ {
		if rate, err := s.GetExchangeRate(context.Background(), p); !errors.Is(err, ErrProvider) || rate != 0 {
			t.Fatalf("stale rate or missing error: rate=%v err=%v", rate, err)
		}
	}

	if provider.Calls() != 3 {
		t.Fatalf("retry calls=%d want=3", provider.Calls())
	}
}
