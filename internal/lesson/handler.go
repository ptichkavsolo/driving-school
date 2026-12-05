package lesson

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	lessonv1 "driving-school/internal/pb/lesson/v1"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
type Handler struct {
	lessonv1.UnimplementedLessonServiceServer
	service *Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateLesson(ctx context.Context, req *lessonv1.CreateLessonRequest) (*lessonv1.Lesson, error) {
	start, err := parseTime("start_time", req.GetStartTime())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	end, err := parseTime("end_time", req.GetEndTime())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	l, err := h.service.Create(ctx, CreateInput{
		StudentID:    req.GetStudentId(),
		InstructorID: req.GetInstructorId(),
		CarID:        req.GetCarId(),
		StartTime:    start,
		EndTime:      end,
	})
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("создано занятие", "id", l.ID, "instructor_id", l.InstructorID, "car_id", l.CarID)
	return toProto(l), nil
}

func (h *Handler) ListLessons(ctx context.Context, _ *lessonv1.ListLessonsRequest) (*lessonv1.ListLessonsResponse, error) {
	lessons, err := h.service.List(ctx)
	if err != nil {
		return nil, toStatus(err)
	}
	return &lessonv1.ListLessonsResponse{Lessons: toProtoList(lessons)}, nil
}

func (h *Handler) GetLesson(ctx context.Context, req *lessonv1.GetLessonRequest) (*lessonv1.Lesson, error) {
	l, err := h.service.Get(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(l), nil
}

func (h *Handler) EnrollStudent(ctx context.Context, req *lessonv1.EnrollStudentRequest) (*lessonv1.Lesson, error) {
	l, err := h.service.Enroll(ctx, req.GetId(), req.GetStudentId())
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("ученик записан на занятие", "lesson_id", l.ID, "student_id", l.StudentID)
	return toProto(l), nil
}

func (h *Handler) CancelLesson(ctx context.Context, req *lessonv1.CancelLessonRequest) (*lessonv1.Lesson, error) {
	l, err := h.service.Cancel(ctx, req.GetId(), req.GetReason())
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("занятие отменено", "id", l.ID, "reason", l.CancelReason)
	return toProto(l), nil
}

func (h *Handler) UpdateLessonStatus(ctx context.Context, req *lessonv1.UpdateLessonStatusRequest) (*lessonv1.Lesson, error) {
	l, err := h.service.UpdateStatus(ctx, req.GetId(), req.GetStatus())
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("изменён статус занятия", "id", l.ID, "status", l.Status)
	return toProto(l), nil
}

func (h *Handler) GetSchedule(ctx context.Context, req *lessonv1.GetScheduleRequest) (*lessonv1.GetScheduleResponse, error) {
	lessons, fromCache, err := h.service.Schedule(ctx, req.GetUserId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &lessonv1.GetScheduleResponse{Lessons: toProtoList(lessons), FromCache: fromCache}, nil
}

// parseTime разбирает время в формате RFC 3339, например 2026-12-15T10:00:00+03:00.
func parseTime(field, value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: укажите время в формате 2026-12-15T10:00:00+03:00", field)
	}
	return t, nil
}

func toProto(l Lesson) *lessonv1.Lesson {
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

func toProtoList(lessons []Lesson) []*lessonv1.Lesson {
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
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrUserNotFound), errors.Is(err, ErrCarNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		slog.Error("внутренняя ошибка lesson-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
