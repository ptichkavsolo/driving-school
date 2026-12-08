package carService

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"driving-school/internal/events"
)

// LogLessonCreated обрабатывает событие LessonCreated из Kafka:
// записывает в лог, что автомобиль занят на занятии.
func LogLessonCreated(_ context.Context, value []byte) error {
	var event events.LessonCreated
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("неверный формат LessonCreated: %w", err)
	}
	slog.Info("car-service: автомобиль занят на занятии",
		"car_id", event.CarID,
		"lesson_id", event.LessonID,
		"start", event.StartTime.Format(time.RFC3339),
		"end", event.EndTime.Format(time.RFC3339))
	return nil
}

// LogLessonCancelled обрабатывает событие LessonCancelled из Kafka:
// записывает в лог, что бронь автомобиля снята.
func LogLessonCancelled(_ context.Context, value []byte) error {
	var event events.LessonCancelled
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("неверный формат LessonCancelled: %w", err)
	}
	slog.Info("car-service: бронь автомобиля снята",
		"car_id", event.CarID,
		"lesson_id", event.LessonID,
		"reason", event.Reason)
	return nil
}
