package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestExpected_ConcurrentSamePairOneCall(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	duplicate := make(chan struct{}, 10)
	var startOnce, releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })

	provider := &testProvider{fn: func(ctx context.Context, _ Pair, n int) (float64, error) {
		if n > 1 {
			duplicate <- struct{}{}
		}
		startOnce.Do(func() { close(started) })
		select {
		case <-release:
			return 1.1, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}}
	s := makeService(t, provider, &testClock{now: baseTime()})

	const n = 10
	outputs := make([]<-chan rateResult, 0, n)
	for i := 0; i < n; i++ {
		outputs = append(outputs, callAsync(s, context.Background(), Pair{"EUR", "USD"}))
	}
	requireStarted(t, started, outputs[0])

	// A bounded observation window lets already launched callers overlap.
	select {
	case <-duplicate:
		t.Fatal("concurrent cache miss caused a duplicate provider call")
	case <-time.After(100 * time.Millisecond):
	}

	releaseOnce.Do(func() { close(release) })
	for _, out := range outputs {
		r := getResult(t, out)
		if r.err != nil || r.rate != 1.1 {
			t.Errorf("rate=%v err=%v", r.rate, r.err)
		}
	}
	if calls := provider.Calls(); calls != 1 {
		t.Fatalf("calls=%d want=1", calls)
	}
}

func TestExpected_ConcurrentDifferentPairs(t *testing.T) {
	usdStarted := make(chan struct{})
	gbpStarted := make(chan struct{})
	release := make(chan struct{})
	var usdOnce, gbpOnce, releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })

	provider := &testProvider{fn: func(ctx context.Context, p Pair, _ int) (float64, error) {
		if p.To == "GBP" {
			gbpOnce.Do(func() { close(gbpStarted) })
			return .85, nil
		}
		usdOnce.Do(func() { close(usdStarted) })
		select {
		case <-release:
			return 1.1, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}}
	s := makeService(t, provider, &testClock{now: baseTime()})

	usd := callAsync(s, context.Background(), Pair{"EUR", "USD"})
	requireStarted(t, usdStarted, usd)
	gbp := callAsync(s, context.Background(), Pair{"EUR", "GBP"})
	select {
	case r := <-gbp:
		if r.err != nil || r.rate != .85 {
			t.Fatalf("GBP result=%+v", r)
		}
		select {
		case <-gbpStarted:
		default:
			t.Fatal("GBP provider was not called")
		}
	case <-time.After(time.Second):
		t.Fatal("EUR/GBP blocked by EUR/USD; possible global lock around provider")
	}

	releaseOnce.Do(func() { close(release) })
	if r := getResult(t, usd); r.err != nil || r.rate != 1.1 {
		t.Fatalf("USD result=%+v", r)
	}
}

func TestExpected_ConcurrentSharedErrorAndRetry(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var startOnce, releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })

	provider := &testProvider{fn: func(_ context.Context, _ Pair, n int) (float64, error) {
		if n == 1 {
			startOnce.Do(func() { close(started) })
			<-release
			return 0, ErrProvider
		}
		return 1.1, nil
	}}
	s := makeService(t, provider, &testClock{now: baseTime()})

	p := Pair{"EUR", "USD"}
	leader := callAsync(s, context.Background(), p)
	requireStarted(t, started, leader)
	follower := callAsync(s, context.Background(), p)

	// Keep the provider blocked while the second request overlaps.
	select {
	case r := <-follower:
		t.Fatalf("follower returned before shared provider completed: %+v", r)
	case <-time.After(100 * time.Millisecond):
	}

	releaseOnce.Do(func() { close(release) })
	for _, out := range []<-chan rateResult{leader, follower} {
		if r := getResult(t, out); !errors.Is(r.err, ErrProvider) || r.rate != 0 {
			t.Fatalf("shared error result=%+v", r)
		}
	}
	if provider.Calls() != 1 {
		t.Fatalf("overlapping calls=%d want=1", provider.Calls())
	}
	if rate, err := s.GetExchangeRate(context.Background(), p); err != nil || rate != 1.1 || provider.Calls() != 2 {
		t.Fatalf("retry rate=%v err=%v calls=%d", rate, err, provider.Calls())
	}
}
