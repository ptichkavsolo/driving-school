// Package lessonService — основной сервис проекта: занятия, запись учеников и расписание.
//
//   - internal/api/lesson_service_api принимает gRPC-запросы;
//   - internal/services/lessonService содержит проверки и логику (этот пакет);
//   - internal/storage/lessonstorage работает с таблицей lessons.lessons;
//   - internal/storage/redisstorage кэширует расписание в Redis;
//   - internal/clients вызывает user-service и car-service по gRPC.
package lessonService

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"driving-school/internal/events"
	"driving-school/internal/models"
)

// Причины отмены.
const (
	ReasonCarUnavailable = "автомобиль недоступен"
	defaultCancelReason  = "отменено вручную"
)

// Storage — хранилище занятий.
type Storage interface {
	Create(ctx context.Context, l models.Lesson) (models.Lesson, error)
	GetByID(ctx context.Context, id int32) (models.Lesson, error)
	List(ctx context.Context) ([]models.Lesson, error)
	ListPlannedByInstructor(ctx context.Context, instructorID int32) ([]models.Lesson, error)
	ListPlannedByCar(ctx context.Context, carID int32) ([]models.Lesson, error)
	ListScheduleForUser(ctx context.Context, userID int32, from time.Time) ([]models.Lesson, error)
	SetStudent(ctx context.Context, id, studentID int32) (models.Lesson, error)
	SetStatus(ctx context.Context, id int32, status, reason string) (models.Lesson, error)
}

// UserChecker узнаёт роль пользователя. Настоящая реализация ходит в user-service по gRPC.
type UserChecker interface {
	GetUserRole(ctx context.Context, id int32) (string, error)
}

// CarChecker узнаёт, доступен ли автомобиль. Настоящая реализация ходит в car-service по gRPC.
type CarChecker interface {
	IsCarAvailable(ctx context.Context, id int32) (bool, error)
}

// Cache хранит расписание пользователей. Настоящая реализация — Redis.
type Cache interface {
	GetSchedule(ctx context.Context, userID int32) ([]models.Lesson, bool, error)
	SetSchedule(ctx context.Context, userID int32, lessons []models.Lesson) error
	DeleteSchedule(ctx context.Context, userIDs ...int32) error
}

// Publisher отправляет события в Kafka.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, event any) error
}

// Service содержит логику работы с занятиями.
type Service struct {
	storage   Storage
	users     UserChecker
	cars      CarChecker
	cache     Cache
	publisher Publisher
	now       func() time.Time // текущее время; в тестах подменяется
}

// NewService создаёт сервис занятий.
func NewService(storage Storage, users UserChecker, cars CarChecker, cache Cache, publisher Publisher) *Service {
	return &Service{
		storage:   storage,
		users:     users,
		cars:      cars,
		cache:     cache,
		publisher: publisher,
		now:       time.Now,
	}
}

// SetClock подменяет источник текущего времени. Нужна тестам других пакетов.
func (s *Service) SetClock(now func() time.Time) {
	s.now = now
}

// Create создаёт занятие после всех проверок:
//  1. время окончания позже времени начала;
//  2. инструктор существует и у него роль instructor (gRPC в user-service);
//  3. ученик, если указан, существует и у него роль student (gRPC в user-service);
//  4. автомобиль существует и доступен (gRPC в car-service);
//  5. у инструктора и у автомобиля нет пересекающихся занятий.
func (s *Service) Create(ctx context.Context, in models.CreateLessonInput) (models.Lesson, error) {
	if in.InstructorID <= 0 {
		return models.Lesson{}, fmt.Errorf("%w: укажите instructor_id", models.ErrInvalid)
	}
	if in.CarID <= 0 {
		return models.Lesson{}, fmt.Errorf("%w: укажите car_id", models.ErrInvalid)
	}
	if in.StudentID < 0 {
		return models.Lesson{}, fmt.Errorf("%w: student_id не может быть отрицательным", models.ErrInvalid)
	}
	if !in.EndTime.After(in.StartTime) {
		return models.Lesson{}, fmt.Errorf("%w: время окончания должно быть позже времени начала", models.ErrInvalid)
	}

	if err := s.checkRole(ctx, in.InstructorID, models.RoleInstructor); err != nil {
		return models.Lesson{}, err
	}
	if in.StudentID != 0 {
		if err := s.checkRole(ctx, in.StudentID, models.RoleStudent); err != nil {
			return models.Lesson{}, err
		}
	}
	if err := s.checkCar(ctx, in.CarID); err != nil {
		return models.Lesson{}, err
	}
	if err := s.checkOverlaps(ctx, in.InstructorID, in.CarID, in.StartTime, in.EndTime); err != nil {
		return models.Lesson{}, err
	}

	created, err := s.storage.Create(ctx, models.Lesson{
		StudentID:    in.StudentID,
		InstructorID: in.InstructorID,
		CarID:        in.CarID,
		StartTime:    in.StartTime,
		EndTime:      in.EndTime,
		Status:       models.LessonStatusPlanned,
	})
	if err != nil {
		return models.Lesson{}, err
	}

	s.forgetSchedule(ctx, created)
	s.publish(ctx, events.TopicLessonCreated, created.ID, events.LessonCreated{
		LessonID:     created.ID,
		StudentID:    created.StudentID,
		InstructorID: created.InstructorID,
		CarID:        created.CarID,
		StartTime:    created.StartTime,
		EndTime:      created.EndTime,
	})
	return created, nil
}

