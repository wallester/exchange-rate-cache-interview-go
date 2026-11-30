package main

import (
	"context"
	"time"
)

type Service struct {
	provider RateProvider
	clock    Clock
	ttl      time.Duration
	// Add cache state and synchronization here.
}

// Dependencies are non-nil and ttl is positive for this exercise.
func NewService(provider RateProvider, clock Clock, ttl time.Duration) *Service {
	return &Service{provider: provider, clock: clock, ttl: ttl}
}

func (s *Service) GetRate(ctx context.Context, p Pair) (float64, error) {
	// TODO: implement the behavior described in CANDIDATE_TASK.txt.
	// You may add fields, constructor initialization and helper methods.
	return 0, ErrNotImplemented
}
