.DEFAULT_GOAL := help
GO ?= go
APP := ./cmd/exchange-rate-cache
TEST_FLAGS := -race -count=1 -timeout 30s

.PHONY: help check test test-cache test-concurrency vet run demo
help:
	@printf '%s\n' \
		'make check             Verify the environment and HTTP handler' \
		'make test-cache        Test caching, currency pairs, TTL, and errors' \
		'make test-concurrency  Test concurrent requests' \
		'make test              Run all tests with the race detector' \
		'make vet               Run static analysis' \
		'make run               Start the API on port 8080'
check:
	$(GO) test -race -count=1 -timeout 60s -run '^TestEnvironment_' ./internal/controller
test:
	$(GO) test $(TEST_FLAGS) ./...
test-cache:
	$(GO) test $(TEST_FLAGS) -run '^(TestExpected_Cache|TestBug_)' ./internal/service
test-concurrency:
	$(GO) test $(TEST_FLAGS) -run '^TestExpected_Concurrent' ./internal/service
vet:
	$(GO) vet ./...
run:
	$(GO) run $(APP) -serve
demo:
	$(GO) run $(APP)
