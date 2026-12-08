# Exchange Rate Cache (60 minutes)

This service displays exchange rates to users. Calling the external provider on every request adds latency and cost. Reduce those calls by caching recent rates and sharing provider calls between concurrent requests. The rates are for display. Money transfers are outside the scope of the exercise.

## What to implement

Implement this method in [`internal/service/exchange_rate.go`](internal/service/exchange_rate.go).

```go
GetExchangeRate(ctx context.Context, pair Pair) (float64, error)
```

The result is the number of units of the destination currency per unit of the source currency. For `Pair{From: "EUR", To: "USD"}`, a rate of `1.10` means that 1 EUR corresponds to 1.10 USD.

1. Add in-memory cache state and synchronization to `Service` and initialize them in `NewService`. Use the supplied provider’s `FetchRate` method to fetch rates.
2. Review the two functions in [`internal/service/helpers.go`](internal/service/helpers.go) and fix them if needed. Preserve their signatures.

The starter provides types and interfaces, a clock, a TTL parameter, currency normalization, a [sample provider](internal/integration/fixture), a working [HTTP layer](internal/controller), the [application entry point](cmd/exchange-rate-cache), and [cache tests](internal/service). Choose how to organize the service implementation.

## Expected behavior

1. Return a fresh cached rate without calling the provider.
2. When a rate is missing or expired, fetch a new rate, cache it, and return it.
3. Start the TTL when the provider successfully returns a rate. An entry expires at the exact expiration time.
4. Treat currency pairs as directional and independent. EUR/USD, EUR/GBP, and USD/EUR are separate cache entries. Fetch the reverse rate separately from the provider.
5. For identical currencies, return `1` without calling the provider.
6. If the provider fails, return its error. Cache only successful rates, and allow the next request to retry. An expired rate cannot serve as a fallback.
7. Make concurrent calls safe. Concurrent requests for the same pair with no fresh rate share one provider call and receive its result or error.
8. A slow provider call for one pair must allow other pairs to proceed independently. When a shared call fails, all waiting requests must finish and the pair must remain available for retry.

## Examples

### Caching and expiration

Assume a TTL of 60 seconds.

- The provider returns `1.10` for EUR/USD at 12:00:02. The entry expires at 12:01:02.
- At 12:00:30, return `1.10` from the cache without calling the provider.
- At exactly 12:01:02, fetch the rate again. If the provider returns `1.12`, cache and return it.

### Concurrent requests

- Ten requests for EUR/USD arrive while the rate is missing. Call the provider once and give all ten requests the result.
- While EUR/USD is waiting for the provider, EUR/GBP can proceed independently.

### Provider errors

- If the provider call fails, every request waiting for that call receives the error.
- The next request calls the provider again. If it succeeds, cache the returned rate.

## Assumptions

- The service runs in one process and keeps the cache in memory.
- Currency codes are valid and uppercase. The TTL is positive.
- The provider always completes and returns a finite, positive rate or an error. Use `float64` for the rate.
- Client contexts stay active in the required scenarios. Independent cancellation for waiting clients and a timeout for a shared call are outside the exercise scope.
- Use the Go standard library and implement request coalescing yourself.
- Background cleanup, Redis, and coordination across multiple service instances are outside the exercise scope.

## Verify your solution

Demonstrate cache hits, the TTL boundary, error handling, and concurrent requests. Use the supplied tests and add your own if needed. Be ready to explain how you store and synchronize state, the limitations of your approach, and what you would change as load grows.

| Command | Purpose |
|---|---|
| `make check` | Verify the environment and supplied HTTP handler |
| `make test-cache` | Test caching, currency pairs, TTL, and error handling |
| `make test-concurrency` | Test shared requests and independent currency pairs |
| `make test` | Run the full test suite with the race detector |
| `make vet` | Run static analysis |
| `make run` | Start the HTTP API on port 8080. Press Ctrl+C to stop it. |

Without Make, run `go test -race -count=1 -timeout 30s ./...` to run the full suite.

### Try the HTTP API

After `make run`, open the API through **Ports → 8080 → Open in Browser** or use the command below.

```sh
curl 'http://localhost:8080/rate?from=EUR&to=USD'
```

`/health` returns HTTP 200. The rate endpoint returns HTTP 501 on the starter and HTTP 200 with a rate after you implement the service. To debug, press F5 and use the **HTTP API** launch configuration.

Save your work in your assigned copy of the project. Stopping a Codespace preserves its files. Deleting it discards changes you have yet to push to GitHub.
