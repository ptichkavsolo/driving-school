package user_service_api

import (
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	userv1 "driving-school/internal/pb/user/v1"
)

// toProto превращает User в сообщение gRPC. Хеш пароля не передаётся.
func toProto(u models.User) *userv1.User {
	return &userv1.User{
		Id:        u.ID,
		FullName:  u.FullName,
		Email:     u.Email,
		Role:      u.Role,
		Phone:     u.Phone,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}
}

// toStatus выбирает код ответа gRPC. api-gateway переводит его в HTTP-код:
// NotFound → 404, InvalidArgument → 400, AlreadyExists → 409, Internal → 500.
func toStatus(err error) error {
	switch {
	case errors.Is(err, models.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrEmailTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("внутренняя ошибка user-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
