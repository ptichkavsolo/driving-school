package lesson

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	carv1 "driving-school/internal/pb/car/v1"
	userv1 "driving-school/internal/pb/user/v1"
)

// grpcTimeout — сколько ждать ответа от другого сервиса.
const grpcTimeout = 3 * time.Second

// UserClient проверяет пользователей синхронным gRPC-вызовом в user-service.
type UserClient struct {
	client userv1.UserServiceClient
}

// NewUserClient создаёт клиента user-service.
func NewUserClient(client userv1.UserServiceClient) *UserClient {
	return &UserClient{client: client}
}

// GetUserRole вызывает UserService.GetUser и возвращает роль пользователя.
func (c *UserClient) GetUserRole(ctx context.Context, id int32) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, grpcTimeout)
	defer cancel()

	slog.Info("gRPC-запрос в user-service: GetUser", "id", id)
	resp, err := c.client.GetUser(ctx, &userv1.GetUserRequest{Id: id})
	if status.Code(err) == codes.NotFound {
		return "", ErrUserNotFound
	}
	if err != nil {
		return "", err
	}
	return resp.GetRole(), nil
}

// CarClient проверяет автомобили синхронным gRPC-вызовом в car-service.
type CarClient struct {
	client carv1.CarServiceClient
}

// NewCarClient создаёт клиента car-service.
func NewCarClient(client carv1.CarServiceClient) *CarClient {
	return &CarClient{client: client}
}

// IsCarAvailable вызывает CarService.CheckCarAvailability.
func (c *CarClient) IsCarAvailable(ctx context.Context, id int32) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, grpcTimeout)
	defer cancel()

	slog.Info("gRPC-запрос в car-service: CheckCarAvailability", "id", id)
	resp, err := c.client.CheckCarAvailability(ctx, &carv1.CheckCarAvailabilityRequest{Id: id})
	if status.Code(err) == codes.NotFound {
		return false, ErrCarNotFound
	}
	if err != nil {
		return false, err
	}
	return resp.GetAvailable(), nil
}
