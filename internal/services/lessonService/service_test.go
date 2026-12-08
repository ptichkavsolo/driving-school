package lessonService

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"driving-school/internal/events"
	"driving-school/internal/models"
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
	service   *Service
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
	env.service = NewService(env.storage, env.users, env.cars, env.cache, env.publisher)
	env.service.now = func() time.Time { return testNow }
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

func (e *testEnv) mustCreate(t *testing.T, in models.CreateLessonInput) models.Lesson {
	t.Helper()
	l, err := e.service.Create(context.Background(), in)
	require.NoError(t, err)
	return l
}

// ---------- Создание занятия ----------

func TestCreateLessonSuccess(t *testing.T) {
	env := newTestEnv()

	l := env.mustCreate(t, lessonInput(10, 11))

	assert.Equal(t, models.LessonStatusPlanned, l.Status)
	assert.Equal(t, int32(1), l.ID)
	assert.ElementsMatch(t, []int32{instructorID, studentID}, env.cache.deleted, "кэш расписания ученика и инструктора сброшен")

	require.Len(t, env.publisher.sent, 1)
	assert.Equal(t, events.TopicLessonCreated, env.publisher.sent[0].topic)
	assert.Equal(t, "1", env.publisher.sent[0].key)
	assert.Equal(t, events.LessonCreated{
		LessonID: 1, StudentID: studentID, InstructorID: instructorID, CarID: carID,
		StartTime: at(10, 0), EndTime: at(11, 0),
	}, env.publisher.sent[0].event)
}

func TestCreateLessonWithoutStudent(t *testing.T) {
	env := newTestEnv()
	in := lessonInput(10, 11)
	in.StudentID = 0

	l := env.mustCreate(t, in)

	assert.Equal(t, int32(0), l.StudentID)
	assert.Equal(t, []int32{instructorID}, env.cache.deleted)
}

func TestCreateLessonValidation(t *testing.T) {
	tests := []struct {
		name    string
		change  func(in *models.CreateLessonInput)
		wantErr error
	}{
		{"конец раньше начала", func(in *models.CreateLessonInput) { in.EndTime = at(9, 0) }, models.ErrInvalid},
		{"конец равен началу", func(in *models.CreateLessonInput) { in.EndTime = in.StartTime }, models.ErrInvalid},
		{"нет инструктора", func(in *models.CreateLessonInput) { in.InstructorID = 0 }, models.ErrInvalid},
		{"нет автомобиля", func(in *models.CreateLessonInput) { in.CarID = 0 }, models.ErrInvalid},
		{"отрицательный ученик", func(in *models.CreateLessonInput) { in.StudentID = -1 }, models.ErrInvalid},
		{"инструктор не существует", func(in *models.CreateLessonInput) { in.InstructorID = 99 }, models.ErrUserNotFound},
		{"ученик не существует", func(in *models.CreateLessonInput) { in.StudentID = 98 }, models.ErrUserNotFound},
		{"ученик указан как инструктор", func(in *models.CreateLessonInput) { in.InstructorID = studentID }, models.ErrInvalid},
		{"администратор указан как ученик", func(in *models.CreateLessonInput) { in.StudentID = adminID }, models.ErrInvalid},
		{"автомобиль не существует", func(in *models.CreateLessonInput) { in.CarID = 77 }, models.ErrCarNotFound},
		{"автомобиль недоступен", func(in *models.CreateLessonInput) { in.CarID = brokenCarID }, models.ErrConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			in := lessonInput(10, 11)
			tt.change(&in)

			_, err := env.service.Create(context.Background(), in)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, env.storage.lessons, "занятие не должно сохраниться")
			assert.Empty(t, env.publisher.sent, "событие не должно отправиться")
		})
	}
}

func TestCreateLessonReportsUnavailableServices(t *testing.T) {
	env := newTestEnv()
	env.users.err = errors.New("user-service не отвечает")
	_, err := env.service.Create(context.Background(), lessonInput(10, 11))
	assert.ErrorContains(t, err, "user-service")

	env = newTestEnv()
	env.cars.err = errors.New("car-service не отвечает")
	_, err = env.service.Create(context.Background(), lessonInput(10, 11))
	assert.ErrorContains(t, err, "car-service")
}

