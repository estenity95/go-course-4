# Go + PostgreSQL Demo (Tasks 1-10)

Проект закрывает 10 заданий по работе с БД:

1. Подключение к PostgreSQL через `database/sql`
2. Простой `SELECT`
3. Параметризованный `SELECT`
4. `INSERT`
5. `UPDATE`
6. Транзакция
7. ORM (GORM) CRUD
8. Миграции (Goose)
9. Пулы соединений
10. Тестирование работы с БД (через `sqlmock`)

## Структура

- `cmd/app/main.go` - демонстрация SQL + GORM операций
- `cmd/migrate/main.go` - запуск миграций Goose
- `internal/db/sql.go` - подключение к БД
- `internal/repository/sql_user_repository.go` - SQL-запросы + транзакция
- `internal/repository/gorm_user_repository.go` - ORM CRUD
- `migrations/202603040001_create_users.sql` - миграция таблицы `users`
- `internal/repository/sql_user_repository_test.go` - тесты

## Быстрый старт

1. Поднять PostgreSQL:

```bash
docker compose up -d
```

2. Запустить миграции:

```bash
go run ./cmd/migrate up
```

3. Запустить демо:

```bash
go run ./cmd/app
```

4. Запустить тесты:

```bash
go test ./...
```

## Переменные окружения

- `DATABASE_URL` (по умолчанию: `postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable`)

## Примечание по миграциям

Поддерживаются команды:

```bash
go run ./cmd/migrate up
go run ./cmd/migrate down
go run ./cmd/migrate status
go run ./cmd/migrate up-to 202603040001
```
