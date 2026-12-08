package service

import (
	"testing"
	"time"
)

// These tests exercise the helpers directly, independently of GetExchangeRate.
func TestBug_KeyIncludesBothCurrencies(t *testing.T) {
	usd, gbp := Pair{"EUR", "USD"}, Pair{"EUR", "GBP"}

	if storageKey(usd) == storageKey(gbp) {
		t.Fatal("two distinct target currencies share a cache key")
	}
}

func TestBug_KeyDirectionAndStability(t *testing.T) {
	a, b := Pair{"EUR", "USD"}, Pair{"USD", "EUR"}

	if storageKey(a) == storageKey(b) {
		t.Fatal("direction lost")
	}

	if storageKey(a) != storageKey(a) {
		t.Fatal("same pair has unstable key")
	}
}

func TestBug_TTLExactExpiry(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := Entry{Rate: 1.1, ExpiresAt: t0.Add(time.Minute)}

	if isFresh(e, e.ExpiresAt) {
		t.Fatal("false positive: entry is fresh at exact expiry")
	}
}

func TestBug_TTLPositiveAndNegative(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := Entry{Rate: 1.1, ExpiresAt: t0.Add(time.Minute)}

	if !isFresh(e, e.ExpiresAt.Add(-time.Nanosecond)) {
		t.Fatal("false negative: valid entry dropped")
	}

	if isFresh(e, e.ExpiresAt.Add(time.Nanosecond)) {
		t.Fatal("false positive: expired entry accepted")
	}
}
