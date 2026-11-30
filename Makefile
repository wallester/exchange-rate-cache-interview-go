.DEFAULT_GOAL := help
GO ?= go
TEST_FLAGS := -race -count=1 -timeout 30s

.PHONY: help check test test-cache test-concurrency vet run demo
help:
	@printf '%s\n' 'make check             Окружение и готовый HTTP-слой' 'make test-cache        Кеш, пары, TTL и ошибки' 'make test-concurrency  Параллельные запросы' 'make test              Все проверки с race detector' 'make vet               Статический анализ' 'make run               API на порту 8080'
check:
	$(GO) test -race -count=1 -timeout 60s -run '^TestEnvironment_' ./...
test:
	$(GO) test $(TEST_FLAGS) ./...
test-cache:
	$(GO) test $(TEST_FLAGS) -run '^TestExpected_Cache' ./...
test-concurrency:
	$(GO) test $(TEST_FLAGS) -run '^TestExpected_Concurrent' ./...
vet:
	$(GO) vet ./...
run:
	$(GO) run . -serve
demo:
	$(GO) run .
