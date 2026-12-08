// Package lesson_service_api принимает gRPC-запросы к lesson-service и передаёт их в lessonService.
package lesson_service_api

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	lessonv1 "driving-school/internal/pb/lesson/v1"
	"driving-school/internal/services/lessonService"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
type Handler struct {
	lessonv1.UnimplementedLessonServiceServer
	service *lessonService.Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *lessonService.Service) *Handler {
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

	l, err := h.service.Create(ctx, models.CreateLessonInput{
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
