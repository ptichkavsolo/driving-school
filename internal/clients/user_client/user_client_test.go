package user_client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc" 
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	userv1 "driving-school/internal/pb/user/v1"
)

// fakeUserServiceClient подменяет gRPC-клиент user-service.
// Встроенный интерфейс нужен, чтобы не писать остальные методы: тест их не вызывает.
type fakeUserServiceClient struct {
	userv1.UserServiceClient
	user *userv1.User
	err  error
}

func (f *fakeUserServiceClient) GetUser(_ context.Context, _ *userv1.GetUserRequest, _ ...grpc.CallOption) (*userv1.User, error) {
	return f.user, f.err
}

func TestUserClientGetUserRole(t *testing.T) {
	client := NewUserClient(&fakeUserServiceClient{user: &userv1.User{Id: 2, Role: "instructor"}})
	role, err := client.GetUserRole(context.Background(), 2)
	require.NoError(t, err)
	assert.Equal(t, "instructor", role)

	client = NewUserClient(&fakeUserServiceClient{err: status.Error(codes.NotFound, "нет такого")})
	_, err = client.GetUserRole(context.Background(), 2)
	assert.ErrorIs(t, err, models.ErrUserNotFound)

	client = NewUserClient(&fakeUserServiceClient{err: errors.New("нет связи")})
	_, err = client.GetUserRole(context.Background(), 2)
	assert.ErrorContains(t, err, "нет связи")
}
