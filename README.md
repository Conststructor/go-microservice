# go-microservice

Высоконагруженный микросервис на Go: CRUD для пользователей, конкурентная обработка
(audit log, уведомления, интеграция с S3), метрики Prometheus, rate limiting 1000 req/s,
контейнеризация через Docker Compose.

## Архитектура

```
go-microservice/
├── main.go                     # сборка компонентов, graceful shutdown
├── handlers/
│   ├── user_handler.go         # CRUD: /api/users, /api/users/{id}
│   └── integration_handler.go  # /api/integration/status, /api/integration/sync/{id}
├── services/
│   ├── user_service.go         # потокобезопасное in-memory хранилище (RWMutex + atomic)
│   └── integration_service.go  # клиент minio-go (S3), degraded-режим
├── models/user.go              # доменная модель User
├── utils/
│   ├── logger.go               # асинхронный audit log (канал + пул воркеров), уведомления
│   └── rate_limiter.go         # golang.org/x/time/rate: 1000 req/s, burst 5000
├── metrics/prometheus.go       # http_requests_total, http_request_duration_seconds, ...
├── Dockerfile                  # multi-stage сборка, статический бинарник
└── docker-compose.yml          # app + minio с healthcheck
```

## Эндпоинты

| Метод  | Путь                        | Описание                       |
|--------|-----------------------------|--------------------------------|
| GET    | /api/users                 | список пользователей           |
| GET    | /api/users/{id}            | получить пользователя           |
| POST   | /api/users                 | создать (`{"name":"...","email":"..."}`) |
| PUT    | /api/users/{id}            | обновить                       |
| DELETE | /api/users/{id}            | удалить (204)                  |
| GET    | /metrics                   | метрики Prometheus             |
| GET    | /health                    | healthcheck                   |
| GET    | /api/integration/status    | состояние интеграции с MinIO   |
| POST   | /api/integration/sync/{id} | асинхронная синхронизация с S3 |

## Запуск

### Docker Compose (рекомендуется)
```bash
docker compose up --build -d
```

### Локально (Go 1.22+)
```bash
go mod tidy        # сгенерирует go.sum и подтянет зависимости
go run .
```

## Нагрузочное тестирование (wrk)

### Запуск через docker

docker run --rm --network go-microservice_default williamyeh/wrk -t12 -c500 -d60s http://go-microservice:8080/api/users

### Ручной запуск wrk

```bash
# базовый сценарий из ТЗ
wrk -t12 -c500 -d60s http://localhost:8080/api/users

```

## Метрики Prometheus

```bash
curl http://localhost:8080/metrics
```

- `http_requests_total{method,endpoint}` — RPS
- `http_request_duration_seconds{method,endpoint}` — латентность (p50/p95/p99 через histogram_quantile)
- `http_errors_total{method,endpoint,code}` — ошибки
- `http_requests_in_flight` — текущая нагрузка
- `http_rate_limited_total` — отклонено rate limiter'ом