# telemetry-platform

Pet-проект: распределённая платформа сбора и мониторинга промышленной телеметрии —
учебная реконструкция архитектуры IoT/SCADA-платформы для технологических узлов
(ТЭЦ, котельные, узлы коммерческого учёта тепла и газа).

Цель — глубокая практическая проработка стека «как в промышленности»: эмулятор приборов
Modbus TCP, конкурентный сбор на горутинах (worker pool, семафор, таймауты), шина событий
Apache Kafka, временные ряды (PostgreSQL → ClickHouse), кэш статусов (Redis), API
(REST → gRPC), наблюдаемость (Prometheus/Grafana), развёртывание (Docker Compose → k3d/k8s).

## Целевая архитектура

```
[~12 000 приборов Modbus TCP]
        │  опрос каждые 5 с (worker pool: семафор-канал, context.WithTimeout, джиттер)
        ▼
   [collector] ── батчи ~400 записей × ~150 Б ≈ 60 КБ ──▶ [Apache Kafka]
        │                                                        │
        │                                                 [ingest consumer]
        │                                                        │
 [PostgreSQL] ────── миграция (Фаза 3) ──────▶ [ClickHouse: MergeTree, партиции по дням,
        │                                        ZSTD, TTL сырых данных, MV-агрегаты]
        │                                                 ▲
        │            [Kafka consumer] ── HSET ──▶ [Redis: статусы датчиков, TTL]
        │                                                 │
        └──────────────────────────────▶ [API: REST → gRPC] ◀┘
                                                          │
                                                 [дашборд диспетчера]
 метрики всех сервисов ──▶ [Prometheus] ──▶ [Grafana: дашборды + алерты]
```

Строится эволюционно — каждая фаза оставляет замер «до/после», см. [docs/ROADMAP.md](docs/ROADMAP.md).

## Статус

- [x] Шаг 0: каркас репозитория, правила, roadmap, ADR
- [ ] Фаза 1a: эмулятор устройств (Modbus TCP-сервер, профили отказов)
- [ ] Фаза 1b: коллектор (worker pool) + PostgreSQL + REST API — **baseline-замеры**
- [ ] Фаза 2: Apache Kafka между сбором и хранением (at-least-once, лаги, дедуп)
- [ ] Фаза 3: миграция хранилища PostgreSQL → ClickHouse (MergeTree, ZSTD, TTL, MV)
- [ ] Фаза 4: миграция REST → gRPC (параллельные протоколы)
- [ ] Фаза 5: Redis-кэш статусов (Pipeline, TTL, холодный старт)
- [ ] Фаза 6: наблюдаемость (Prometheus, Grafana) + нагрузочное (k6, 2 500 RPS / 12 000 устройств)
- [ ] Фаза 7: Kubernetes (k3d, Helm, probes, Rolling Update, graceful shutdown)
- [ ] Фаза 8: chaos-эксперименты + сборка «интервью-материала» с собственными цифрами

## Быстрый старт

Требования: Go 1.27+, [Task](https://taskfile.dev), Docker Desktop.

```bash
task tidy
# с Фазы 1a:
task run:emulator   # эмулятор приборов Modbus TCP
```

Подробности по фазам будут добавляться сюда по мере роста проекта.

## Структура репозитория

```
cmd/<svc>/          # точки входа сервисов (тонкий main)
internal/           # компоненты сервисов (app, config, logger, emulator, pool, ...)
docs/               # roadmap, ADR-журнал, замеры, уроки
deployments/        # docker-compose, k8s/helm (по фазам)
scripts/            # нагрузочные и chaos-скрипты (по фазам)
```

## Документация

- [docs/ROADMAP.md](docs/ROADMAP.md) — план фаз и DoD
- [docs/DECISIONS.md](docs/DECISIONS.md) — журнал архитектурных решений (ADR)
- [docs/MEASUREMENTS.md](docs/MEASUREMENTS.md) — замеры «до/после» на каждой развилке
- [docs/LESSONS.md](docs/LESSONS.md) — извлечённые уроки и chaos-эксперименты

## Инструменты

Go 1.27 · Task · zap · caarlos0/env + godotenv · golangci-lint · Docker Compose ·
goburrow/modbus · pgx/pgxpool · Kafka · ClickHouse · Redis · grpc-go · Prometheus · Grafana ·
k6 · k3d + Helm
