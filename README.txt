Exchange Rate Cache — 60 минут

Начать с CANDIDATE_TASK.txt, затем service.go и helpers.go.
Готовы: HTTP API, валидация, provider, часы. Реализуется только уровень сервиса.

make check — окружение; make test-cache — кеш и TTL;
make test-concurrency — параллельные запросы; make test — все тесты с -race;
make vet — статический анализ; make run — HTTP API на 8080.

Подробности запуска — README.md. Функциональные тесты заготовки ожидаемо падают.
