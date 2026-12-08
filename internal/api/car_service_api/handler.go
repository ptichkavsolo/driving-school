// Package car_service_api принимает gRPC-запросы к car-service и передаёт их в carService.
package car_service_api

import (
	"context"
	"log/slog"

	"driving-school/internal/models"
	carv1 "driving-school/internal/pb/car/v1"
	"driving-school/internal/services/carService"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
type Handler struct {
	carv1.UnimplementedCarServiceServer
	service *carService.Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *carService.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateCar(ctx context.Context, req *carv1.CreateCarRequest) (*carv1.Car, error) {
	c, err := h.service.Create(ctx, models.Car{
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
	c, err := h.service.Update(ctx, models.Car{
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
		Available: c.Status == models.CarStatusAvailable,
		Status:    c.Status,
	}, nil
}
