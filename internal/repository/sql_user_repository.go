package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/estenity95/go-course-4/internal/model"
)

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) *SQLUserRepository {
	return &SQLUserRepository{db: db}
}

func (r *SQLUserRepository) ListUsers(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, email, balance, created_at, updated_at
		FROM users
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Balance,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *SQLUserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, email, balance, created_at, updated_at
		FROM users
		WHERE email = $1
	`, email)

	var user model.User
	if err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Balance,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (r *SQLUserRepository) CreateUser(ctx context.Context, name, email string, balance int64) (model.User, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, balance)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, balance, created_at, updated_at
	`, name, email, balance)

	var user model.User
	if err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Balance,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (r *SQLUserRepository) UpdateUserName(ctx context.Context, id int64, name string) (model.User, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE users
		SET name = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, balance, created_at, updated_at
	`, id, name)

	var user model.User
	if err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Balance,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (r *SQLUserRepository) TransferBalanceTx(ctx context.Context, fromUserID, toUserID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if fromUserID == toUserID {
		return errors.New("source and destination users must differ")
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {

		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	var fromBalance int64
	if err := tx.QueryRowContext(ctx, `
		SELECT balance
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, fromUserID).Scan(&fromBalance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("from user not found: %w", err)
		}
		return err
	}

	var lockToUser int
	if err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, toUserID).Scan(&lockToUser); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("to user not found: %w", err)
		}
		return err
	}

	if fromBalance < amount {
		return errors.New("insufficient balance")
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE users
		SET balance = balance - $2, updated_at = NOW()
		WHERE id = $1
	`, fromUserID, amount); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE users
		SET balance = balance + $2, updated_at = NOW()
		WHERE id = $1
	`, toUserID, amount)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected != 1 {
		return errors.New("to user not found")
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true

	return nil
}