func TestCreateLessonInstructorOverlap(t *testing.T) {
	env := newTestEnv()
	env.cars.available[12] = true
	env.mustCreate(t, lessonInput(10, 12))

	// Тот же инструктор, другой автомобиль, время пересекается.
	in := lessonInput(11, 13)
	in.CarID = 12
	_, err := env.service.Create(context.Background(), in)

	assert.ErrorIs(t, err, models.ErrConflict)
	assert.ErrorContains(t, err, "у инструктора уже есть занятие")
}

func TestCreateLessonCarOverlap(t *testing.T) {
	env := newTestEnv()
	env.users.roles[5] = models.RoleInstructor
	env.mustCreate(t, lessonInput(10, 12))

	// Другой инструктор, тот же автомобиль, время пересекается.
	in := lessonInput(9, 11)
	in.InstructorID = 5
	_, err := env.service.Create(context.Background(), in)

	assert.ErrorIs(t, err, models.ErrConflict)
	assert.ErrorContains(t, err, "автомобиль уже занят")
}

func TestCreateLessonBackToBackIsAllowed(t *testing.T) {
	env := newTestEnv()
	env.mustCreate(t, lessonInput(10, 11))

	// 11:00–12:00 начинается ровно тогда, когда заканчивается 10:00–11:00.
	l := env.mustCreate(t, lessonInput(11, 12))

	assert.Equal(t, int32(2), l.ID)
}

func TestCancelledLessonDoesNotBlockTime(t *testing.T) {
	env := newTestEnv()
	first := env.mustCreate(t, lessonInput(10, 11))
	_, err := env.service.Cancel(context.Background(), first.ID, "")
	require.NoError(t, err)

	second := env.mustCreate(t, lessonInput(10, 11))

	assert.Equal(t, int32(2), second.ID)
}

func TestCreateLessonKeepsLessonWhenKafkaFails(t *testing.T) {
	env := newTestEnv()
	env.publisher.err = errors.New("kafka недоступна")

	l, err := env.service.Create(context.Background(), lessonInput(10, 11))

	require.NoError(t, err)
	assert.Contains(t, env.storage.lessons, l.ID)
}

func TestCreateLessonStorageError(t *testing.T) {
	env := newTestEnv()
	env.storage.err = errors.New("база недоступна")

	_, err := env.service.Create(context.Background(), lessonInput(10, 11))

	assert.Error(t, err)
}

func TestOverlaps(t *testing.T) {
	tests := []struct {
		name                       string
		aStart, aEnd, bStart, bEnd time.Time
		want                       bool
	}{
		{"второе внутри первого", at(10, 0), at(12, 0), at(10, 30), at(11, 30), true},
		{"частичное пересечение", at(10, 0), at(11, 0), at(10, 30), at(11, 30), true},
		{"одинаковое время", at(10, 0), at(11, 0), at(10, 0), at(11, 0), true},
		{"стык конец-начало", at(10, 0), at(11, 0), at(11, 0), at(12, 0), false},
		{"второе раньше первого", at(12, 0), at(13, 0), at(10, 0), at(11, 0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Overlaps(tt.aStart, tt.aEnd, tt.bStart, tt.bEnd))
		})
	}
}

// ---------- Запись ученика ----------

func TestEnrollStudent(t *testing.T) {
	env := newTestEnv()
	in := lessonInput(10, 11)
	in.StudentID = 0
	l := env.mustCreate(t, in)

	updated, err := env.service.Enroll(context.Background(), l.ID, studentID)

	require.NoError(t, err)
	assert.Equal(t, studentID, updated.StudentID)
	assert.Contains(t, env.cache.deleted, studentID)
}

