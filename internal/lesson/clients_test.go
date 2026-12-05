package lesson

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	carv1 "driving-school/internal/pb/car/v1"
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

type fakeCarServiceClient struct {
	carv1.CarServiceClient
	resp *carv1.CheckCarAvailabilityResponse
	err  error
}

func (f *fakeCarServiceClient) CheckCarAvailability(_ context.Context, _ *carv1.CheckCarAvailabilityRequest, _ ...grpc.CallOption) (*carv1.CheckCarAvailabilityResponse, error) {
	return f.resp, f.err
}

func TestUserClientGetUserRole(t *testing.T) {
	client := NewUserClient(&fakeUserServiceClient{user: &userv1.User{Id: 2, Role: "instructor"}})
	role, err := client.GetUserRole(context.Background(), 2)
	require.NoError(t, err)
	assert.Equal(t, "instructor", role)

	client = NewUserClient(&fakeUserServiceClient{err: status.Error(codes.NotFound, "нет такого")})
	_, err = client.GetUserRole(context.Background(), 2)
	assert.ErrorIs(t, err, ErrUserNotFound)

	client = NewUserClient(&fakeUserServiceClient{err: errors.New("нет связи")})
	_, err = client.GetUserRole(context.Background(), 2)
	assert.ErrorContains(t, err, "нет связи")
}

func TestCarClientIsCarAvailable(t *testing.T) {
	client := NewCarClient(&fakeCarServiceClient{resp: &carv1.CheckCarAvailabilityResponse{Available: true, Status: "available"}})
	available, err := client.IsCarAvailable(context.Background(), 10)
	require.NoError(t, err)
	assert.True(t, available)

	client = NewCarClient(&fakeCarServiceClient{err: status.Error(codes.NotFound, "нет такого")})
	_, err = client.IsCarAvailable(context.Background(), 10)
	assert.ErrorIs(t, err, ErrCarNotFound)

	client = NewCarClient(&fakeCarServiceClient{err: errors.New("нет связи")})
	_, err = client.IsCarAvailable(context.Background(), 10)
	assert.ErrorContains(t, err, "нет связи")
}
