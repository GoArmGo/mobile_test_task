# Subscription Service

REST-сервис для агрегации данных об онлайн-подписках пользователей.

## Описание

Сервис предоставляет REST API для управления подписками пользователей на различные онлайн-сервисы. Реализован на Golang с использованием чистой архитектуры (Clean Architecture).

## Технологический стек

- **Язык**: Go 1.21+
- **Фреймворк**: Gin
- **База данных**: PostgreSQL 15
- **Миграции**: golang-migrate
- **Логирование**: Logrus
- **Документация**: Swagger/OpenAPI
- **Контейнеризация**: Docker, Docker Compose

## Архитектура

Проект следует принципам Clean Architecture:

```
mobile_tt/
├── cmd/app/              # Точка входа приложения
├── internal/
│   ├── domain/           # Бизнес-сущности и правила
│   ├── usecase/          # Бизнес-логика
│   ├── delivery/http/    # HTTP handlers
│   └── repository/       # Работа с БД
├── pkg/                  # Переиспользуемые пакеты
├── migrations/           # SQL миграции
└── docs/                 # Swagger документация
```

## API Endpoints

### CRUD операции

- `POST /api/v1/subscriptions` - Создание подписки
- `GET /api/v1/subscriptions/:id` - Получение подписки по ID
- `GET /api/v1/subscriptions` - Список подписок (с фильтрацией и пагинацией)
- `PUT /api/v1/subscriptions/:id` - Обновление подписки
- `DELETE /api/v1/subscriptions/:id` - Удаление подписки

### Дополнительные операции

- `GET /api/v1/subscriptions/total-cost` - Подсчет суммарной стоимости подписок
- `GET /health` - Health check
- `GET /swagger/index.html` - Swagger UI

## Быстрый старт

### Требования

- Docker
- Docker Compose

### Запуск

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd mobile_tt
```

2. Запустите сервисы:
```bash
docker-compose up --build
```

Сервис будет доступен по адресу: `http://localhost:8080`

Swagger UI: `http://localhost:8080/swagger/index.html`

### Примеры использования

#### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

#### Получение списка подписок

```bash
curl http://localhost:8080/api/v1/subscriptions?limit=10&offset=0
```

#### Фильтрация по пользователю

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

#### Подсчет стоимости

```bash
curl "http://localhost:8080/api/v1/subscriptions/total-cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_date=01-2025&end_date=12-2025"
```

## Конфигурация

Конфигурация осуществляется через:
- `.env` файл - переменные окружения
- `config.yaml` - структурированная конфигурация

### Переменные окружения

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=subscriptions
DB_SSLMODE=disable
SERVER_PORT=8080
LOG_LEVEL=info
```

## Разработка

### Локальный запуск (без Docker)

1. Установите PostgreSQL

2. Создайте базу данных:
```bash
createdb subscriptions
```

3. Обновите `.env` с локальными настройками БД

4. Установите зависимости:
```bash
go mod download
```

5. Запустите приложение:
```bash
go run cmd/app/main.go
```

### Генерация Swagger документации

```bash
swag init -g cmd/app/main.go -o docs
```

### Миграции

Миграции применяются автоматически при запуске приложения.

Для ручного управления миграциями используйте `golang-migrate`:

```bash
# Применить миграции
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up

# Откатить миграции
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" down
```

## Логирование

Все логи выводятся в формате JSON с использованием Logrus:

```json
{
  "level": "info",
  "msg": "subscription created successfully",
  "subscription_id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "time": "2025-01-15T10:30:00Z"
}
```

## Тестирование

### Проверка работоспособности

```bash
# Health check
curl http://localhost:8080/health

# Проверка БД
docker-compose exec postgres psql -U postgres -d subscriptions -c "\dt"
```

## Остановка сервисов

```bash
docker-compose down
```

Для удаления данных БД:
```bash
docker-compose down -v
```

## Структура базы данных

### Таблица subscriptions

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | Первичный ключ |
| service_name | VARCHAR(255) | Название сервиса |
| price | INTEGER | Стоимость в рублях |
| user_id | UUID | ID пользователя |
| start_date | DATE | Дата начала (месяц и год) |
| end_date | DATE | Дата окончания (опционально) |
| created_at | TIMESTAMP | Дата создания записи |
| updated_at | TIMESTAMP | Дата обновления записи |

### Индексы

- `idx_subscriptions_user_id` - для быстрой фильтрации по пользователю
- `idx_subscriptions_service_name` - для быстрой фильтрации по сервису
- `idx_subscriptions_dates` - для быстрых запросов по датам

## Лицензия

MIT
