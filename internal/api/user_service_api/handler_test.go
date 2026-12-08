package user_service_api

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "driving-school/internal/pb/user/v1"
)

func newTestHandler() (*Handler, *fakeStorage) {
	service, storage := newTestService()
	return NewHandler(service), storage
}

func createRequest() *userv1.CreateUserRequest {
	return &userv1.CreateUserRequest{
		FullName: "Мария Иванова",
		Email:    "maria@example.com",
		Password: "secret123",
		Role:     "instructor",
		Phone:    "+79990000003",
	}
}

func TestHandlerCreateAndGetUser(t *testing.T) {
	handler, _ := newTestHandler()
	ctx := context.Background()

	created, err := handler.CreateUser(ctx, createRequest())
	require.NoError(t, err)
	assert.Equal(t, int32(1), created.GetId())
	assert.Equal(t, "instructor", created.GetRole())
	assert.Equal(t, "2026-12-01T09:00:00Z", created.GetCreatedAt())

	found, err := handler.GetUser(ctx, &userv1.GetUserRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "maria@example.com", found.GetEmail())
}

func TestHandlerReturnsGRPCCodes(t *testing.T) {
	handler, storage := newTestHandler()
	ctx := context.Background()

	bad := createRequest()
	bad.Email = "не email"
	_, err := handler.CreateUser(ctx, bad)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	_, err = handler.CreateUser(ctx, createRequest())
	require.NoError(t, err)
	_, err = handler.CreateUser(ctx, createRequest())
	assert.Equal(t, codes.AlreadyExists, status.Code(err))

	_, err = handler.GetUser(ctx, &userv1.GetUserRequest{Id: 42})
	assert.Equal(t, codes.NotFound, status.Code(err))

	storage.err = errors.New("база упала")
	_, err = handler.GetUser(ctx, &userv1.GetUserRequest{Id: 1})
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.NotContains(t, err.Error(), "база упала", "подробности внутренних ошибок клиенту не показываются")
}

func TestHandlerListUpdateDelete(t *testing.T) {
	handler, _ := newTestHandler()
	ctx := context.Background()
	created, err := handler.CreateUser(ctx, createRequest())
	require.NoError(t, err)

	list, err := handler.ListUsers(ctx, &userv1.ListUsersRequest{Role: "instructor"})
	require.NoError(t, err)
	assert.Len(t, list.GetUsers(), 1)

	_, err = handler.ListUsers(ctx, &userv1.ListUsersRequest{Role: "boss"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	updated, err := handler.UpdateUser(ctx, &userv1.UpdateUserRequest{
		Id:       created.GetId(),
		FullName: "Мария Смирнова",
		Email:    "maria@example.com",
		Role:     "instructor",
	})
	require.NoError(t, err)
	assert.Equal(t, "Мария Смирнова", updated.GetFullName())

	_, err = handler.UpdateUser(ctx, &userv1.UpdateUserRequest{Id: 99, FullName: "X", Email: "x@y.ru", Role: "admin"})
	assert.Equal(t, codes.NotFound, status.Code(err))

	_, err = handler.DeleteUser(ctx, &userv1.DeleteUserRequest{Id: created.GetId()})
	require.NoError(t, err)

	_, err = handler.DeleteUser(ctx, &userv1.DeleteUserRequest{Id: created.GetId()})
	assert.Equal(t, codes.NotFound, status.Code(err))
}
