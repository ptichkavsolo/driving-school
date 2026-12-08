// Package user_client — клиент user-service: синхронные gRPC-вызовы.
package user_client

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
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
		return "", models.ErrUserNotFound
	}
	if err != nil {
		return "", err
	}
	return resp.GetRole(), nil
}
