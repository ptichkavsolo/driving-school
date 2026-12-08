// Package lessonstorage хранит занятия в PostgreSQL (таблица lessons.lessons).
package lessonstorage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"driving-school/internal/models"
)

// student_id в базе может быть NULL (ученик ещё не записан).
// COALESCE превращает NULL в 0, чтобы прочитать значение в int32.
const lessonColumns = `id, COALESCE(student_id, 0), instructor_id, car_id,
	start_time, end_time, status, cancel_reason, created_at`

type lessonStorageDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PGStorage struct {
	db lessonStorageDB
}

// NewPGStorage создаёт хранилище поверх пула подключений к PostgreSQL.
func NewPGStorage(db *pgxpool.Pool) *PGStorage {
	return &PGStorage{db: db}
}

func (s *PGStorage) Create(ctx context.Context, l models.Lesson) (models.Lesson, error) {
	// NULLIF($1, 0): если ученика нет (0), в базу пишется NULL.
	row := s.db.QueryRow(ctx, `
		INSERT INTO lessons.lessons (student_id, instructor_id, car_id, start_time, end_time, status)
		VALUES (NULLIF($1::integer, 0), $2, $3, $4, $5, $6)
		RETURNING `+lessonColumns,
		l.StudentID, l.InstructorID, l.CarID, l.StartTime, l.EndTime, l.Status)
	return scanLesson(row)
}

func (s *PGStorage) GetByID(ctx context.Context, id int32) (models.Lesson, error) {
	row := s.db.QueryRow(ctx, `SELECT `+lessonColumns+` FROM lessons.lessons WHERE id = $1`, id)
	return scanLesson(row)
}

func (s *PGStorage) List(ctx context.Context) ([]models.Lesson, error) {
	return s.query(ctx, `SELECT `+lessonColumns+` FROM lessons.lessons ORDER BY start_time, id`)
}

func (s *PGStorage) ListPlannedByInstructor(ctx context.Context, instructorID int32) ([]models.Lesson, error) {
	return s.query(ctx, `
		SELECT `+lessonColumns+` FROM lessons.lessons
		WHERE instructor_id = $1 AND status = 'planned'
		ORDER BY start_time`, instructorID)
}

func (s *PGStorage) ListPlannedByCar(ctx context.Context, carID int32) ([]models.Lesson, error) {
	return s.query(ctx, `
		SELECT `+lessonColumns+` FROM lessons.lessons
		WHERE car_id = $1 AND status = 'planned'
		ORDER BY start_time`, carID)
}

// ListScheduleForUser — запланированные занятия, которые ещё не закончились,
// где пользователь ученик или инструктор.
func (s *PGStorage) ListScheduleForUser(ctx context.Context, userID int32, from time.Time) ([]models.Lesson, error) {
	return s.query(ctx, `
		SELECT `+lessonColumns+` FROM lessons.lessons
		WHERE status = 'planned'
		  AND end_time > $2
		  AND (student_id = $1 OR instructor_id = $1)
		ORDER BY start_time`, userID, from)
}

func (s *PGStorage) SetStudent(ctx context.Context, id, studentID int32) (models.Lesson, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE lessons.lessons SET student_id = $2 WHERE id = $1
		RETURNING `+lessonColumns, id, studentID)
	return scanLesson(row)
}

func (s *PGStorage) SetStatus(ctx context.Context, id int32, status, reason string) (models.Lesson, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE lessons.lessons SET status = $2, cancel_reason = $3 WHERE id = $1
		RETURNING `+lessonColumns, id, status, reason)
	return scanLesson(row)
}

// query выполняет SELECT и читает все строки.
func (s *PGStorage) query(ctx context.Context, sql string, args ...any) ([]models.Lesson, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		l, err := scanLesson(rows)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка базы данных: %w", err)
	}
	return lessons, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanLesson(row scanner) (models.Lesson, error) {
	var l models.Lesson
	err := row.Scan(&l.ID, &l.StudentID, &l.InstructorID, &l.CarID,
		&l.StartTime, &l.EndTime, &l.Status, &l.CancelReason, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Lesson{}, models.ErrLessonNotFound
	}
	if err != nil {
		return models.Lesson{}, fmt.Errorf("ошибка базы данных: %w", err)
	}
	return l, nil
}
