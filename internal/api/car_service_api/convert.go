package car_service_api

import (
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	carv1 "driving-school/internal/pb/car/v1"
)

func toProto(c models.Car) *carv1.Car {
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
	case errors.Is(err, models.ErrCarNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrRegTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("внутренняя ошибка car-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
