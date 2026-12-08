package models

import "time"

// Статусы занятия.
const (
	LessonStatusPlanned   = "planned"   // запланировано
	LessonStatusCompleted = "completed" // проведено
	LessonStatusCancelled = "cancelled" // отменено
)

// Lesson — практическое занятие по вождению.
type Lesson struct {
	ID           int32
	StudentID    int32 // 0, если ученик ещё не записан
	InstructorID int32
	CarID        int32
	StartTime    time.Time
	EndTime      time.Time
	Status       string
	CancelReason string
	CreatedAt    time.Time
}

// CreateLessonInput — данные для создания занятия.
type CreateLessonInput struct {
	StudentID    int32
	InstructorID int32
	CarID        int32
	StartTime    time.Time
	EndTime      time.Time
}
