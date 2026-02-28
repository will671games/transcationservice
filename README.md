# Withdrawal Service

Сервис для создания транзакций (withdrawals) с защитой от дублей и двойного списания.

## Запуск

### С Docker Compose

```bash
docker-compose up --build
```

### Локально

```bash
# Запустить PostgreSQL
docker-compose up -d postgres

# Установить переменные окружения (см. env.example)
cp env.example .env

# Запустить сервис
go run main.go
```

## API Endpoints

### POST /v1/balances
Пополнение баланса пользователя (для тестирования).

**Request:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "currency": "USDT",
  "amount": 1000
}
```

**Response:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "success": true,
  "balance": 1000
}
```

### POST /v1/withdrawals
Создание транзакции на вывод средств.

**Request:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "amount": 100,
  "currency": "USDT",
  "destination": "TRC20:address",
  "idempotency_key": "unique-key-123"
}
```

**Responses:**
- `201 Created` — транзакция создана со статусом `pending`
- `200 OK` — идемпотентный запрос, вернули существующую транзакцию
- `400 Bad Request` — amount <= 0 или невалидные данные
- `401 Unauthorized` — неверный токен авторизации
- `409 Conflict` — недостаточный баланс
- `422 Unprocessable Entity` — idempotency_key с другим payload

**Важно:** При создании транзакции баланс **сразу списывается** атомарно в одной PostgreSQL транзакции.

### GET /v1/withdrawals/{id}
Получение транзакции по ID.

**Responses:**
- `200 OK` — транзакция найдена
- `404 Not Found` — транзакция не найдена

### POST /v1/withdrawals/{id}/confirm (Optional)
Подтверждение транзакции. При подтверждении:
- Статус меняется на `confirmed`
- Баланс уже списан при создании

**Responses:**
- `200 OK` — транзакция подтверждена
- `404 Not Found` — транзакция не найдена
- `409 Conflict` — транзакция уже подтверждена или failed

## Авторизация

Сервис использует Bearer token авторизацию.

```bash
curl -H "Authorization: Bearer secret-token" http://localhost:8080/v1/withdrawals
```

Токен задается через переменную окружения `AUTH_TOKEN`.

## Архитектура

```
internal/
├── application/     # Бизнес-логика
├── config/          # Конфигурация
├── entities/        # Доменные сущности
├── storage/         # Слой работы с БД
│   ├── balances/    # Репозиторий балансов
│   └── transactions/ # Репозиторий транзакций
└── transport/       # HTTP транспорт
    └── handlers/    # HTTP handlers
```

## Ключевые решения

### 1. Защита от двойного списания

При создании транзакции используется **атомарная PostgreSQL транзакция**:

```sql
BEGIN;
UPDATE balances SET amount = amount - ? WHERE user_id = ? AND currency = ? AND amount >= ?;
-- Если RowsAffected == 0 → недостаточный баланс → ROLLBACK
INSERT INTO transactions (...) VALUES (...);
COMMIT;
```

**Как это работает:**
1. Транзакция начинается
2. Баланс уменьшается с проверкой `amount >= ?`
3. Если баланса недостаточно — `RowsAffected == 0` → 409 Conflict
4. Создается запись transaction со статусом `pending`
5. Транзакция коммитится

**Почему это исключает двойное списание:**
- `UPDATE ... WHERE amount >= ?` атомарно проверяет и списывает баланс
- Конкурентные запросы сериализуются на уровне строки (row-level locking)
- Первый запрос списывает баланс, следующие видят уменьшенный баланс

### 2. Confirm (optional)

Confirm только меняет статус с `pending` на `confirmed` — баланс уже списан при создании.

### 3. Идемпотентность

**Механизм:**
- `idempotency_key` — уникальный ключ запроса (UNIQUE INDEX)
- `payload_hash` — хеш от (user_id, amount, currency, destination)

**Логика:**
1. Проверяем существование записи с данным `idempotency_key`
2. Если есть и `payload_hash` совпадает → возвращаем существующую запись (200 OK)
3. Если есть и `payload_hash` отличается → ошибка 422
4. Если нет → создаем новую запись

### 4. Безопасность

- Bearer token авторизация
- Валидация входных данных (go-playground/validator)
- Внутренние ошибки не утекают в API ответ

## Схема БД

Таблицы создаются автоматически при старте (GORM AutoMigrate).

```sql
-- Балансы
CREATE TABLE balances (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    currency VARCHAR(10) NOT NULL,
    amount BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (user_id, currency)
);

-- Транзакции
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL,
    destination VARCHAR(255) NOT NULL,
    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    payload_hash VARCHAR(64) NOT NULL,
    type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
);
```

## Тестирование

```bash
# Создать тестовую БД
docker exec transactions-postgres psql -U postgres -c "CREATE DATABASE transactions_test"

# Запуск тестов
go test ./...

# С покрытием
go test -cover ./...

# Конкретный тест
go test -v ./internal/application -run TestCreateTransaction
```

### Покрытие тестами

- `TestCreateTransaction_Success` — успешное создание транзакции
- `TestCreateTransaction_InsufficientBalance` — ошибка при недостаточном балансе
- `TestCreateTransaction_Idempotency_SamePayload` — идемпотентность при одинаковом payload
- `TestCreateTransaction_Idempotency_DifferentPayload` — ошибка 422 при разном payload
- `TestCreateTransaction_Concurrent` — конкурентные запросы
- `TestConfirmTransaction` — подтверждение транзакции и списание баланса
- `TestGetTransaction` — получение транзакции
- `TestGetTransaction_NotFound` — транзакция не найдена

## Конфигурация

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| DB_HOST | Хост PostgreSQL | localhost |
| DB_PORT | Порт PostgreSQL | 5432 |
| DB_USER | Пользователь | postgres |
| DB_PASSWORD | Пароль | postgres |
| DB_NAME | Имя БД | transactions |
| DB_MIGRATE | Автомиграции | true |
| LISTEN_PORT | Порт сервиса | 8080 |
| AUTH_TOKEN | Bearer токен | |
| LOG_LEVEL | Уровень логов | -4 (DEBUG) |
| DEVELOPMENT | Режим разработки | false |

## Примеры запросов

```bash
# Добавить баланс
curl -X POST http://localhost:8080/v1/balances \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "currency": "USDT",
    "amount": 1000
  }'

# Создать транзакцию
curl -X POST http://localhost:8080/v1/withdrawals \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "amount": 100,
    "currency": "USDT",
    "destination": "TRC20:address",
    "idempotency_key": "test-key-1"
  }'

# Получить транзакцию
curl http://localhost:8080/v1/withdrawals/{id}

# Подтвердить транзакцию
curl -X POST http://localhost:8080/v1/withdrawals/{id}/confirm
```