// Get возвращает занятие по ID.
func (s *Service) Get(ctx context.Context, id int32) (models.Lesson, error) {
	return s.storage.GetByID(ctx, id)
}

// List возвращает все занятия.
func (s *Service) List(ctx context.Context) ([]models.Lesson, error) {
	return s.storage.List(ctx)
}

// Enroll записывает ученика на запланированное занятие, где ученика ещё нет.
func (s *Service) Enroll(ctx context.Context, lessonID, studentID int32) (models.Lesson, error) {
	if studentID <= 0 {
		return models.Lesson{}, fmt.Errorf("%w: укажите student_id", models.ErrInvalid)
	}
	l, err := s.storage.GetByID(ctx, lessonID)
	if err != nil {
		return models.Lesson{}, err
	}
	if l.Status != models.LessonStatusPlanned {
		return models.Lesson{}, fmt.Errorf("%w: записаться можно только на запланированное занятие, статус занятия %s", models.ErrConflict, l.Status)
	}
	if l.StudentID != 0 {
		return models.Lesson{}, fmt.Errorf("%w: на занятие %d уже записан ученик %d", models.ErrConflict, l.ID, l.StudentID)
	}
	if err := s.checkRole(ctx, studentID, models.RoleStudent); err != nil {
		return models.Lesson{}, err
	}

	updated, err := s.storage.SetStudent(ctx, lessonID, studentID)
	if err != nil {
		return models.Lesson{}, err
	}
	s.forgetSchedule(ctx, updated)
	return updated, nil
}

// Cancel отменяет запланированное занятие и отправляет событие LessonCancelled.
func (s *Service) Cancel(ctx context.Context, id int32, reason string) (models.Lesson, error) {
	l, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return models.Lesson{}, err
	}
	if l.Status != models.LessonStatusPlanned {
		return models.Lesson{}, fmt.Errorf("%w: отменить можно только запланированное занятие, статус занятия %s", models.ErrConflict, l.Status)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = defaultCancelReason
	}

	updated, err := s.storage.SetStatus(ctx, id, models.LessonStatusCancelled, reason)
	if err != nil {
		return models.Lesson{}, err
	}
	s.forgetSchedule(ctx, updated)
	s.publish(ctx, events.TopicLessonCancelled, updated.ID, events.LessonCancelled{
		LessonID: updated.ID,
		CarID:    updated.CarID,
		Reason:   reason,
	})
	return updated, nil
}

// UpdateStatus меняет статус занятия: completed (проведено) или cancelled (отменено).
func (s *Service) UpdateStatus(ctx context.Context, id int32, status string) (models.Lesson, error) {
	switch strings.TrimSpace(status) {
	case models.LessonStatusCancelled:
		return s.Cancel(ctx, id, "")
	case models.LessonStatusCompleted:
		l, err := s.storage.GetByID(ctx, id)
		if err != nil {
			return models.Lesson{}, err
		}
		if l.Status != models.LessonStatusPlanned {
			return models.Lesson{}, fmt.Errorf("%w: отметить проведённым можно только запланированное занятие, статус занятия %s", models.ErrConflict, l.Status)
		}
		updated, err := s.storage.SetStatus(ctx, id, models.LessonStatusCompleted, "")
		if err != nil {
			return models.Lesson{}, err
		}
		s.forgetSchedule(ctx, updated)
		return updated, nil
	case models.LessonStatusPlanned:
		return models.Lesson{}, fmt.Errorf("%w: вернуть занятие в статус planned нельзя", models.ErrConflict)
	default:
		return models.Lesson{}, fmt.Errorf("%w: статус должен быть completed или cancelled", models.ErrInvalid)
	}
}

// Schedule возвращает будущие запланированные занятия ученика или инструктора.
// Сначала ищет в кэше Redis, при промахе читает PostgreSQL и кладёт результат в кэш.
// Второе значение равно true, если ответ взят из кэша.
func (s *Service) Schedule(ctx context.Context, userID int32) ([]models.Lesson, bool, error) {
	if userID <= 0 {
		return nil, false, fmt.Errorf("%w: укажите user_id", models.ErrInvalid)
	}

	cached, found, err := s.cache.GetSchedule(ctx, userID)
	if err != nil {
		// Без кэша сервис продолжает работать: данные берутся из базы.
		slog.Warn("не удалось прочитать кэш Redis, читаю из PostgreSQL", "error", err)
	}
	if found {
		slog.Info("расписание взято из кэша Redis (cache hit)", "user_id", userID)
		return cached, true, nil
	}

	slog.Info("расписания нет в кэше (cache miss), читаю из PostgreSQL", "user_id", userID)
	lessons, err := s.storage.ListScheduleForUser(ctx, userID, s.now())
	if err != nil {
		return nil, false, err
	}
	if err := s.cache.SetSchedule(ctx, userID, lessons); err != nil {
		slog.Warn("не удалось сохранить расписание в Redis", "error", err)
	}
	return lessons, false, nil
}

