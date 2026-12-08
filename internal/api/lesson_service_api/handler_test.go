package lesson_service_api

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	lessonv1 "driving-school/internal/pb/lesson/v1"
)

func createLessonRequest() *lessonv1.CreateLessonRequest {
	return &lessonv1.CreateLessonRequest{
		StudentId:    studentID,
		InstructorId: instructorID,
		CarId:        carID,
		StartTime:    "2026-12-15T10:00:00+03:00",
		EndTime:      "2026-12-15T11:30:00+03:00",
	}
}

func TestHandlerCreateLesson(t *testing.T) {
	env := newTestEnv()
	handler := NewHandler(env.service)

	l, err := handler.CreateLesson(context.Background(), createLessonRequest())

	require.NoError(t, err)
	assert.Equal(t, int32(1), l.GetId())
	assert.Equal(t, "planned", l.GetStatus())
	assert.Equal(t, "2026-12-15T10:00:00+03:00", l.GetStartTime())
	assert.Equal(t, "2026-12-15T11:30:00+03:00", l.GetEndTime())
}

func TestHandlerCreateLessonBadTime(t *testing.T) {
	handler := NewHandler(newTestEnv().service)

	req := createLessonRequest()
	req.StartTime = "15.12.2026 10:00"
	_, err := handler.CreateLesson(context.Background(), req)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	assert.Contains(t, status.Convert(err).Message(), "start_time")

	req = createLessonRequest()
	req.EndTime = ""
	_, err = handler.CreateLesson(context.Background(), req)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandlerErrorCodes(t *testing.T) {
	env := newTestEnv()
	handler := NewHandler(env.service)
	ctx := context.Background()

	req := createLessonRequest()
	req.CarId = brokenCarID
	_, err := handler.CreateLesson(ctx, req)
	assert.Equal(t, codes.FailedPrecondition, status.Code(err), "автомобиль недоступен")

	req = createLessonRequest()
	req.InstructorId = 99
	_, err = handler.CreateLesson(ctx, req)
	assert.Equal(t, codes.NotFound, status.Code(err), "инструктор не найден")

	_, err = handler.GetLesson(ctx, &lessonv1.GetLessonRequest{Id: 42})
	assert.Equal(t, codes.NotFound, status.Code(err))

	_, err = handler.UpdateLessonStatus(ctx, &lessonv1.UpdateLessonStatusRequest{Id: 1, Status: "unknown"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	env.storage.err = errors.New("база упала")
	_, err = handler.ListLessons(ctx, &lessonv1.ListLessonsRequest{})
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestHandlerLessonFlow(t *testing.T) {
	env := newTestEnv()
	handler := NewHandler(env.service)
	ctx := context.Background()

	req := createLessonRequest()
	req.StudentId = 0
	created, err := handler.CreateLesson(ctx, req)
	require.NoError(t, err)

	enrolled, err := handler.EnrollStudent(ctx, &lessonv1.EnrollStudentRequest{Id: created.GetId(), StudentId: studentID})
	require.NoError(t, err)
	assert.Equal(t, studentID, enrolled.GetStudentId())

	_, err = handler.EnrollStudent(ctx, &lessonv1.EnrollStudentRequest{Id: created.GetId(), StudentId: studentID})
	assert.Equal(t, codes.FailedPrecondition, status.Code(err))

	schedule, err := handler.GetSchedule(ctx, &lessonv1.GetScheduleRequest{UserId: studentID})
	require.NoError(t, err)
	assert.False(t, schedule.GetFromCache())
	assert.Len(t, schedule.GetLessons(), 1)

	schedule, err = handler.GetSchedule(ctx, &lessonv1.GetScheduleRequest{UserId: studentID})
	require.NoError(t, err)
	assert.True(t, schedule.GetFromCache())

	_, err = handler.GetSchedule(ctx, &lessonv1.GetScheduleRequest{UserId: 0})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	list, err := handler.ListLessons(ctx, &lessonv1.ListLessonsRequest{})
	require.NoError(t, err)
	assert.Len(t, list.GetLessons(), 1)

	got, err := handler.GetLesson(ctx, &lessonv1.GetLessonRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.Equal(t, created.GetId(), got.GetId())

	cancelled, err := handler.CancelLesson(ctx, &lessonv1.CancelLessonRequest{Id: created.GetId(), Reason: "ученик заболел"})
	require.NoError(t, err)
	assert.Equal(t, "cancelled", cancelled.GetStatus())
	assert.Equal(t, "ученик заболел", cancelled.GetCancelReason())

	_, err = handler.CancelLesson(ctx, &lessonv1.CancelLessonRequest{Id: created.GetId()})
	assert.Equal(t, codes.FailedPrecondition, status.Code(err))

	second, err := handler.CreateLesson(ctx, createLessonRequest())
	require.NoError(t, err)
	completed, err := handler.UpdateLessonStatus(ctx, &lessonv1.UpdateLessonStatusRequest{Id: second.GetId(), Status: "completed"})
	require.NoError(t, err)
	assert.Equal(t, "completed", completed.GetStatus())
}
