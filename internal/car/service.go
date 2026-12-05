// Package car — сервис автомобилей автошколы.
//
// handler.go принимает gRPC-запросы, service.go содержит логику,
// storage.go работает с таблицей cars.cars, events.go обрабатывает события Kafka.
package car

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"driving-school/internal/events"
)

// Статусы автомобиля.
const (
	StatusAvailable   = "available"   // доступен для занятий
	StatusUnavailable = "unavailable" // недоступен (ремонт, ТО и т. п.)
)

// Ошибки, по которым handler выбирает код ответа.
var (
	ErrNotFound = errors.New("автомобиль не найден")
	ErrRegTaken = errors.New("автомобиль с таким госномером уже есть")
	ErrInvalid  = errors.New("неверные данные")
)

// Car — автомобиль автошколы.
type Car struct {
	ID                 int32
	Brand              string
	Model              string
	RegistrationNumber string
	Status             string
	CreatedAt          time.Time
}

// Storage — хранилище автомобилей.
type Storage interface {
	Create(ctx context.Context, c Car) (Car, error)
	GetByID(ctx context.Context, id int32) (Car, error)
	List(ctx context.Context) ([]Car, error)
	Update(ctx context.Context, c Car) (Car, error)
	UpdateStatus(ctx context.Context, id int32, status string) (Car, error)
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
func (s *Service) Create(ctx context.Context, in Car) (Car, error) {
	c := normalize(in)
	if err := validate(c); err != nil {
		return Car{}, err
	}
	c.Status = StatusAvailable
	return s.storage.Create(ctx, c)
}

// Get возвращает автомобиль по ID.
func (s *Service) Get(ctx context.Context, id int32) (Car, error) {
	return s.storage.GetByID(ctx, id)
}

// List возвращает все автомобили.
func (s *Service) List(ctx context.Context) ([]Car, error) {
	return s.storage.List(ctx)
}

// Update меняет марку, модель и госномер. Статус меняется отдельным методом.
func (s *Service) Update(ctx context.Context, in Car) (Car, error) {
	c := normalize(in)
	if err := validate(c); err != nil {
		return Car{}, err
	}
	return s.storage.Update(ctx, c)
}

// UpdateStatus меняет статус автомобиля. Если доступный автомобиль стал
// недоступным, в Kafka отправляется событие CarUnavailable.
func (s *Service) UpdateStatus(ctx context.Context, id int32, status string) (Car, error) {
	status = strings.TrimSpace(status)
	if status != StatusAvailable && status != StatusUnavailable {
		return Car{}, fmt.Errorf("%w: статус должен быть available или unavailable", ErrInvalid)
	}

	old, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return Car{}, err
	}
	updated, err := s.storage.UpdateStatus(ctx, id, status)
	if err != nil {
		return Car{}, err
	}

	if old.Status == StatusAvailable && status == StatusUnavailable {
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
func (s *Service) CheckAvailability(ctx context.Context, id int32) (Car, error) {
	return s.storage.GetByID(ctx, id)
}

// normalize убирает лишние пробелы, госномер приводит к верхнему регистру без пробелов.
func normalize(c Car) Car {
	c.Brand = strings.TrimSpace(c.Brand)
	c.Model = strings.TrimSpace(c.Model)
	c.RegistrationNumber = strings.ToUpper(strings.ReplaceAll(c.RegistrationNumber, " ", ""))
	return c
}

func validate(c Car) error {
	if c.Brand == "" {
		return fmt.Errorf("%w: укажите марку", ErrInvalid)
	}
	if c.Model == "" {
		return fmt.Errorf("%w: укажите модель", ErrInvalid)
	}
	if c.RegistrationNumber == "" {
		return fmt.Errorf("%w: укажите госномер", ErrInvalid)
	}
	if utf8.RuneCountInString(c.RegistrationNumber) > 20 {
		return fmt.Errorf("%w: госномер не длиннее 20 символов", ErrInvalid)
	}
	return nil
}
