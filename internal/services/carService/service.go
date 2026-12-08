// Package carService содержит бизнес-логику автомобилей автошколы.
//
//   - internal/api/car_service_api принимает gRPC-запросы;
//   - internal/services/carService проверяет данные и содержит логику (этот пакет);
//   - internal/storage/carstorage работает с таблицей cars.cars;
//   - events.go обрабатывает события Kafka.
package carService

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"unicode/utf8"

	"driving-school/internal/events"
	"driving-school/internal/models"
)

// Storage — хранилище автомобилей.
type Storage interface {
	Create(ctx context.Context, c models.Car) (models.Car, error)
	GetByID(ctx context.Context, id int32) (models.Car, error)
	List(ctx context.Context) ([]models.Car, error)
	Update(ctx context.Context, c models.Car) (models.Car, error)
	UpdateStatus(ctx context.Context, id int32, status string) (models.Car, error)
	Delete(ctx context.Context, id int32) error
}

// Publisher отправляет события в Kafka.
type Publisher interface {
	Publish(ctx context.Context, topic, key string, event any) error
}

// Service содержит логику работы с автомобилями.
type Service struct {
	storage   Storage
	publisher Publisher
}

// NewService создаёт сервис автомобилей.
func NewService(storage Storage, publisher Publisher) *Service {
	return &Service{storage: storage, publisher: publisher}
}

// Create проверяет данные и добавляет автомобиль со статусом available.
func (s *Service) Create(ctx context.Context, in models.Car) (models.Car, error) {
	c := normalize(in)
	if err := validate(c); err != nil {
		return models.Car{}, err
	}
	c.Status = models.CarStatusAvailable
	return s.storage.Create(ctx, c)
}

// Get возвращает автомобиль по ID.
func (s *Service) Get(ctx context.Context, id int32) (models.Car, error) {
	return s.storage.GetByID(ctx, id)
}

// List возвращает все автомобили.
func (s *Service) List(ctx context.Context) ([]models.Car, error) {
	return s.storage.List(ctx)
}

// Update меняет марку, модель и госномер. Статус меняется отдельным методом.
func (s *Service) Update(ctx context.Context, in models.Car) (models.Car, error) {
	c := normalize(in)
	if err := validate(c); err != nil {
		return models.Car{}, err
	}
	return s.storage.Update(ctx, c)
}

// UpdateStatus меняет статус автомобиля. Если доступный автомобиль стал
// недоступным, в Kafka отправляется событие CarUnavailable.
func (s *Service) UpdateStatus(ctx context.Context, id int32, status string) (models.Car, error) {
	status = strings.TrimSpace(status)
	if status != models.CarStatusAvailable && status != models.CarStatusUnavailable {
		return models.Car{}, fmt.Errorf("%w: статус должен быть available или unavailable", models.ErrInvalid)
	}

	old, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return models.Car{}, err
	}
	updated, err := s.storage.UpdateStatus(ctx, id, status)
	if err != nil {
		return models.Car{}, err
	}

	if old.Status == models.CarStatusAvailable && status == models.CarStatusUnavailable {
		event := events.CarUnavailable{CarID: updated.ID, RegistrationNumber: updated.RegistrationNumber}
		key := strconv.Itoa(int(updated.ID))
		if err := s.publisher.Publish(ctx, events.TopicCarUnavailable, key, event); err != nil {
			// Статус в базе уже изменён, поэтому запрос не считается ошибкой.
			// Сбой отправки записывается в лог, чтобы его было видно.
			slog.Error("статус изменён, но событие CarUnavailable не отправлено", "car_id", updated.ID, "error", err)
		}
	}
	return updated, nil
}

// Delete удаляет автомобиль.
func (s *Service) Delete(ctx context.Context, id int32) error {
	return s.storage.Delete(ctx, id)
}

// CheckAvailability возвращает автомобиль, чтобы lesson-service мог проверить его статус.
func (s *Service) CheckAvailability(ctx context.Context, id int32) (models.Car, error) {
	return s.storage.GetByID(ctx, id)
}

// normalize убирает лишние пробелы, госномер приводит к верхнему регистру без пробелов.
func normalize(c models.Car) models.Car {
	c.Brand = strings.TrimSpace(c.Brand)
	c.Model = strings.TrimSpace(c.Model)
	c.RegistrationNumber = strings.ToUpper(strings.ReplaceAll(c.RegistrationNumber, " ", ""))
	return c
}

func validate(c models.Car) error {
	if c.Brand == "" {
		return fmt.Errorf("%w: укажите марку", models.ErrInvalid)
	}
	if c.Model == "" {
		return fmt.Errorf("%w: укажите модель", models.ErrInvalid)
	}
	if c.RegistrationNumber == "" {
		return fmt.Errorf("%w: укажите госномер", models.ErrInvalid)
	}
	if utf8.RuneCountInString(c.RegistrationNumber) > 20 {
		return fmt.Errorf("%w: госномер не длиннее 20 символов", models.ErrInvalid)
	}
	return nil
}
