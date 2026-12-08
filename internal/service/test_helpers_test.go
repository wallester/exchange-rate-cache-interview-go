package service

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Synchronization in test helpers only protects test instrumentation.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func baseTime() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

type testProvider struct {
	mu    sync.Mutex
	calls int
	fn    func(context.Context, Pair, int) (float64, error)
}

func (p *testProvider) FetchRate(ctx context.Context, pair Pair) (float64, error) {
	p.mu.Lock()
	p.calls++
	n := p.calls
	p.mu.Unlock()
	return p.fn(ctx, pair, n)
}

func (p *testProvider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func makeService(t *testing.T, provider RateProvider, clock Clock) *Service {
	t.Helper()
	return NewService(provider, clock, time.Minute)
}

type rateResult struct {
	rate float64
	err  error
}

func callAsync(s *Service, ctx context.Context, p Pair) <-chan rateResult {
	out := make(chan rateResult, 1)
	go func() {
		rate, err := s.GetExchangeRate(ctx, p)
		out <- rateResult{rate, err}
	}()
	return out
}

func getResult(t *testing.T, out <-chan rateResult) rateResult {
	t.Helper()
	select {
	case r := <-out:
		return r
	case <-time.After(3 * time.Second):
		t.Fatal("GetExchangeRate did not finish")
		return rateResult{}
	}
}

func requireStarted(t *testing.T, started <-chan struct{}, result <-chan rateResult) {
	t.Helper()
	select {
	case <-started:
	case r := <-result:
		t.Fatalf("returned before provider started: rate=%v err=%v", r.rate, r.err)
	case <-time.After(3 * time.Second):
		t.Fatal("provider did not start")
	}
}