func TestEnrollStudentErrors(t *testing.T) {
	env := newTestEnv()
	withStudent := env.mustCreate(t, lessonInput(10, 11))
	free := lessonInput(12, 13)
	free.StudentID = 0
	freeLesson := env.mustCreate(t, free)
	ctx := context.Background()

	_, err := env.service.Enroll(ctx, withStudent.ID, studentID)
	assert.ErrorIs(t, err, models.ErrConflict, "на занятии уже есть ученик")

	_, err = env.service.Enroll(ctx, freeLesson.ID, 0)
	assert.ErrorIs(t, err, models.ErrInvalid)

	_, err = env.service.Enroll(ctx, freeLesson.ID, instructorID)
	assert.ErrorIs(t, err, models.ErrInvalid, "записать можно только ученика")

	_, err = env.service.Enroll(ctx, 99, studentID)
	assert.ErrorIs(t, err, models.ErrLessonNotFound)

	_, err = env.service.Cancel(ctx, freeLesson.ID, "")
	require.NoError(t, err)
	_, err = env.service.Enroll(ctx, freeLesson.ID, studentID)
	assert.ErrorIs(t, err, models.ErrConflict, "на отменённое занятие записаться нельзя")
}

// ---------- Отмена и статусы ----------

func TestCancelLesson(t *testing.T) {
	env := newTestEnv()
	l := env.mustCreate(t, lessonInput(10, 11))
	env.cache.deleted = nil

	cancelled, err := env.service.Cancel(context.Background(), l.ID, "  ученик заболел ")

	require.NoError(t, err)
	assert.Equal(t, models.LessonStatusCancelled, cancelled.Status)
	assert.Equal(t, "ученик заболел", cancelled.CancelReason)
	assert.ElementsMatch(t, []int32{instructorID, studentID}, env.cache.deleted)

	require.Len(t, env.publisher.sent, 2) // LessonCreated и LessonCancelled
	assert.Equal(t, events.TopicLessonCancelled, env.publisher.sent[1].topic)
	assert.Equal(t, events.LessonCancelled{LessonID: l.ID, CarID: carID, Reason: "ученик заболел"}, env.publisher.sent[1].event)
}

func TestCancelLessonErrors(t *testing.T) {
	env := newTestEnv()
	l := env.mustCreate(t, lessonInput(10, 11))
	ctx := context.Background()

	cancelled, err := env.service.Cancel(ctx, l.ID, "")
	require.NoError(t, err)
	assert.Equal(t, defaultCancelReason, cancelled.CancelReason)

	_, err = env.service.Cancel(ctx, l.ID, "")
	assert.ErrorIs(t, err, models.ErrConflict, "повторно отменить нельзя")

	_, err = env.service.Cancel(ctx, 99, "")
	assert.ErrorIs(t, err, models.ErrLessonNotFound)
}

func TestUpdateStatus(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	first := env.mustCreate(t, lessonInput(10, 11))
	second := env.mustCreate(t, lessonInput(12, 13))

	completed, err := env.service.UpdateStatus(ctx, first.ID, "completed")
	require.NoError(t, err)
	assert.Equal(t, models.LessonStatusCompleted, completed.Status)

	_, err = env.service.UpdateStatus(ctx, first.ID, "completed")
	assert.ErrorIs(t, err, models.ErrConflict, "проведённое занятие нельзя провести ещё раз")

	_, err = env.service.UpdateStatus(ctx, first.ID, "planned")
	assert.ErrorIs(t, err, models.ErrConflict)

	_, err = env.service.UpdateStatus(ctx, first.ID, "в процессе")
	assert.ErrorIs(t, err, models.ErrInvalid)

	_, err = env.service.UpdateStatus(ctx, 99, "completed")
	assert.ErrorIs(t, err, models.ErrLessonNotFound)

	cancelled, err := env.service.UpdateStatus(ctx, second.ID, "cancelled")
	require.NoError(t, err)
	assert.Equal(t, models.LessonStatusCancelled, cancelled.Status)
}

func TestGetAndListLessons(t *testing.T) {
	env := newTestEnv()
	l := env.mustCreate(t, lessonInput(10, 11))

	found, err := env.service.Get(context.Background(), l.ID)
	require.NoError(t, err)
	assert.Equal(t, l.ID, found.ID)

	all, err := env.service.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, all, 1)
}

// ---------- Расписание и кэш ----------

