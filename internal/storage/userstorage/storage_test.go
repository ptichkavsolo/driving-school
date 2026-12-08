package userstorage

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

var testUserColumns = []string{
	"id",
	"full_name",
	"email",
	"password_hash",
	"role",
	"phone",
	"created_at",
}

func newUserMock(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.Close()
	})
	return mock
}

func TestStorageCreate(t *testing.T) {
	mock := newUserMock(t)
	now := time.Now()

	mock.ExpectQuery("INSERT INTO users.users").
		WithArgs("Test User", "test@example.com", "hash", "student", "123").
		WillReturnRows(pgxmock.NewRows(testUserColumns).
			AddRow(1, "Test User", "test@example.com", "hash", "student", "123", now))

	storage := &PGStorage{db: mock}
	u, err := storage.Create(context.Background(), models.User{
		FullName:     "Test User",
		Email:        "test@example.com",
		PasswordHash: "hash",
		Role:         "student",
		Phone:        "123",
	})

	require.NoError(t, err)
	require.Equal(t, int32(1), u.ID)
	require.Equal(t, "test@example.com", u.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByID(t *testing.T) {
	mock := newUserMock(t)
	now := time.Now()

	mock.ExpectQuery("SELECT .* FROM users.users WHERE id").
		WithArgs(int32(1)).
		WillReturnRows(pgxmock.NewRows(testUserColumns).
			AddRow(1, "Test User", "test@example.com", "hash", "student", "123", now))

	storage := &PGStorage{db: mock}
	u, err := storage.GetByID(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, "Test User", u.FullName)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByIDNotFound(t *testing.T) {
	mock := newUserMock(t)

	mock.ExpectQuery("SELECT .* FROM users.users WHERE id").
		WithArgs(int32(999)).
		WillReturnError(pgx.ErrNoRows)

	storage := &PGStorage{db: mock}
	_, err := storage.GetByID(context.Background(), 999)

	require.ErrorIs(t, err, models.ErrUserNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageList(t *testing.T) {
	mock := newUserMock(t)
	now := time.Now()

	mock.ExpectQuery("SELECT .* FROM users.users").
		WithArgs("student").
		WillReturnRows(pgxmock.NewRows(testUserColumns).
			AddRow(1, "User One", "one@example.com", "hash1", "student", "111", now).
			AddRow(2, "User Two", "two@example.com", "hash2", "student", "222", now))

	storage := &PGStorage{db: mock}
	users, err := storage.List(context.Background(), "student")

	require.NoError(t, err)
	require.Len(t, users, 2)
	require.Equal(t, "User One", users[0].FullName)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListQueryError(t *testing.T) {
	mock := newUserMock(t)

	mock.ExpectQuery("SELECT .* FROM users.users").
		WithArgs("").
		WillReturnError(errors.New("database error"))

	storage := &PGStorage{db: mock}
	_, err := storage.List(context.Background(), "")

	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageUpdate(t *testing.T) {
	mock := newUserMock(t)
	now := time.Now()

	mock.ExpectQuery("UPDATE users.users").
		WithArgs(int32(1), "Updated User", "new@example.com", "instructor", "456").
		WillReturnRows(pgxmock.NewRows(testUserColumns).
			AddRow(1, "Updated User", "new@example.com", "hash", "instructor", "456", now))

	storage := &PGStorage{db: mock}
	u, err := storage.Update(context.Background(), models.User{
		ID:       1,
		FullName: "Updated User",
		Email:    "new@example.com",
		Role:     "instructor",
		Phone:    "456",
	})

	require.NoError(t, err)
	require.Equal(t, "Updated User", u.FullName)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDelete(t *testing.T) {
	mock := newUserMock(t)

	mock.ExpectExec("DELETE FROM users.users").
		WithArgs(int32(1)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	storage := &PGStorage{db: mock}
	err := storage.Delete(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDeleteNotFound(t *testing.T) {
	mock := newUserMock(t)

	mock.ExpectExec("DELETE FROM users.users").
		WithArgs(int32(999)).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	storage := &PGStorage{db: mock}
	err := storage.Delete(context.Background(), 999)

	require.ErrorIs(t, err, models.ErrUserNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageDeleteError(t *testing.T) {
	mock := newUserMock(t)

	mock.ExpectExec("DELETE FROM users.users").
		WithArgs(int32(1)).
		WillReturnError(errors.New("database error"))

	storage := &PGStorage{db: mock}
	err := storage.Delete(context.Background(), 1)

	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestMapErrorEmailTaken(t *testing.T) {
	err := mapError(&pgconn.PgError{Code: "23505"})
	require.ErrorIs(t, err, models.ErrEmailTaken)
}

func TestMapErrorOtherError(t *testing.T) {
	original := errors.New("database error")
	err := mapError(original)
	require.ErrorIs(t, err, original)
}
