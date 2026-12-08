package lesson_service_api

import (
	"context"
	"sort"
	"time"

	"driving-school/internal/models"
	"driving-school/internal/services/lessonService"
)

// ---------- Заглушки вместо PostgreSQL, gRPC-клиентов, Redis и Kafka ----------

type fakeStorage struct {
	lessons map[int32]models.Lesson
	nextID  int32
	err     error
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{lessons: map[int32]models.Lesson{}}
}

func (f *fakeStorage) Create(_ context.Context, l models.Lesson) (models.Lesson, error) {
	if f.err != nil {
		return models.Lesson{}, f.err
	}
	f.nextID++
	l.ID = f.nextID
	l.CreatedAt = testNow
	f.lessons[l.ID] = l
	return l, nil
}

func (f *fakeStorage) GetByID(_ context.Context, id int32) (models.Lesson, error) {
	if f.err != nil {
		return models.Lesson{}, f.err
	}
	l, ok := f.lessons[id]
	if !ok {
		return models.Lesson{}, models.ErrLessonNotFound
	}
	return l, nil
}

func (f *fakeStorage) List(_ context.Context) ([]models.Lesson, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.filter(func(models.Lesson) bool { return true }), nil
}

func (f *fakeStorage) ListPlannedByInstructor(_ context.Context, instructorID int32) ([]models.Lesson, error) {
	return f.filter(func(l models.Lesson) bool {
		return l.Status == models.LessonStatusPlanned && l.InstructorID == instructorID
	}), f.err
}

func (f *fakeStorage) ListPlannedByCar(_ context.Context, carID int32) ([]models.Lesson, error) {
	return f.filter(func(l models.Lesson) bool { return l.Status == models.LessonStatusPlanned && l.CarID == carID }), f.err
}

func (f *fakeStorage) ListScheduleForUser(_ context.Context, userID int32, from time.Time) ([]models.Lesson, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.filter(func(l models.Lesson) bool {
		return l.Status == models.LessonStatusPlanned && l.EndTime.After(from) &&
			(l.StudentID == userID || l.InstructorID == userID)
	}), nil
}

func (f *fakeStorage) SetStudent(_ context.Context, id, studentID int32) (models.Lesson, error) {
	l, ok := f.lessons[id]
	if !ok {
		return models.Lesson{}, models.ErrLessonNotFound
	}
	l.StudentID = studentID
	f.lessons[id] = l
	return l, nil
}

func (f *fakeStorage) SetStatus(_ context.Context, id int32, status, reason string) (models.Lesson, error) {
	l, ok := f.lessons[id]
	if !ok {
		return models.Lesson{}, models.ErrLessonNotFound
	}
	l.Status = status
	l.CancelReason = reason
	f.lessons[id] = l
	return l, nil
}

func (f *fakeStorage) filter(keep func(models.Lesson) bool) []models.Lesson {
	var result []models.Lesson
	for _, l := range f.lessons {
		if keep(l) {
			result = append(result, l)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

// fakeUsers отвечает вместо user-service: id → роль.
type fakeUsers struct {
	roles map[int32]string
	err   error
}

func (f *fakeUsers) GetUserRole(_ context.Context, id int32) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	role, ok := f.roles[id]
	if !ok {
		return "", models.ErrUserNotFound
	}
	return role, nil
}

// fakeCars отвечает вместо car-service: id → доступен ли автомобиль.
type fakeCars struct {
	available map[int32]bool
	err       error
}

func (f *fakeCars) IsCarAvailable(_ context.Context, id int32) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	available, ok := f.available[id]
	if !ok {
		return false, models.ErrCarNotFound
	}
	return available, nil
}

// fakeCache хранит расписание в map и запоминает, чей кэш удалялся.
type fakeCache struct {
	data    map[int32][]models.Lesson
	deleted []int32
	err     error
}

func (f *fakeCache) GetSchedule(_ context.Context, userID int32) ([]models.Lesson, bool, error) {
	if f.err != nil {
		return nil, false, f.err
	}
	lessons, ok := f.data[userID]
	return lessons, ok, nil
}

func (f *fakeCache) SetSchedule(_ context.Context, userID int32, lessons []models.Lesson) error {
	if f.err != nil {
		return f.err
	}
	f.data[userID] = lessons
	return nil
}

func (f *fakeCache) DeleteSchedule(_ context.Context, userIDs ...int32) error {
	f.deleted = append(f.deleted, userIDs...)
	for _, id := range userIDs {
		delete(f.data, id)
	}
	return f.err
}

type published struct {
	topic string
	key   string
	event any
}

type fakePublisher struct {
	sent []published
	err  error
}

func (p *fakePublisher) Publish(_ context.Context, topic, key string, event any) error {
	p.sent = append(p.sent, published{topic: topic, key: key, event: event})
	return p.err
}

// ---------- Тестовые данные ----------

// testNow — «текущее время» в тестах.
var testNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

const (
	studentID    int32 = 1
	instructorID int32 = 2
	adminID      int32 = 3
	carID        int32 = 10
	brokenCarID  int32 = 11
)

type testEnv struct {
	service   *lessonService.Service
	storage   *fakeStorage
	users     *fakeUsers
	cars      *fakeCars
	cache     *fakeCache
	publisher *fakePublisher
}

func newTestEnv() *testEnv {
	env := &testEnv{
		storage:   newFakeStorage(),
		users:     &fakeUsers{roles: map[int32]string{studentID: models.RoleStudent, instructorID: models.RoleInstructor, adminID: "admin"}},
		cars:      &fakeCars{available: map[int32]bool{carID: true, brokenCarID: false}},
		cache:     &fakeCache{data: map[int32][]models.Lesson{}},
		publisher: &fakePublisher{},
	}
	env.service = lessonService.NewService(env.storage, env.users, env.cars, env.cache, env.publisher)
	env.service.SetClock(func() time.Time { return testNow })
	return env
}

// at возвращает момент времени 15 декабря 2026 года в указанный час.
func at(hour, minute int) time.Time {
	return time.Date(2026, 12, 15, hour, minute, 0, 0, time.UTC)
}

func lessonInput(startHour, endHour int) models.CreateLessonInput {
	return models.CreateLessonInput{
		StudentID:    studentID,
		InstructorID: instructorID,
		CarID:        carID,
		StartTime:    at(startHour, 0),
		EndTime:      at(endHour, 0),
	}
}
