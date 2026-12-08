package fixture

import (
	"context"

	"interview/exchange-rate-cache/internal/service"
)

// Provider returns sample rates for the supplied HTTP demo.
type Provider struct{}

func (Provider) FetchRate(_ context.Context, p service.Pair) (float64, error) {
	quotes := map[service.Pair]float64{
		{From: "EUR", To: "USD"}: 1.10,
		{From: "EUR", To: "GBP"}: 0.85,
		{From: "USD", To: "EUR"}: 0.90,
	}

	if value, ok := quotes[p]; ok {
		return value, nil
	}

	return 0, service.ErrUnsupportedPair
}
