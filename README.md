# Movie Service

Сервис на Go для работы с каталогом фильмов: PostgreSQL как основное хранилище, обратный индекс и кэш поисковых ответов в Redis, HTTP и gRPC API.

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![CI](https://github.com/AndyBarnv/golang-project-andybarnv/actions/workflows/course.yml/badge.svg)](https://github.com/AndyBarnv/golang-project-andybarnv/actions/workflows/course.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Содержание

- [О сервисе](#о-сервисе)
- [Возможности](#возможности)
- [Требования](#требования)
- [Быстрый старт](#быстрый-старт)
- [Конфигурация](#конфигурация)
- [HTTP API](#http-api)
- [Поиск и Redis](#поиск-и-redis)
- [PostgreSQL и миграции](#postgresql-и-миграции)
- [gRPC API](#grpc-api)
- [Обработка ошибок](#обработка-ошибок)
- [Архитектура](#архитектура)
- [Разработка](#разработка)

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
- Swagger UI и OpenAPI-спецификация.
- Graceful shutdown по `SIGINT`/`SIGTERM`.

## Требования

- Go 1.26 или новее.
- PostgreSQL 16+.
- Redis 7+.
- Docker — опционально.
- `protoc`, `protoc-gen-go` и `protoc-gen-go-grpc` — только для перегенерации protobuf-кода.

## Быстрый старт

### Вариант 1. Docker

Запустите PostgreSQL и Redis:

```bash
docker run -d --name movie-postgres \
  -e POSTGRES_DB=movies \
  -e POSTGRES_USER=course \
  -e POSTGRES_PASSWORD=course \
  -p 5432:5432 \
  postgres:16-alpine

docker run -d --name movie-redis \
  -p 6379:6379 \
  redis:7-alpine
```

Проверьте, что контейнеры запущены:

```bash
docker ps
```

Если контейнеры уже создавались ранее, используйте:

```bash
docker start movie-postgres movie-redis
```

Для локального запуска без TLS используйте DSN:

```text
postgres://course:course@127.0.0.1:5432/movies?sslmode=disable
```

### Вариант 2. WSL2 без Docker

В Windows можно запустить PostgreSQL и Redis внутри WSL:

```powershell
wsl -d Ubuntu
```

Внутри WSL:

```bash
sudo apt update
sudo apt install -y postgresql redis-server
sudo service postgresql start
sudo service redis-server start
```

Если роль и база ещё не созданы:

```bash
sudo -u postgres psql -c "CREATE ROLE course LOGIN PASSWORD 'course';"
sudo -u postgres createdb -O course movies
```

Проверка Redis:

```bash
redis-cli ping
```

Ожидаемый ответ — `PONG`.

Проверка PostgreSQL:

```bash
psql "postgres://course:course@127.0.0.1:5432/movies?sslmode=disable" -c "SELECT 1;"
```

Если приложение на Windows не видит сервисы WSL по `127.0.0.1`, узнайте IP WSL:

```powershell
wsl hostname -I
```

и используйте этот IP в `DATABASE_URL` и `REDIS_ADDR`. Обычно WSL2 пробрасывает `localhost` автоматически.

### Переменные окружения

`DATABASE_URL` и `REDIS_ADDR` обязательны. Остальные переменные имеют значения по умолчанию.

Пример для PowerShell:

```powershell
$env:DATABASE_URL = "postgres://course:course@127.0.0.1:5432/movies?sslmode=disable"
$env:REDIS_ADDR = "127.0.0.1:6379"
$env:MOVIE_BASE_URL = "https://homeworksite.site"
$env:HTTP_ADDR = ":8080"
$env:GRPC_ADDR = ":50051"
```

Пример для Bash:

```bash
export DATABASE_URL="postgres://course:course@127.0.0.1:5432/movies?sslmode=disable"
export REDIS_ADDR="127.0.0.1:6379"
export MOVIE_BASE_URL="https://homeworksite.site"
export HTTP_ADDR=":8080"
export GRPC_ADDR=":50051"
```

### Запуск приложения

Из корня Go-модуля:

```bash
go run ./cmd
```

Миграции применяются автоматически при старте. Отдельная команда `goose up` не требуется.

После запуска доступны:

- HTTP API — <http://localhost:8080>
- Swagger UI — <http://localhost:8080/swagger/index.html>
- OpenAPI JSON — <http://localhost:8080/openapi.json>
- gRPC — `localhost:50051`

## Конфигурация

| Переменная | Обязательна | По умолчанию | Назначение |
|---|---:|---|---|
| `DATABASE_URL` | да | — | PostgreSQL DSN, например `postgres://course:course@127.0.0.1:5432/movies?sslmode=disable` |
| `REDIS_ADDR` | да | — | Адрес Redis в формате `host:port`, например `127.0.0.1:6379` |
| `MOVIE_BASE_URL` | нет | `https://homeworksite.site` | Базовый URL внешнего стенда |
| `HTTP_ADDR` | нет | `:8080` | Адрес HTTP-сервера |
| `GRPC_ADDR` | нет | `:50051` | Адрес gRPC-сервера |

Внутренние таймауты:

- подключение к PostgreSQL — 5 секунд;
- подключение к Redis — 5 секунд;
- синхронизация со стендом — до 20 минут;
- построение индекса из PostgreSQL в Redis — до 1 минуты;
- graceful shutdown — 10 секунд.

Если синхронизация или построение индекса завершились ошибкой, сервис не начинает обслуживать запросы.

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

Проверить ключи в Redis:

```bash
redis-cli --scan
redis-cli TTL "idx:solaris"
redis-cli TTL "cache:search:solaris"
```

Ожидаемо:

- `idx:*` — TTL `-1`;
- `cache:search:*` — TTL около `3600`.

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

## gRPC API

Сервис `movies.v1.MovieService`:

```proto
rpc LoadMovies(LoadMoviesRequest) returns (LoadMoviesResponse);
rpc GetLastMovie(GetLastMovieRequest) returns (Movie);
```

Пример с `grpcurl`:

```bash
grpcurl -plaintext localhost:50051 movies.v1.MovieService/GetLastMovie
```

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
```

## Разработка

Сборка и проверки:

```bash
go build ./...
go vet ./...
go test ./...
sqlc compile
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
