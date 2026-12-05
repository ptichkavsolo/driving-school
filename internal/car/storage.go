package car

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Код ошибки PostgreSQL «нарушена уникальность» (повторный госномер).
const uniqueViolation = "23505"

const carColumns = "id, brand, model, registration_number, status, created_at"

type carStorageDB interface {
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
    Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PGStorage struct {
    db carStorageDB
}


// NewPGStorage создаёт хранилище поверх пула подключений к PostgreSQL.
func NewPGStorage(db *pgxpool.Pool) *PGStorage {
	return &PGStorage{db: db}
}

func (s *PGStorage) Create(ctx context.Context, c Car) (Car, error) {
	row := s.db.QueryRow(ctx, `
		INSERT INTO cars.cars (brand, model, registration_number, status)
		VALUES ($1, $2, $3, $4)
		RETURNING `+carColumns,
		c.Brand, c.Model, c.RegistrationNumber, c.Status)
	return scanCar(row)
}

func (s *PGStorage) GetByID(ctx context.Context, id int32) (Car, error) {
	row := s.db.QueryRow(ctx, `SELECT `+carColumns+` FROM cars.cars WHERE id = $1`, id)
	return scanCar(row)
}

func (s *PGStorage) List(ctx context.Context) ([]Car, error) {
	rows, err := s.db.Query(ctx, `SELECT `+carColumns+` FROM cars.cars ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	defer rows.Close()

	var cars []Car
	for rows.Next() {
		c, err := scanCar(rows)
		if err != nil {
			return nil, err
		}
		cars = append(cars, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	return cars, nil
}

func (s *PGStorage) Update(ctx context.Context, c Car) (Car, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE cars.cars
		SET brand = $2, model = $3, registration_number = $4
		WHERE id = $1
		RETURNING `+carColumns,
		c.ID, c.Brand, c.Model, c.RegistrationNumber)
	return scanCar(row)
}

func (s *PGStorage) UpdateStatus(ctx context.Context, id int32, status string) (Car, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE cars.cars SET status = $2 WHERE id = $1
		RETURNING `+carColumns, id, status)
	return scanCar(row)
}

func (s *PGStorage) Delete(ctx context.Context, id int32) error {
	result, err := s.db.Exec(ctx, `DELETE FROM cars.cars WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("ошибка базы данных: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCar(row scanner) (Car, error) {
	var c Car
	err := row.Scan(&c.ID, &c.Brand, &c.Model, &c.RegistrationNumber, &c.Status, &c.CreatedAt)
	if err != nil {
		return Car{}, mapError(err)
	}
	return c, nil
}

func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return ErrRegTaken
	}
	return fmt.Errorf("ошибка базы данных: %w", err)
}
