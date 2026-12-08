package car_service_api

import (
	"context"
	"sort"
	"time"

	"driving-school/internal/models"
	"driving-school/internal/services/carService"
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

func newTestService() (*carService.Service, *fakeStorage, *fakePublisher) {
	storage := newFakeStorage()
	publisher := &fakePublisher{}
	return carService.NewService(storage, publisher), storage, publisher
}
