package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSQLUserRepository_ListUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := NewSQLUserRepository(db)
	now := time.Now()

	query := `
		SELECT id, name, email, balance, created_at, updated_at
		FROM users
		ORDER BY id
	`
	rows := sqlmock.NewRows([]string{"id", "name", "email", "balance", "created_at", "updated_at"}).
		AddRow(1, "Alice", "alice@example.com", int64(100), now, now).
		AddRow(2, "Bob", "bob@example.com", int64(200), now, now)

	mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)

	users, err := repo.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestSQLUserRepository_GetByEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := NewSQLUserRepository(db)
	now := time.Now()

	query := `
		SELECT id, name, email, balance, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	rows := sqlmock.NewRows([]string{"id", "name", "email", "balance", "created_at", "updated_at"}).
		AddRow(7, "Eve", "eve@example.com", int64(700), now, now)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs("eve@example.com").
		WillReturnRows(rows)

	user, err := repo.GetByEmail(context.Background(), "eve@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if user.ID != 7 {
		t.Fatalf("expected user ID 7, got %d", user.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestSQLUserRepository_TransferBalanceTx(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := NewSQLUserRepository(db)

	selectFromQuery := `
		SELECT balance
		FROM users
		WHERE id = $1
		FOR UPDATE
	`
	selectToQuery := `
		SELECT 1
		FROM users
		WHERE id = $1
		FOR UPDATE
	`
	updateFromQuery := `
		UPDATE users
		SET balance = balance - $2, updated_at = NOW()
		WHERE id = $1
	`
	updateToQuery := `
		UPDATE users
		SET balance = balance + $2, updated_at = NOW()
		WHERE id = $1
	`

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(selectFromQuery)).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(int64(500)))
	mock.ExpectQuery(regexp.QuoteMeta(selectToQuery)).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	mock.ExpectExec(regexp.QuoteMeta(updateFromQuery)).
		WithArgs(int64(1), int64(100)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(updateToQuery)).
		WithArgs(int64(2), int64(100)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.TransferBalanceTx(context.Background(), 1, 2, 100); err != nil {
		t.Fatalf("TransferBalanceTx: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}
