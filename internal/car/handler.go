package car

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	carv1 "driving-school/internal/pb/car/v1"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
type Handler struct {
	carv1.UnimplementedCarServiceServer
	service *Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateCar(ctx context.Context, req *carv1.CreateCarRequest) (*carv1.Car, error) {
	c, err := h.service.Create(ctx, Car{
		Brand:              req.GetBrand(),
		Model:              req.GetModel(),
		RegistrationNumber: req.GetRegistrationNumber(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("добавлен автомобиль", "id", c.ID, "registration_number", c.RegistrationNumber)
	return toProto(c), nil
}

func (h *Handler) ListCars(ctx context.Context, _ *carv1.ListCarsRequest) (*carv1.ListCarsResponse, error) {
	cars, err := h.service.List(ctx)
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &carv1.ListCarsResponse{}
	for _, c := range cars {
		resp.Cars = append(resp.Cars, toProto(c))
	}
	return resp, nil
}

func (h *Handler) GetCar(ctx context.Context, req *carv1.GetCarRequest) (*carv1.Car, error) {
	c, err := h.service.Get(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(c), nil
}

func (h *Handler) UpdateCar(ctx context.Context, req *carv1.UpdateCarRequest) (*carv1.Car, error) {
	c, err := h.service.Update(ctx, Car{
		ID:                 req.GetId(),
		Brand:              req.GetBrand(),
		Model:              req.GetModel(),
		RegistrationNumber: req.GetRegistrationNumber(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(c), nil
}

func (h *Handler) UpdateCarStatus(ctx context.Context, req *carv1.UpdateCarStatusRequest) (*carv1.Car, error) {
	c, err := h.service.UpdateStatus(ctx, req.GetId(), req.GetStatus())
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("изменён статус автомобиля", "id", c.ID, "status", c.Status)
	return toProto(c), nil
}

func (h *Handler) DeleteCar(ctx context.Context, req *carv1.DeleteCarRequest) (*carv1.DeleteCarResponse, error) {
	if err := h.service.Delete(ctx, req.GetId()); err != nil {
		return nil, toStatus(err)
	}
	slog.Info("удалён автомобиль", "id", req.GetId())
	return &carv1.DeleteCarResponse{}, nil
}

// CheckCarAvailability вызывает lesson-service перед созданием занятия.
func (h *Handler) CheckCarAvailability(ctx context.Context, req *carv1.CheckCarAvailabilityRequest) (*carv1.CheckCarAvailabilityResponse, error) {
	// Эту строку видно в логе, когда lesson-service проверяет автомобиль.
	slog.Info("gRPC CheckCarAvailability", "id", req.GetId())
	c, err := h.service.CheckAvailability(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &carv1.CheckCarAvailabilityResponse{
		Available: c.Status == StatusAvailable,
		Status:    c.Status,
	}, nil
}

func toProto(c Car) *carv1.Car {
	return &carv1.Car{
		Id:                 c.ID,
		Brand:              c.Brand,
		Model:              c.Model,
		RegistrationNumber: c.RegistrationNumber,
		Status:             c.Status,
		CreatedAt:          c.CreatedAt.Format(time.RFC3339),
	}
}

// toStatus выбирает код ответа gRPC (api-gateway переводит его в HTTP-код).
func toStatus(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrRegTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("внутренняя ошибка car-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
