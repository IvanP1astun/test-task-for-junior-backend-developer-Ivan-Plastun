# Task Service

[![CI](https://github.com/IvanP1astun/test-task-for-junior-backend-developer-Ivan-Plastun/actions/workflows/ci.yml/badge.svg)](https://github.com/IvanP1astun/test-task-for-junior-backend-developer-Ivan-Plastun/actions/workflows/ci.yml)

HTTP API для управления задачами на Go: CRUD, планирование по времени и повторяющиеся задачи. Хранение в PostgreSQL,
документация в Swagger UI, запуск одной командой через Docker Compose.

## Возможности

- Создание, чтение, обновление и удаление задач (`/api/v1/tasks`).
- Планирование: поле `scheduled_at` (по умолчанию «сейчас»), список отсортирован по времени выполнения.
- Повторения (`recurrence`): ежедневно с интервалом, раз в месяц в заданный день, по конкретным датам, по чётным/нечётным числам.
- Статусы задач: `new`, `in_progress`, `done`.
- Валидация входных данных с понятными ответами `400`, `404` для несуществующих задач.
- Swagger UI и OpenAPI-спецификация, плавное завершение сервера (graceful shutdown), контейнер без root-прав.

## Быстрый старт

Нужны Docker и Docker Compose.

```bash
docker compose up --build
```

Что произойдёт: поднимется PostgreSQL, сервис `migrate` применит миграции из `migrations/`, затем запустится API.
Сервис доступен на `http://localhost:8080`, Swagger UI на `http://localhost:8080/swagger/`.

## Примеры

```bash
# Создать задачу, повторяющуюся каждые 2 дня
curl -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Полить цветы","scheduled_at":"2026-06-01T09:00:00Z","recurrence":{"type":"daily","interval":2}}'

# Список задач (по возрастанию scheduled_at)
curl http://localhost:8080/api/v1/tasks

# Отметить выполненной (PUT заменяет задачу целиком; scheduled_at не указан, значит остаётся прежним)
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Полить цветы","status":"done"}'

curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

## API

| Метод и путь | Описание | Коды ответа |
| --- | --- | --- |
| `POST /api/v1/tasks` | Создать задачу | 201, 400 |
| `GET /api/v1/tasks` | Список задач | 200 |
| `GET /api/v1/tasks/{id}` | Одна задача | 200, 400, 404 |
| `PUT /api/v1/tasks/{id}` | Заменить задачу | 200, 400, 404 |
| `DELETE /api/v1/tasks/{id}` | Удалить задачу | 204, 400, 404 |

Ошибки возвращаются в виде `{"error": "..."}`. Неизвестные поля в теле запроса отклоняются.

### Правила повторения (`recurrence`)

| `type` | Обязательные поля | Пример |
| --- | --- | --- |
| `daily` | `interval` > 0 | `{"type":"daily","interval":3}` |
| `monthly` | `day_of_month` от 1 до 31 | `{"type":"monthly","day_of_month":15}` |
| `specific_dates` | непустой `specific_dates` | `{"type":"specific_dates","specific_dates":["2026-07-01T00:00:00Z"]}` |
| `parity` | `parity`: `even` или `odd` | `{"type":"parity","parity":"odd"}` |

## Архитектура

Слоистая структура, зависимости направлены внутрь (транспорт → usecase → домен), а доступ к БД скрыт за интерфейсом:

```text
cmd/api                       точка входа, конфигурация, graceful shutdown
internal/domain/task          сущности и статусы, без зависимостей
internal/usecase/task         бизнес-логика и валидация, интерфейс Repository
internal/repository/postgres  реализация Repository на pgx
internal/transport/http       роутер (gorilla/mux), обработчики, DTO, Swagger
migrations                    SQL-миграции (golang-migrate)
```

Благодаря интерфейсу `Repository` бизнес-логика тестируется без базы данных.

## Решения и допущения

- **Время.** Все метки времени хранятся как `TIMESTAMP WITH TIME ZONE`, сервис работает в UTC.
- **Повторения.** Правило хранится в самой задаче (несколько колонок `recurrence_*`), так как нужна одна запись на задачу. Генерация экземпляров повторяющихся задач не входит в сервис.
- **PUT.** Заменяет задачу целиком; если `scheduled_at` не передан, сохраняется текущее значение, а не нулевая дата.
- **Миграции.** Схемой управляет только сервис `migrate`; API стартует после его успешного завершения.

## Разработка

Нужен Go 1.23+.

```bash
go vet ./...
go test -race -cover ./...
```

Локальный запуск без Docker (нужен PostgreSQL с применёнными миграциями):

```bash
export DATABASE_DSN='postgres://postgres:postgres@localhost:5432/taskservice?sslmode=disable'
export HTTP_ADDR=':8080'
go run ./cmd/api
```

### Тесты и CI

- Юнит-тесты слоёв `domain`, `usecase` (на in-memory реализации репозитория) и HTTP-обработчиков (`httptest`).
- GitHub Actions (`.github/workflows/ci.yml`): `gofmt`, `go vet`, тесты с `-race` и покрытием, сборка; затем сборка Docker-образа,
  проверка запуска не от root и сквозная проверка через `docker compose` (создание задачи с повторением через API).

## Переменные окружения

| Переменная | По умолчанию | Описание |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | адрес HTTP-сервера |
| `DATABASE_DSN` | `postgres://postgres:postgres@localhost:5432/taskservice?sslmode=disable` | строка подключения к PostgreSQL |
