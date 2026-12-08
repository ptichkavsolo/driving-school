// Package userstorage хранит пользователей в PostgreSQL (таблица users.users).
package userstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"driving-school/internal/models"
)

// Код ошибки PostgreSQL «нарушена уникальность» (например, повторный email).
const uniqueViolation = "23505"

// Поля, которые читаются из таблицы во всех запросах.
const userColumns = "id, full_name, email, password_hash, role, phone, created_at"

type storageDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PGStorage struct {
	db storageDB
}

// NewPGStorage создаёт хранилище поверх пула подключений к PostgreSQL.
func NewPGStorage(db *pgxpool.Pool) *PGStorage {
	return &PGStorage{db: db}
}

func (s *PGStorage) Create(ctx context.Context, u models.User) (models.User, error) {
	row := s.db.QueryRow(ctx, `
		INSERT INTO users.users (full_name, email, password_hash, role, phone)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+userColumns,
		u.FullName, u.Email, u.PasswordHash, u.Role, u.Phone)
	return scanUser(row)
}

func (s *PGStorage) GetByID(ctx context.Context, id int32) (models.User, error) {
	row := s.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users.users WHERE id = $1`, id)
	return scanUser(row)
}

func (s *PGStorage) List(ctx context.Context, role string) ([]models.User, error) {
	// Если role пустая, условие role = $1 не применяется.
	rows, err := s.db.Query(ctx, `
		SELECT `+userColumns+` FROM users.users
		WHERE ($1::text = '' OR role = $1)
		ORDER BY id`, role)
	if err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	return users, nil
}

func (s *PGStorage) Update(ctx context.Context, u models.User) (models.User, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE users.users
		SET full_name = $2, email = $3, role = $4, phone = $5
		WHERE id = $1
		RETURNING `+userColumns,
		u.ID, u.FullName, u.Email, u.Role, u.Phone)
	return scanUser(row)
}

func (s *PGStorage) Delete(ctx context.Context, id int32) error {
	result, err := s.db.Exec(ctx, `DELETE FROM users.users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("ошибка базы данных: %w", err)
	}
	if result.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

// scanner — общее у pgx.Row и pgx.Rows: метод Scan.
type scanner interface {
	Scan(dest ...any) error
}

// scanUser читает одну строку таблицы в структуру User.
func scanUser(row scanner) (models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.Role, &u.Phone, &u.CreatedAt)
	if err != nil {
		return models.User{}, mapError(err)
	}
	return u, nil
}

// mapError переводит ошибки PostgreSQL в ошибки сервиса.
func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return models.ErrEmailTaken
	}
	return fmt.Errorf("ошибка базы данных: %w", err)
}