// HandleCarUnavailable обрабатывает событие CarUnavailable из Kafka:
// отменяет все будущие запланированные занятия с этим автомобилем.
func (s *Service) HandleCarUnavailable(ctx context.Context, value []byte) error {
	var event events.CarUnavailable
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("неверный формат CarUnavailable: %w", err)
	}

	lessons, err := s.storage.ListPlannedByCar(ctx, event.CarID)
	if err != nil {
		return err
	}

	now := s.now()
	cancelled := 0
	var errs []error
	for _, l := range lessons {
		if !l.StartTime.After(now) {
			continue // уже начавшиеся занятия не трогаем
		}
		if _, err := s.Cancel(ctx, l.ID, ReasonCarUnavailable); err != nil {
			errs = append(errs, err)
			continue
		}
		cancelled++
	}
	slog.Info("обработано событие CarUnavailable", "car_id", event.CarID, "cancelled_lessons", cancelled)
	return errors.Join(errs...)
}

// Overlaps сообщает, пересекаются ли два промежутка времени.
// Занятия, которые стыкуются (10:00–11:00 и 11:00–12:00), не пересекаются.
func Overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

// checkRole проверяет через user-service, что пользователь существует и роль подходит.
func (s *Service) checkRole(ctx context.Context, userID int32, wantRole string) error {
	role, err := s.users.GetUserRole(ctx, userID)
	if errors.Is(err, models.ErrUserNotFound) {
		return fmt.Errorf("%w: id %d", models.ErrUserNotFound, userID)
	}
	if err != nil {
		return fmt.Errorf("не удалось проверить пользователя %d в user-service: %w", userID, err)
	}
	if role != wantRole {
		return fmt.Errorf("%w: у пользователя %d роль %s, а нужна %s", models.ErrInvalid, userID, role, wantRole)
	}
	return nil
}

// checkCar проверяет через car-service, что автомобиль существует и доступен.
func (s *Service) checkCar(ctx context.Context, carID int32) error {
	available, err := s.cars.IsCarAvailable(ctx, carID)
	if errors.Is(err, models.ErrCarNotFound) {
		return fmt.Errorf("%w: id %d", models.ErrCarNotFound, carID)
	}
	if err != nil {
		return fmt.Errorf("не удалось проверить автомобиль %d в car-service: %w", carID, err)
	}
	if !available {
		return fmt.Errorf("%w: автомобиль %d сейчас недоступен", models.ErrConflict, carID)
	}
	return nil
}

// checkOverlaps проверяет, что у инструктора и у автомобиля нет занятий в это время.
func (s *Service) checkOverlaps(ctx context.Context, instructorID, carID int32, start, end time.Time) error {
	busy, err := s.storage.ListPlannedByInstructor(ctx, instructorID)
	if err != nil {
		return err
	}
	if l, found := findOverlap(busy, start, end); found {
		return fmt.Errorf("%w: у инструктора уже есть занятие %d с %s до %s",
			models.ErrConflict, l.ID, l.StartTime.Format(time.RFC3339), l.EndTime.Format(time.RFC3339))
	}

	busy, err = s.storage.ListPlannedByCar(ctx, carID)
	if err != nil {
		return err
	}
	if l, found := findOverlap(busy, start, end); found {
		return fmt.Errorf("%w: автомобиль уже занят на занятии %d с %s до %s",
			models.ErrConflict, l.ID, l.StartTime.Format(time.RFC3339), l.EndTime.Format(time.RFC3339))
	}
	return nil
}

func findOverlap(lessons []models.Lesson, start, end time.Time) (models.Lesson, bool) {
	for _, l := range lessons {
		if Overlaps(l.StartTime, l.EndTime, start, end) {
			return l, true
		}
	}
	return models.Lesson{}, false
}

// forgetSchedule удаляет из кэша расписание инструктора и ученика занятия,
// чтобы следующий запрос получил свежие данные из базы.
func (s *Service) forgetSchedule(ctx context.Context, l models.Lesson) {
	ids := []int32{l.InstructorID}
	if l.StudentID != 0 {
		ids = append(ids, l.StudentID)
	}
	if err := s.cache.DeleteSchedule(ctx, ids...); err != nil {
		slog.Warn("не удалось очистить кэш расписания", "error", err)
	}
}

// publish отправляет событие. Занятие к этому моменту уже сохранено,
// поэтому сбой Kafka не отменяет операцию, а пишется в лог.
func (s *Service) publish(ctx context.Context, topic string, lessonID int32, event any) {
	key := strconv.Itoa(int(lessonID))
	if err := s.publisher.Publish(ctx, topic, key, event); err != nil {
		slog.Error("занятие сохранено, но событие не отправлено в Kafka", "topic", topic, "lesson_id", lessonID, "error", err)
	}
}
