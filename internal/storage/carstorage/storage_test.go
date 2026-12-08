package carstorage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/require"

	"driving-school/internal/models"
)

var testCarColumns = []string{
	"id",
	"brand",
	"model",
	"registration_number",
	"status",
	"created_at",
}

func TestStorageCreate(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	ctx := context.Background()

	now := time.Now()
	c := models.Car{
		Brand:              "Toyota",
		Model:              "Camry",
		RegistrationNumber: "A123BC",
		Status:             "available",
	}

	mock.ExpectQuery("INSERT INTO cars.cars").
		WithArgs(c.Brand, c.Model, c.RegistrationNumber, c.Status).
		WillReturnRows(
			pgxmock.NewRows(testCarColumns).
				AddRow(1, c.Brand, c.Model, c.RegistrationNumber, c.Status, now),
		)

	result, err := storage.Create(ctx, c)

	require.NoError(t, err)
	require.Equal(t, int32(1), result.ID)
	require.Equal(t, c.Brand, result.Brand)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByID(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	ctx := context.Background()
	now := time.Now()

	mock.ExpectQuery("SELECT .* FROM cars.cars WHERE id").
		WithArgs(int32(1)).
		WillReturnRows(
			pgxmock.NewRows(testCarColumns).
				AddRow(1, "Toyota", "Camry", "A123BC", "available", now),
		)

	result, err := storage.GetByID(ctx, 1)

	require.NoError(t, err)
	require.Equal(t, int32(1), result.ID)
	require.Equal(t, "Toyota", result.Brand)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByIDNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectQuery("SELECT .* FROM cars.cars WHERE id").
		WithArgs(int32(99)).
		WillReturnError(pgx.ErrNoRows)

	_, err = storage.GetByID(context.Background(), 99)

	require.ErrorIs(t, err, models.ErrCarNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageList(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	now := time.Now()

	mock.ExpectQuery("SELECT .* FROM cars.cars ORDER BY id").
		WillReturnRows(
			pgxmock.NewRows(testCarColumns).
				AddRow(1, "Toyota", "Camry", "A123BC", "available", now).
				AddRow(2, "Kia", "Rio", "B456CD", "unavailable", now),
		)

	result, err := storage.List(context.Background())

	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Equal(t, "Toyota", result[0].Brand)
	require.Equal(t, "Kia", result[1].Brand)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListQueryError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectQuery("SELECT .* FROM cars.cars ORDER BY id").
		WillReturnError(errors.New("database error"))

	_, err = storage.List(context.Background())

	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageUpdateStatus(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	now := time.Now()

	mock.ExpectQuery("UPDATE cars.cars").
		WithArgs(int32(1), "unavailable").
		WillReturnRows(
			pgxmock.NewRows(testCarColumns).
				AddRow(1, "Toyota", "Camry", "A123BC", "unavailable", now),
		)

	_, err = storage.UpdateStatus(context.Background(), 1, "unavailable")

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDelete(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectExec("DELETE FROM cars.cars").
		WithArgs(int32(1)).
		WillReturnResult(pgconn.NewCommandTag("DELETE 1"))

	err = storage.Delete(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDeleteNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectExec("DELETE FROM cars.cars").
		WithArgs(int32(99)).
		WillReturnResult(pgconn.NewCommandTag("DELETE 0"))

	err = storage.Delete(context.Background(), 99)

	require.ErrorIs(t, err, models.ErrCarNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDeleteError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectExec("DELETE FROM cars.cars").
		WithArgs(int32(1)).
		WillReturnError(errors.New("database error"))

	err = storage.Delete(context.Background(), 1)

	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestMapErrorRegTaken(t *testing.T) {
	err := &pgconn.PgError{Code: uniqueViolation}

	result := mapError(err)

	require.ErrorIs(t, result, models.ErrRegTaken)
}

func TestMapErrorOther(t *testing.T) {
	original := errors.New("some database error")

	result := mapError(original)

	require.Error(t, result)
	require.ErrorIs(t, result, original)
}
