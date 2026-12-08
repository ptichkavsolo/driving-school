package carService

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

// fakeStorage — заглушка хранилища автомобилей в памяти.
type fakeStorage struct {
	cars   map[int32]models.Car
	nextID int32
	err    error
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{cars: map[int32]models.Car{}}
}

func (f *fakeStorage) Create(_ context.Context, c models.Car) (models.Car, error) {
	if f.err != nil {
		return models.Car{}, f.err
	}
	for _, existing := range f.cars {
		if existing.RegistrationNumber == c.RegistrationNumber {
			return models.Car{}, models.ErrRegTaken
		}
	}
	f.nextID++
	c.ID = f.nextID
	c.CreatedAt = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	f.cars[c.ID] = c
	return c, nil
}

func (f *fakeStorage) GetByID(_ context.Context, id int32) (models.Car, error) {
	if f.err != nil {
		return models.Car{}, f.err
	}
	c, ok := f.cars[id]
	if !ok {
		return models.Car{}, models.ErrCarNotFound
	}
	return c, nil
}

func (f *fakeStorage) List(_ context.Context) ([]models.Car, error) {
	if f.err != nil {
		return nil, f.err
	}
	var result []models.Car
	for _, c := range f.cars {
		result = append(result, c)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (f *fakeStorage) Update(_ context.Context, c models.Car) (models.Car, error) {
	old, ok := f.cars[c.ID]
	if !ok {
		return models.Car{}, models.ErrCarNotFound
	}
	c.Status = old.Status
	c.CreatedAt = old.CreatedAt
	f.cars[c.ID] = c
	return c, nil
}

func (f *fakeStorage) UpdateStatus(_ context.Context, id int32, status string) (models.Car, error) {
	c, ok := f.cars[id]
	if !ok {
		return models.Car{}, models.ErrCarNotFound
	}
	c.Status = status
	f.cars[id] = c
	return c, nil
}

func (f *fakeStorage) Delete(_ context.Context, id int32) error {
	if _, ok := f.cars[id]; !ok {
		return models.ErrCarNotFound
	}
	delete(f.cars, id)
	return nil
}

// published — одно событие, «отправленное» заглушкой.
type published struct {
	topic string
	key   string
	event any
}

// fakePublisher запоминает события вместо отправки в Kafka.
type fakePublisher struct {
	sent []published
	err  error
}

func (p *fakePublisher) Publish(_ context.Context, topic, key string, event any) error {
	p.sent = append(p.sent, published{topic: topic, key: key, event: event})
	return p.err
}

func newTestService() (*Service, *fakeStorage, *fakePublisher) {
	storage := newFakeStorage()
	publisher := &fakePublisher{}
	return NewService(storage, publisher), storage, publisher
}

func addCar(t *testing.T, service *Service) models.Car {
	t.Helper()
	c, err := service.Create(context.Background(), models.Car{Brand: "Lada", Model: "Vesta", RegistrationNumber: "а123вс 77"})
	require.NoError(t, err)
	return c
}

func TestCreateCarNormalizesAndSetsAvailable(t *testing.T) {
	service, _, _ := newTestService()

	c := addCar(t, service)

	assert.Equal(t, "А123ВС77", c.RegistrationNumber)
	assert.Equal(t, models.CarStatusAvailable, c.Status)
}

func TestCreateCarValidation(t *testing.T) {
	service, storage, _ := newTestService()
	cases := []models.Car{
		{Brand: "", Model: "Vesta", RegistrationNumber: "А123ВС77"},
		{Brand: "Lada", Model: " ", RegistrationNumber: "А123ВС77"},
		{Brand: "Lada", Model: "Vesta", RegistrationNumber: ""},
		{Brand: "Lada", Model: "Vesta", RegistrationNumber: "123456789012345678901"},
	}
	for _, c := range cases {
		_, err := service.Create(context.Background(), c)
		assert.ErrorIs(t, err, models.ErrInvalid)
	}
	assert.Empty(t, storage.cars)
}

func TestCreateCarDuplicateRegistrationNumber(t *testing.T) {
	service, _, _ := newTestService()
	addCar(t, service)

	_, err := service.Create(context.Background(), models.Car{Brand: "Kia", Model: "Rio", RegistrationNumber: "А123ВС77"})

	assert.ErrorIs(t, err, models.ErrRegTaken)
}

func TestUpdateCar(t *testing.T) {
	service, _, _ := newTestService()
	c := addCar(t, service)

	updated, err := service.Update(context.Background(), models.Car{ID: c.ID, Brand: "Lada", Model: "Granta", RegistrationNumber: "А123ВС77"})
	require.NoError(t, err)
	assert.Equal(t, "Granta", updated.Model)

	_, err = service.Update(context.Background(), models.Car{ID: 99, Brand: "Lada", Model: "Granta", RegistrationNumber: "В001ОР77"})
	assert.ErrorIs(t, err, models.ErrCarNotFound)

	_, err = service.Update(context.Background(), models.Car{ID: c.ID, Brand: "", Model: "Granta", RegistrationNumber: "А123ВС77"})
	assert.ErrorIs(t, err, models.ErrInvalid)
}

func TestUpdateStatusToUnavailablePublishesEvent(t *testing.T) {
	service, _, publisher := newTestService()
	c := addCar(t, service)

	updated, err := service.UpdateStatus(context.Background(), c.ID, "unavailable")

	require.NoError(t, err)
	assert.Equal(t, models.CarStatusUnavailable, updated.Status)
	require.Len(t, publisher.sent, 1)
	assert.Equal(t, events.TopicCarUnavailable, publisher.sent[0].topic)
	assert.Equal(t, "1", publisher.sent[0].key)
	assert.Equal(t, events.CarUnavailable{CarID: c.ID, RegistrationNumber: "А123ВС77"}, publisher.sent[0].event)
}

func TestUpdateStatusWithoutChangeDoesNotPublish(t *testing.T) {
	service, _, publisher := newTestService()
	c := addCar(t, service)

	_, err := service.UpdateStatus(context.Background(), c.ID, "available")
	require.NoError(t, err)
	_, err = service.UpdateStatus(context.Background(), c.ID, "unavailable")
	require.NoError(t, err)
	_, err = service.UpdateStatus(context.Background(), c.ID, "unavailable") // уже недоступен
	require.NoError(t, err)

	assert.Len(t, publisher.sent, 1, "событие отправляется только при переходе available → unavailable")
}

func TestUpdateStatusErrors(t *testing.T) {
	service, _, _ := newTestService()
	c := addCar(t, service)

	_, err := service.UpdateStatus(context.Background(), c.ID, "broken")
	assert.ErrorIs(t, err, models.ErrInvalid)

	_, err = service.UpdateStatus(context.Background(), 99, "unavailable")
	assert.ErrorIs(t, err, models.ErrCarNotFound)
}

func TestUpdateStatusKeepsResultWhenKafkaFails(t *testing.T) {
	service, storage, publisher := newTestService()
	c := addCar(t, service)
	publisher.err = errors.New("kafka недоступна")

	updated, err := service.UpdateStatus(context.Background(), c.ID, "unavailable")

	require.NoError(t, err, "статус уже сохранён в базе, ошибка Kafka пишется в лог")
	assert.Equal(t, models.CarStatusUnavailable, updated.Status)
	assert.Equal(t, models.CarStatusUnavailable, storage.cars[c.ID].Status)
}

func TestCheckAvailability(t *testing.T) {
	service, _, _ := newTestService()
	c := addCar(t, service)

	found, err := service.CheckAvailability(context.Background(), c.ID)
	require.NoError(t, err)
	assert.Equal(t, models.CarStatusAvailable, found.Status)

	_, err = service.CheckAvailability(context.Background(), 99)
	assert.ErrorIs(t, err, models.ErrCarNotFound)
}

func TestListAndDeleteCars(t *testing.T) {
	service, _, _ := newTestService()
	c := addCar(t, service)

	cars, err := service.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, cars, 1)

	require.NoError(t, service.Delete(context.Background(), c.ID))
	assert.ErrorIs(t, service.Delete(context.Background(), c.ID), models.ErrCarNotFound)
}

func TestLessonEventHandlers(t *testing.T) {
	ctx := context.Background()

	assert.NoError(t, LogLessonCreated(ctx, []byte(`{"lesson_id":1,"car_id":2,"start_time":"2026-12-15T10:00:00+03:00","end_time":"2026-12-15T11:30:00+03:00"}`)))
	assert.Error(t, LogLessonCreated(ctx, []byte(`не json`)))

	assert.NoError(t, LogLessonCancelled(ctx, []byte(`{"lesson_id":1,"car_id":2,"reason":"ученик заболел"}`)))
	assert.Error(t, LogLessonCancelled(ctx, []byte(`{`)))
}
