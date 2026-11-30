package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEnvironment_Health(t *testing.T) {
	h := NewHandler(NewService(FixtureProvider{}, SystemClock{}, time.Minute))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != 200 || w.Body.String() != "ok\n" {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

type environmentGetter func(context.Context, Pair) (float64, error)

func (f environmentGetter) GetRate(ctx context.Context, p Pair) (float64, error) { return f(ctx, p) }
func TestEnvironment_APIAdapter(t *testing.T) {
	h := NewHandler(environmentGetter(func(_ context.Context, p Pair) (float64, error) {
		if p != (Pair{"EUR", "USD"}) {
			t.Errorf("pair=%+v", p)
		}
		return 1.1, nil
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rate?from=%20eur%20&to=uSd", nil))
	var body struct {
		Rate float64 `json:"rate"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 || body.Rate != 1.1 {
		t.Fatalf("ready API adapter: status=%d body=%s err=%v", w.Code, w.Body.String(), err)
	}
}
