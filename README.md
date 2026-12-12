# Movie Catalogue Service

Сервис на Go для работы с каталогом фильмов: PostgreSQL как основное хранилище, обратный индекс и кэш поисковых ответов в Redis, HTTP и gRPC API. Проект запускается через Docker Compose и локальный Kubernetes.

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![CI](https://github.com/AndyBarnv/golang-project-andybarnv/actions/workflows/course.yml/badge.svg)](https://github.com/AndyBarnv/golang-project-andybarnv/actions/workflows/course.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Содержание

- [О сервисе](#о-сервисе)
- [Возможности](#возможности)
- [Требования](#требования)
- [Архитектура](#архитектура)
- [Быстрый старт: Docker Compose](#быстрый-старт-docker-compose)
- [Конфигурация](#конфигурация)
- [HTTP API](#http-api)
- [Поиск и Redis](#поиск-и-redis)
- [PostgreSQL и миграции](#postgresql-и-миграции)
- [gRPC API](#grpc-api)
- [Kubernetes](#kubernetes)
- [Скриншоты](#скриншоты)
- [Обработка ошибок](#обработка-ошибок)
- [Разработка](#разработка)
- [Лицензия](#лицензия)

## О сервисе

При старте сервис:

1. Подключается к PostgreSQL.
2. Применяет миграции.
3. Синхронизирует фильмы с внешним стендом `MOVIE_BASE_URL`.
4. Строит обратный индекс в Redis по всем фильмам из PostgreSQL.
5. Только после этого начинает принимать HTTP и gRPC запросы.

PostgreSQL остаётся единственным источником данных для пользовательских запросов. Внешний стенд используется только при стартовой синхронизации.

## Возможности

- HTTP API для чтения фильмов и поиска.
- gRPC API с теми же операциями чтения.
- Автоматическая синхронизация с внешним стендом при старте.
- Идемпотентная загрузка: повторный запуск не создаёт дубликаты.
- Обратный индекс Redis по словам из `title` и `director`.
- Кэширование успешных ответов `/search` на 3600 секунд.
- Восстановление индекса из PostgreSQL после перезапуска с пустым Redis.
- Multi-stage `Dockerfile` и запуск всего стека через `docker compose up --build`.
- Kubernetes-манифесты: `Deployment`, `Service`, `ConfigMap`, `Secret`, probes и resource requests/limits.
- Две реплики `catalog-service` в Kubernetes.
- Swagger UI и OpenAPI-спецификация.
- Graceful shutdown по `SIGINT`/`SIGTERM`.

## Требования

- Go 1.26 или новее — для локальной сборки.
- Docker 24+ и Docker Compose v2.
- `kubectl` и `kind` — для локального Kubernetes.
- PostgreSQL 16+ и Redis 7+ — в Compose и Kubernetes запускаются готовыми образами.
- `protoc`, `protoc-gen-go` и `protoc-gen-go-grpc` — только для перегенерации protobuf-кода.

## Архитектура

```text
cmd/main.go                       — точка входа, запуск и graceful shutdown
internal/domain/                  — доменные модели и ошибки
internal/usecase/                 — синхронизация, поиск, работа с индексом и кэшем
internal/config/                  — чтение и валидация окружения
internal/adapter/httpstand/       — клиент внешнего стенда
internal/adapter/postgres/        — PostgreSQL-репозиторий, миграции, sqlc
internal/adapter/redis/           — индекс и кэш ответов
internal/handler/httpserver/      — HTTP API, Swagger и OpenAPI
internal/handler/grpcserver/      — gRPC API
migrations/                       — goose-миграции
proto/                            — protobuf-контракт
sql/                              — SQL-запросы для sqlc

Dockerfile                        — multi-stage сборка приложения
compose.yaml                      — PostgreSQL, Redis и catalog-service
k8s/catalog.yaml                  — ConfigMap, Secret, Deployment и Service приложения
k8s/postgres.yaml                 — PostgreSQL для локального кластера
k8s/redis.yaml                    — Redis для локального кластера
docs/screenshots/                 — скриншоты проверки Compose и Kubernetes
```

Сервисы:

| Сервис | Назначение | Порт |
|---|---|---:|
| `catalog-service` | HTTP/gRPC API, синхронизация, поиск | `8080`, `50051` |
| `postgres` | основное хранилище фильмов | `5432` |
| `redis` | обратный индекс и кэш поисковых ответов | `6379` |

## Быстрый старт: Docker Compose

Из корня проекта:

```bash
docker compose up -d --build
```

Проверить состояние контейнеров:

```bash
docker compose ps
docker compose logs --tail=40 catalog-service
```

Все три сервиса должны быть в состоянии `Up (healthy)`:

```text
catalog-service   Up (healthy)   0.0.0.0:8080->8080/tcp
postgres          Up (healthy)   5432/tcp
redis             Up (healthy)   6379/tcp
```

После старта HTTP API доступен по адресу:

```text
http://localhost:8080
```

Проверить API:

```bash
curl -s "http://localhost:8080/load-movies?from=1&to=3" | python3 -m json.tool
curl -s "http://localhost:8080/last-movie" | python3 -m json.tool
curl -s "http://localhost:8080/search?q=Tarkovsky" | python3 -m json.tool
```

Открыть Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

Остановить стек:

```bash
docker compose down
```

Остановить стек и удалить данные PostgreSQL:

```bash
docker compose down -v
```

### Переопределение `MOVIE_BASE_URL`

В `compose.yaml` значение по умолчанию:

```yaml
MOVIE_BASE_URL: "${MOVIE_BASE_URL:-https://homeworksite.site}"
```

Его можно переопределить через окружение. В PowerShell:

```powershell
$env:MOVIE_BASE_URL = "https://homeworksite.site"
docker compose up -d --build
```

В Bash:

```bash
export MOVIE_BASE_URL="https://homeworksite.site"
docker compose up -d --build
```

Если стенд доступен по внешнему адресу, просто укажите его обычный URL, например `https://homeworksite.site`. `localhost` внутри контейнера указывает на сам контейнер, а не на хост; `host.docker.internal` нужен только для стенда, запущенного на той же машине, где работает Docker.

### Что поднимает Compose

- `catalog-service` собирается из локального `Dockerfile`;
- PostgreSQL и Redis используют официальные образы `postgres:16-alpine` и `redis:7-alpine`;
- приложение ждёт healthcheck PostgreSQL и Redis;
- миграции применяются автоматически при старте приложения;
- HTTP-порт `8080` опубликован на хост;
- данные PostgreSQL хранятся в volume `pgdata`.

## Конфигурация

| Переменная | Обязательна | По умолчанию | Назначение |
|---|---:|---|---|
| `DATABASE_URL` | да | — | PostgreSQL DSN. В Compose: `postgres://course:course@postgres:5432/movies?sslmode=disable` |
| `REDIS_ADDR` | да | — | Адрес Redis `host:port`. В Compose: `redis:6379` |
| `MOVIE_BASE_URL` | нет | `https://homeworksite.site` | Базовый URL внешнего стенда |
| `HTTP_ADDR` | нет | `:8080` | Адрес HTTP-сервера |
| `GRPC_ADDR` | нет | `:50051` | Адрес gRPC-сервера |

В Compose `DATABASE_URL` и `REDIS_ADDR` используют имена сервисов Compose, а не `localhost`.

В Kubernetes:

- `catalog-config` (ConfigMap): `HTTP_ADDR`, `GRPC_ADDR`, `REDIS_ADDR`, `MOVIE_BASE_URL`;
- `catalog-secret` (Secret): `DATABASE_URL`, `POSTGRES_PASSWORD`;
- `postgres-config` (ConfigMap): `POSTGRES_DB`, `POSTGRES_USER`.

Пример Kubernetes Secret:

```yaml
stringData:
  DATABASE_URL: "postgres://course:course@postgres:5432/movies?sslmode=disable"
  POSTGRES_PASSWORD: "course"
```

Это учебные значения. Не используйте их в production и не коммитьте реальные секреты.

## HTTP API

### `GET /load-movies?from={from}&to={to}`

Возвращает фильмы из PostgreSQL в диапазоне id `[from; to]`. Для отсутствующих в базе id возвращается элемент с ошибкой.

```bash
curl "http://localhost:8080/load-movies?from=1&to=3"
```

### `GET /last-movie`

Возвращает последний фильм из PostgreSQL.

```bash
curl "http://localhost:8080/last-movie"
```

### `GET /search?q={query}`

Ищет фильмы по словам из названия и режиссёра. Поиск регистронезависимый, по целым словам.

```bash
curl "http://localhost:8080/search?q=Solaris"
curl "http://localhost:8080/search?q=Andrei"
curl "http://localhost:8080/search?q=Solaris%20Tarkovsky"
```

Если совпадений нет, возвращается пустой массив:

```json
[]
```

Пустой `q`, отсутствующий `q` или строка только из пробелов возвращают HTTP `400`.

### Служебные endpoints

- Swagger UI: `http://localhost:8080/swagger/index.html`
- OpenAPI JSON: `http://localhost:8080/openapi.json`

## Поиск и Redis

### Структура индекса

- `idx:<word>` — Redis Set с id фильмов.
- TTL у индексных ключей отсутствует.
- Слова берутся из `title` и `director`.
- Текст приводится к нижнему регистру.
- Словами считаются последовательности Unicode-букв и цифр.
- Пустые слова пропускаются.
- Повторяющиеся слова в одном фильме не создают дубликаты id.

Индекс строится заново при каждом старте после синхронизации PostgreSQL со стендом. Поэтому он восстанавливается после перезапуска с пустым Redis и включает фильмы, загруженные при текущем старте.

### Многословный поиск

Несколько слов в запросе объединяются по **AND**: используются только фильмы, в которых встречаются все слова запроса. В Redis это реализовано через `SINTER` по ключам `idx:<word>`.

После получения id из Redis сервис читает сами фильмы из PostgreSQL. Поиск не выполняется перебором каталога в памяти и не заменяется SQL-поиском по `title`/`director`.

### Кэш ответов

- Ключ кэша: `cache:search:<нормализованный запрос>`.
- Нормализация: `TrimSpace` + нижний регистр.
- TTL: 3600 секунд с момента записи.
- При чтении из кэша TTL не продлевается.
- Кэшируются только успешные ответы `/search`, включая пустой массив.
- Ошибки `400` и `500`/`503` не кэшируются.
- При перестроении индекса старый кэш очищается.

Проверить индекс и кэш:

```bash
# все ключи индекса и кэша
docker compose exec redis redis-cli --scan

# слово должно встречаться в title или director
docker compose exec redis redis-cli TTL "idx:tarkovsky"

# сначала выполните поиск, чтобы появился ключ кэша
curl -s "http://localhost:8080/search?q=Tarkovsky" > /dev/null
docker compose exec redis redis-cli TTL "cache:search:tarkovsky"
```

`TTL` возвращает:

- `-2` — ключа нет;
- `-1` — ключ есть, TTL не задан (так хранится индекс);
- положительное число — ключ есть, TTL в секундах (так хранится кэш, около `3600`).

Если `TTL` вернул `-2`, ключ ещё не создан: слова нет в каталоге, поиск не выполнялся или индекс не успел построиться. Проверьте вывод `--scan` и логи `catalog-service`.

## PostgreSQL и миграции

Основная таблица:

```sql
CREATE TABLE movies (
    id BIGINT PRIMARY KEY,
    title TEXT NOT NULL,
    year INTEGER NOT NULL,
    director TEXT NOT NULL
);
```

Миграции лежат в `migrations/`, встроены в бинарник через `embed` и применяются автоматически при старте с помощью goose.

Синхронизация:

- определяет последний доступный фильм на стенде;
- получает уже сохранённые id из PostgreSQL;
- загружает только отсутствующие фильмы;
- сохраняет их с `ON CONFLICT (id) DO NOTHING`.

Повторный запуск не создаёт дубликаты.

В Compose данные PostgreSQL сохраняются в volume `pgdata`. В Kubernetes используется `emptyDir`: после перезапуска Pod'а база пустая, но приложение при следующем старте снова синхронизирует каталог.

## gRPC API

Сервис `movies.v1.MovieService`:

```proto
rpc LoadMovies(LoadMoviesRequest) returns (LoadMoviesResponse);
rpc GetLastMovie(GetLastMovieRequest) returns (Movie);
```

При локальном запуске через `go run ./cmd` gRPC доступен на `localhost:50051`:

```bash
grpcurl -plaintext localhost:50051 movies.v1.MovieService/GetLastMovie
```

В Compose и Kubernetes по умолчанию публикуется только HTTP-порт `8080`. gRPC-порт `50051` используется внутри контейнера/кластера; при необходимости его можно опубликовать отдельно.

## Kubernetes

Для локальной проверки используется `kind`. Все манифесты лежат в `k8s/`.

### Создание кластера

Если кластера ещё нет:

```bash
kind create cluster --name movie
kubectl config use-context kind-movie
kubectl get nodes
```

Если кластер уже создан, просто проверьте контекст:

```bash
kubectl config current-context
kubectl get nodes
```

### Сборка и загрузка образа

Kubernetes не собирает образ сам. Сначала соберите его, затем загрузите в kind:

```bash
docker build -t catalog-service:1.0 .
kind load docker-image catalog-service:1.0 --name movie
```

Для кластера с именем по умолчанию:

```bash
kind load docker-image catalog-service:1.0
```

### Применение манифестов

```bash
kubectl apply -f k8s/
kubectl wait --for=condition=ready pod -l app=postgres --timeout=120s
kubectl wait --for=condition=ready pod -l app=redis --timeout=120s
kubectl rollout status deployment/catalog-service --timeout=120s
```

Проверить Pod'ы и Service:

```bash
kubectl get pods -o wide
kubectl get pods -l app=catalog-service
kubectl get svc
kubectl get endpoints catalog-service
```

В кластере должны работать:

- две реплики `catalog-service`;
- один Pod PostgreSQL;
- один Pod Redis.

Пример:

```text
NAME                               READY   STATUS
catalog-service-...                1/1     Running
catalog-service-...                1/1     Running
postgres-...                       1/1     Running
redis-...                          1/1     Running
```

`kubectl get endpoints catalog-service` должен показать два адреса Pod'ов:

```text
NAME              ENDPOINTS
catalog-service   10.244.0.7:8080,10.244.0.9:8080
```

### Проверка API

Откройте отдельный терминал:

```bash
kubectl port-forward service/catalog-service 8080:8080
```

В другом терминале:

```bash
curl -s "http://localhost:8080/load-movies?from=1&to=3" | python3 -m json.tool
curl -s "http://localhost:8080/last-movie" | python3 -m json.tool
curl -s "http://localhost:8080/search?q=Tarkovsky" | python3 -m json.tool
```

Если `8080` занят, используйте `18080`:

```bash
kubectl port-forward service/catalog-service 18080:8080
curl -s "http://localhost:18080/search?q=Tarkovsky" | python3 -m json.tool
```

### Изменение количества реплик

Увеличить количество реплик:

```bash
kubectl scale deployment/catalog-service --replicas=3
kubectl get pods -l app=catalog-service
kubectl get endpoints catalog-service
```

Вернуть две реплики:

```bash
kubectl scale deployment/catalog-service --replicas=2
kubectl get pods -l app=catalog-service
```

Количество реплик также задано в `k8s/catalog.yaml`:

```yaml
spec:
  replicas: 2
```

### Что настроено в манифестах

- `k8s/catalog.yaml`:
  - ConfigMap `catalog-config`;
  - Secret `catalog-secret`;
  - Deployment `catalog-service` с `replicas: 2`;
  - Service `catalog-service`;
  - init-контейнеры ожидания PostgreSQL и Redis;
  - startup/readiness/liveness probes на `/openapi.json`;
  - CPU/memory requests и limits.
- `k8s/postgres.yaml`:
  - ConfigMap `postgres-config`;
  - Deployment и Service `postgres`;
  - пароль из Secret `catalog-secret`;
  - `emptyDir` для данных.
- `k8s/redis.yaml`:
  - Deployment и Service `redis`;
  - readiness/liveness probes через `redis-cli ping`;
  - CPU/memory requests и limits.

### Изменение `MOVIE_BASE_URL` в Kubernetes

Отредактируйте ConfigMap:

```bash
kubectl edit configmap catalog-config
```

или примените патч:

```bash
kubectl patch configmap catalog-config --type merge \
  -p '{"data":{"MOVIE_BASE_URL":"https://homeworksite.site"}}'
```

После изменения перезапустите Deployment:

```bash
kubectl rollout restart deployment/catalog-service
kubectl rollout status deployment/catalog-service
```

### Удаление ресурсов

```bash
kubectl delete -f k8s/
```

Если кластер больше не нужен:

```bash
kind delete cluster --name movie
```

## Скриншоты

### Docker Compose

Состояние контейнеров и публикация HTTP-порта:

![Docker Compose: все сервисы healthy](docs/screenshots/compose/compose-ps.png)

Логи запуска HTTP и gRPC серверов:

![Docker Compose: логи catalog-service](docs/screenshots/compose/logs.png)

`GET /load-movies?from=1&to=3`:

![Docker Compose: load-movies](docs/screenshots/compose/load-movies.png)

`GET /last-movie`:

![Docker Compose: last-movie](docs/screenshots/compose/last-movie.png)

`GET /search?q=Tarkovsky`:

![Docker Compose: поиск по режиссёру](docs/screenshots/compose/search.png)

### Kubernetes в kind

Две реплики `catalog-service` вместе с PostgreSQL и Redis:

![Kubernetes: Pod'ы в kind](docs/screenshots/kubernetes/get-pods.png)

Service видит оба Pod'а приложения:

![Kubernetes: endpoints catalog-service](docs/screenshots/kubernetes/get-endpoints.png)

Запрос к API через `kubectl port-forward`:

![Kubernetes: load-movies](docs/screenshots/kubernetes/load-movies.png)

Поиск по режиссёру в Kubernetes:

![Kubernetes: поиск](docs/screenshots/kubernetes/search.png)

Масштабирование до трёх реплик:

![Kubernetes: scale до 3 реплик](docs/screenshots/kubernetes/scale.png)

Возврат к двум репликам:

![Kubernetes: scale обратно до 2 реплик](docs/screenshots/kubernetes/scale-reverse.png)

## Обработка ошибок

HTTP:

| Ситуация | Статус |
|---|---|
| Некорректный диапазон `from`/`to` | `400` |
| Пустой `q` | `400` |
| Последний фильм отсутствует | `404` |
| PostgreSQL/Redis недоступны | `503` |
| PostgreSQL не ответил вовремя | `504` для `/last-movie` |

gRPC:

| Ситуация | Код |
|---|---|
| Некорректный диапазон | `InvalidArgument` |
| Фильм не найден | `NotFound` |
| База недоступна | `Unavailable` |
| Истёк дедлайн | `DeadlineExceeded` |

## Разработка

Сборка и проверки:

```bash
go build ./...
go vet ./...
go test ./...
sqlc compile
```

Сборка Docker-образа:

```bash
docker build -t catalog-service:1.0 .
```

Генерация sqlc-кода:

```bash
sqlc generate
```

Генерация protobuf-кода:

```bash
protoc \
  --go_out=. \
  --go_opt=module=github.com/AndyBarnv/golang-project-andybarnv \
  --go-grpc_out=. \
  --go-grpc_opt=module=github.com/AndyBarnv/golang-project-andybarnv \
  proto/movie.proto
```

## Лицензия

Проект распространяется по лицензии MIT. Подробности — в файле [LICENSE](LICENSE).
