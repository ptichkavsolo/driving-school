package lesson_service_api

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	lessonv1 "driving-school/internal/pb/lesson/v1"
)

// parseTime разбирает время в формате RFC 3339, например 2026-12-15T10:00:00+03:00.
func parseTime(field, value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: укажите время в формате 2026-12-15T10:00:00+03:00", field)
	}
	return t, nil
}

func toProto(l models.Lesson) *lessonv1.Lesson {
	return &lessonv1.Lesson{
		Id:           l.ID,
		StudentId:    l.StudentID,
		InstructorId: l.InstructorID,
		CarId:        l.CarID,
		StartTime:    l.StartTime.Format(time.RFC3339),
		EndTime:      l.EndTime.Format(time.RFC3339),
		Status:       l.Status,
		CancelReason: l.CancelReason,
		CreatedAt:    l.CreatedAt.Format(time.RFC3339),
	}
}

func toProtoList(lessons []models.Lesson) []*lessonv1.Lesson {
	result := make([]*lessonv1.Lesson, 0, len(lessons))
	for _, l := range lessons {
		result = append(result, toProto(l))
	}
	return result
}

// toStatus выбирает код ответа gRPC. api-gateway переводит его в HTTP-код:
// NotFound → 404, InvalidArgument и FailedPrecondition → 400, Internal → 500.
func toStatus(err error) error {
	switch {
	case errors.Is(err, models.ErrLessonNotFound), errors.Is(err, models.ErrUserNotFound), errors.Is(err, models.ErrCarNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		slog.Error("внутренняя ошибка lesson-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