func TestScheduleUsesCacheOnSecondRequest(t *testing.T) {
	env := newTestEnv()
	env.mustCreate(t, lessonInput(10, 11))
	ctx := context.Background()

	first, fromCache, err := env.service.Schedule(ctx, studentID)
	require.NoError(t, err)
	assert.False(t, fromCache, "первый запрос читает PostgreSQL")
	assert.Len(t, first, 1)

	second, fromCache, err := env.service.Schedule(ctx, studentID)
	require.NoError(t, err)
	assert.True(t, fromCache, "второй запрос берёт данные из кэша")
	assert.Equal(t, first, second)
}

func TestScheduleCacheIsClearedWhenLessonChanges(t *testing.T) {
	env := newTestEnv()
	l := env.mustCreate(t, lessonInput(10, 11))
	ctx := context.Background()
	_, _, err := env.service.Schedule(ctx, instructorID)
	require.NoError(t, err)

	_, err = env.service.Cancel(ctx, l.ID, "")
	require.NoError(t, err)

	lessons, fromCache, err := env.service.Schedule(ctx, instructorID)
	require.NoError(t, err)
	assert.False(t, fromCache, "после отмены кэш сброшен")
	assert.Empty(t, lessons, "отменённое занятие не попадает в расписание")
}

func TestScheduleWorksWithoutRedis(t *testing.T) {
	env := newTestEnv()
	env.mustCreate(t, lessonInput(10, 11))
	env.cache.err = errors.New("redis недоступен")

	lessons, fromCache, err := env.service.Schedule(context.Background(), instructorID)

	require.NoError(t, err)
	assert.False(t, fromCache)
	assert.Len(t, lessons, 1)
}

func TestScheduleErrors(t *testing.T) {
	env := newTestEnv()

	_, _, err := env.service.Schedule(context.Background(), 0)
	assert.ErrorIs(t, err, models.ErrInvalid)

	env.storage.err = errors.New("база недоступна")
	_, _, err = env.service.Schedule(context.Background(), studentID)
	assert.Error(t, err)
}

// ---------- Событие CarUnavailable из Kafka ----------

func TestHandleCarUnavailableCancelsFutureLessons(t *testing.T) {
	env := newTestEnv()
	env.cars.available[12] = true
	future1 := env.mustCreate(t, lessonInput(10, 11))
	future2 := env.mustCreate(t, lessonInput(12, 13))
	otherCarInput := lessonInput(14, 15)
	otherCarInput.CarID = 12
	otherCar := env.mustCreate(t, otherCarInput)

	// Занятие, которое уже началось, добавляем напрямую в хранилище.
	env.storage.nextID++
	started := models.Lesson{ID: env.storage.nextID, InstructorID: instructorID, CarID: carID,
		StartTime: testNow.Add(-30 * time.Minute), EndTime: testNow.Add(time.Hour), Status: models.LessonStatusPlanned}
	env.storage.lessons[started.ID] = started

	err := env.service.HandleCarUnavailable(context.Background(), []byte(`{"car_id":10,"registration_number":"А123ВС77"}`))

	require.NoError(t, err)
	assert.Equal(t, models.LessonStatusCancelled, env.storage.lessons[future1.ID].Status)
	assert.Equal(t, ReasonCarUnavailable, env.storage.lessons[future1.ID].CancelReason)
	assert.Equal(t, models.LessonStatusCancelled, env.storage.lessons[future2.ID].Status)
	assert.Equal(t, models.LessonStatusPlanned, env.storage.lessons[otherCar.ID].Status, "занятие с другим автомобилем не трогаем")
	assert.Equal(t, models.LessonStatusPlanned, env.storage.lessons[started.ID].Status, "начавшееся занятие не отменяем")

	cancelledEvents := 0
	for _, p := range env.publisher.sent {
		if p.topic == events.TopicLessonCancelled {
			cancelledEvents++
		}
	}
	assert.Equal(t, 2, cancelledEvents, "на каждое отменённое занятие уходит LessonCancelled")
}

func TestHandleCarUnavailableErrors(t *testing.T) {
	env := newTestEnv()

	err := env.service.HandleCarUnavailable(context.Background(), []byte(`не json`))
	assert.ErrorContains(t, err, "неверный формат")

	env.storage.err = errors.New("база недоступна")
	err = env.service.HandleCarUnavailable(context.Background(), []byte(`{"car_id":10}`))
	assert.Error(t, err)
}
