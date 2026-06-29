# Task Service

REST API сервис для управления задачами в командах с поддержкой ролевой модели, истории изменений, Redis-кеширования, rate limiting, Prometheus-метрик и сложных SQL-запросов.

## Стек

- Go
- MySQL 8
- Redis
- Docker + Docker Compose
- JWT
- Prometheus metrics
- Testcontainers для интеграционных тестов
- Circuit breaker для mock email service

## Быстрый запуск

```bash
cp .env.example .env
docker compose up --build
```

API будет доступен на:

```text
http://localhost:8080
```

Метрики Prometheus:

```text
http://localhost:9091/metrics
```

## Основные эндпоинты

### Auth

```text
POST /api/v1/register
POST /api/v1/login
```

### Teams

```text
POST /api/v1/teams
GET  /api/v1/teams
POST /api/v1/teams/{id}/invite
```

### Tasks

```text
POST /api/v1/tasks
GET  /api/v1/tasks?team_id=<uuid>&status=todo&assignee_id=<uuid>&limit=20&offset=0
PUT  /api/v1/tasks/{id}
GET  /api/v1/tasks/{id}/history
```

Для приватных эндпоинтов нужен заголовок:

```text
Authorization: Bearer <access_token>
```

## Что реализовано по ТЗ

### Регистрация и аутентификация

- `POST /api/v1/register` — регистрация пользователя;
- `POST /api/v1/login` — аутентификация и выдача JWT;
- пароли хранятся в виде хеша;
- приватные эндпоинты защищены JWT middleware.

### Управление командами

- создание команды;
- создатель команды автоматически становится `owner`;
- получение списка команд пользователя;
- приглашение пользователя в команду;
- приглашать могут только пользователи с ролью `owner` или `admin`.

Роли:

```text
owner
admin
member
```

### Управление задачами

- создание задачи доступно только участнику команды;
- список задач фильтруется по `team_id`, `status`, `assignee_id`;
- пагинация выполняется на уровне БД через `LIMIT/OFFSET`;
- обновление задачи выполняется с проверкой прав;
- история изменений задачи сохраняется в `task_history`;
- endpoint `GET /api/v1/tasks/{id}/history` возвращает историю изменений.

### Структура БД

Основные таблицы:

```text
users
teams
team_members
tasks
task_history
task_comments
```

### Сложные SQL-запросы

Реализованы в `ReportRepository`:

1. `TeamSummary`  
   JOIN 3+ таблиц + агрегация: для каждой команды возвращаются название, количество участников и количество задач в статусе `done` за последние 7 дней.

2. `TopTaskCreatorsByTeam`  
   Запрос с оконной функцией `ROW_NUMBER()`: топ-3 пользователя по количеству созданных задач в каждой команде за месяц.

3. `FindTasksWithInvalidAssignees`  
   Запрос с условием по связанным таблицам: поиск задач, где `assignee` не является участником команды задачи.

### Redis cache

Список задач команды кешируется в Redis на 5 минут.

Ключ кеша учитывает:

```text
team_id
limit
offset
```

При создании или обновлении задачи кеш соответствующей команды инвалидируется.

### Индексы MySQL

Индексы создаются миграцией:

```text
migrations/002_indexes.up.sql
```

Они покрывают:

- поиск команд пользователя;
- проверку членства в команде;
- фильтрацию задач по команде, статусу и исполнителю;
- выборку задач команды с сортировкой и пагинацией;
- отчёт по done-задачам за последние 7 дней;
- отчёт top-3 создателей задач;
- поиск задач с некорректным assignee;
- историю изменений задачи.

### Connection pooling

Пул соединений MySQL настроен через стандартный `database/sql`:

```go
SetMaxOpenConns
SetMaxIdleConns
SetConnMaxLifetime
```

Значения задаются через `config.yaml`.

### Rate limiting

Rate limiting реализован через Redis.

Ограничение по умолчанию:

```text
100 запросов в минуту на пользователя
```

Лимит настраивается через конфиг:

```yaml
rate_limit:
  requests_per_minute: 100
```

### Circuit breaker

Для отправки invite используется mock email service.

Вызов email service обёрнут в circuit breaker. При серии ошибок breaker открывается и временно блокирует новые вызовы внешнего сервиса.

### Graceful shutdown

Graceful shutdown реализован через lifecycle приложения.

При остановке приложения корректно завершаются:

- HTTP API server;
- metrics server;
- MySQL connection pool;
- Redis client.

Timeout остановки задаётся в конфиге:

```yaml
server:
  shutdown_timeout: 10s
```

### Prometheus metrics

Метрики собираются middleware-слоем для всех HTTP-запросов.

Реализованы:

```text
task_service_http_requests_total
task_service_http_errors_total
task_service_http_request_duration_seconds
```

Метрики доступны по адресу:

```text
http://localhost:9091/metrics
```

### Конфигурация

Конфигурация загружается из YAML-файла и может переопределяться через ENV.

Основной файл:

```text
config.yaml
```

Пример ENV:

```text
.env.example
```

Поддерживаются переменные:

```text
APP_CONFIG_PATH
SERVER_ADDRESS
METRICS_ADDRESS
MYSQL_DSN
REDIS_ADDRESS
REDIS_PASSWORD
JWT_SECRET
RATE_LIMIT_REQUESTS_PER_MINUTE
```

## Миграции

Миграции лежат в директории:

```text
migrations/
```

Файлы:

```text
001_init_schema.up.sql
001_init_schema.down.sql
002_indexes.up.sql
002_indexes.down.sql
```

Миграции применяются отдельным контейнером `migrator` при запуске через Docker Compose.

DSN для MySQL должен содержать:

```text
parseTime=true
multiStatements=true
```

Пример:

```text
task_user:task_password@tcp(mysql:3306)/task_service?parseTime=true&multiStatements=true
```

## Тесты

### Unit-тесты бизнес-логики

```bash
go test ./internal/services/...
```

### Integration-тесты с MySQL testcontainers

Для запуска нужен Docker.

```bash
go test -tags=integration ./tests/...
```

Integration-тест поднимает MySQL через testcontainers, применяет миграции и проверяет работу репозитория задач.

## Полезные команды

### Запуск приложения локально

```bash
go run ./cmd/app
```

### Запуск миграций локально

```bash
go run ./cmd/migrate
```

### Запуск через Docker Compose

```bash
docker compose up --build
```

### Остановка и удаление volume

```bash
docker compose down -v
```

### Unit-тесты

```bash
go test ./internal/services/...
```

### Integration-тесты

```bash
go test -tags=integration ./tests/...
```

### Проверка сборки

```bash
go build ./cmd/app
go build ./cmd/migrate
```

## Пример сценария работы

1. Зарегистрировать пользователя:

```text
POST /api/v1/register
```

2. Получить JWT через login:

```text
POST /api/v1/login
```

3. Создать команду:

```text
POST /api/v1/teams
```

4. Пригласить пользователя в команду:

```text
POST /api/v1/teams/{id}/invite
```

5. Создать задачу:

```text
POST /api/v1/tasks
```

6. Получить список задач команды:

```text
GET /api/v1/tasks?team_id=<uuid>&limit=20&offset=0
```

7. Обновить задачу:

```text
PUT /api/v1/tasks/{id}
```

8. Посмотреть историю изменений:

```text
GET /api/v1/tasks/{id}/history
```
