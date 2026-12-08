package lessonstorage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/require"

	"driving-school/internal/models"
)

var testLessonColumns = []string{
	"id",
	"student_id",
	"instructor_id",
	"car_id",
	"start_time",
	"end_time",
	"status",
	"cancel_reason",
	"created_at",
}

func TestStorageCreate(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	ctx := context.Background()

	start := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	created := time.Now()

	lesson := models.Lesson{
		StudentID:    2,
		InstructorID: 3,
		CarID:        4,
		StartTime:    start,
		EndTime:      end,
		Status:       "planned",
	}

	mock.ExpectQuery("INSERT INTO lessons\\.lessons").
		WithArgs(lesson.StudentID, lesson.InstructorID, lesson.CarID,
			lesson.StartTime, lesson.EndTime, lesson.Status).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", created),
		)

	result, err := storage.Create(ctx, lesson)

	require.NoError(t, err)
	require.Equal(t, int32(1), result.ID)
	require.Equal(t, lesson.StudentID, result.StudentID)
	require.Equal(t, lesson.InstructorID, result.InstructorID)
	require.Equal(t, lesson.CarID, result.CarID)
	require.Equal(t, lesson.Status, result.Status)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageCreateWithoutStudent(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	start := time.Now()
	end := start.Add(time.Hour)

	lesson := models.Lesson{
		StudentID:    0,
		InstructorID: 3,
		CarID:        4,
		StartTime:    start,
		EndTime:      end,
		Status:       "planned",
	}

	mock.ExpectQuery("INSERT INTO lessons\\.lessons").
		WithArgs(int32(0), lesson.InstructorID, lesson.CarID,
			lesson.StartTime, lesson.EndTime, lesson.Status).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 0, 3, 4, start, end, "planned", "", time.Now()),
		)

	result, err := storage.Create(context.Background(), lesson)

	require.NoError(t, err)
	require.Zero(t, result.StudentID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageCreateError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	dbErr := errors.New("database error")

	mock.ExpectQuery("INSERT INTO lessons\\.lessons").
		WithArgs(
			int32(0),
			int32(0),
			int32(0),
			time.Time{},
			time.Time{},
			"",
		).
		WillReturnError(dbErr)

	_, err = storage.Create(context.Background(), models.Lesson{})

	require.ErrorIs(t, err, dbErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByID(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	start := time.Now()
	end := start.Add(time.Hour)
	created := time.Now()

	mock.ExpectQuery("SELECT .* FROM lessons\\.lessons WHERE id").
		WithArgs(int32(1)).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", created),
		)

	result, err := storage.GetByID(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, int32(1), result.ID)
	require.Equal(t, int32(2), result.StudentID)
	require.Equal(t, int32(3), result.InstructorID)
	require.Equal(t, int32(4), result.CarID)
	require.Equal(t, "planned", result.Status)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageGetByIDNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectQuery("SELECT .* FROM lessons\\.lessons WHERE id").
		WithArgs(int32(99)).
		WillReturnError(pgx.ErrNoRows)

	_, err = storage.GetByID(context.Background(), 99)

	require.ErrorIs(t, err, models.ErrLessonNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageList(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	start := time.Now()
	end := start.Add(time.Hour)
	created := time.Now()

	mock.ExpectQuery("SELECT .* FROM lessons\\.lessons ORDER BY start_time, id").
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", created).
				AddRow(2, 5, 6, 7, start.Add(2*time.Hour),
					end.Add(2*time.Hour), "completed", "", created),
		)

	result, err := storage.List(context.Background())

	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Equal(t, int32(1), result[0].ID)
	require.Equal(t, int32(2), result[1].ID)
	require.Equal(t, "planned", result[0].Status)
	require.Equal(t, "completed", result[1].Status)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListQueryError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	dbErr := errors.New("database error")

	mock.ExpectQuery("SELECT .* FROM lessons\\.lessons ORDER BY start_time, id").
		WillReturnError(dbErr)

	_, err = storage.List(context.Background())

	require.ErrorIs(t, err, dbErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListPlannedByInstructor(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	start := time.Now()
	end := start.Add(time.Hour)

	mock.ExpectQuery("WHERE instructor_id = \\$1 AND status = 'planned'").
		WithArgs(int32(3)).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", time.Now()),
		)

	result, err := storage.ListPlannedByInstructor(context.Background(), 3)

	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, int32(3), result[0].InstructorID)
	require.Equal(t, "planned", result[0].Status)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListPlannedByCar(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	start := time.Now()
	end := start.Add(time.Hour)

	mock.ExpectQuery("WHERE car_id = \\$1 AND status = 'planned'").
		WithArgs(int32(4)).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", time.Now()),
		)

	result, err := storage.ListPlannedByCar(context.Background(), 4)

	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, int32(4), result[0].CarID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageListScheduleForUser(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	from := time.Now()
	start := from.Add(time.Hour)
	end := start.Add(time.Hour)

	mock.ExpectQuery("end_time > \\$2").
		WithArgs(int32(2), from).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "planned", "", time.Now()),
		)

	result, err := storage.ListScheduleForUser(context.Background(), 2, from)

	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, int32(2), result[0].StudentID)
	require.Equal(t, "planned", result[0].Status)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageSetStudent(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	start := time.Now()
	end := start.Add(time.Hour)

	mock.ExpectQuery("UPDATE lessons\\.lessons SET student_id").
		WithArgs(int32(1), int32(5)).
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 5, 3, 4, start, end, "planned", "", time.Now()),
		)

	result, err := storage.SetStudent(context.Background(), 1, 5)

	require.NoError(t, err)
	require.Equal(t, int32(5), result.StudentID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageSetStatus(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}
	start := time.Now()
	end := start.Add(time.Hour)

	mock.ExpectQuery("UPDATE lessons\\.lessons SET status").
		WithArgs(int32(1), "cancelled", "Instructor unavailable").
		WillReturnRows(
			pgxmock.NewRows(testLessonColumns).
				AddRow(1, 2, 3, 4, start, end, "cancelled",
					"Instructor unavailable", time.Now()),
		)

	result, err := storage.SetStatus(
		context.Background(),
		1,
		"cancelled",
		"Instructor unavailable",
	)

	require.NoError(t, err)
	require.Equal(t, "cancelled", result.Status)
	require.Equal(t, "Instructor unavailable", result.CancelReason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStorageSetStudentNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	storage := &PGStorage{db: mock}

	mock.ExpectQuery("UPDATE lessons\\.lessons SET student_id").
		WithArgs(int32(99), int32(5)).
		WillReturnError(pgx.ErrNoRows)

	_, err = storage.SetStudent(context.Background(), 99, 5)

	require.ErrorIs(t, err, models.ErrLessonNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
