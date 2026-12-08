// Package user_service_api принимает gRPC-запросы к user-service и передаёт их в userService.
package user_service_api

import (
	"context"
	"log/slog"

	"driving-school/internal/models"
	userv1 "driving-school/internal/pb/user/v1"
	"driving-school/internal/services/userService"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
// Он реализует интерфейс userv1.UserServiceServer из сгенерированного кода.
type Handler struct {
	userv1.UnimplementedUserServiceServer
	service *userService.Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *userService.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.User, error) {
	u, err := h.service.Create(ctx, models.CreateUserInput{
		FullName: req.GetFullName(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
		Role:     req.GetRole(),
		Phone:    req.GetPhone(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	slog.Info("создан пользователь", "id", u.ID, "role", u.Role)
	return toProto(u), nil
}

func (h *Handler) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	users, err := h.service.List(ctx, req.GetRole())
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &userv1.ListUsersResponse{}
	for _, u := range users {
		resp.Users = append(resp.Users, toProto(u))
	}
	return resp, nil
}

func (h *Handler) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.User, error) {
	// Эту строку видно в логе, когда lesson-service проверяет ученика или инструктора.
	slog.Info("gRPC GetUser", "id", req.GetId())
	u, err := h.service.Get(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(u), nil
}

func (h *Handler) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	u, err := h.service.Update(ctx, models.UpdateUserInput{
		ID:       req.GetId(),
		FullName: req.GetFullName(),
		Email:    req.GetEmail(),
		Role:     req.GetRole(),
		Phone:    req.GetPhone(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(u), nil
}

func (h *Handler) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*userv1.DeleteUserResponse, error) {
	if err := h.service.Delete(ctx, req.GetId()); err != nil {
		return nil, toStatus(err)
	}
	slog.Info("удалён пользователь", "id", req.GetId())
	return &userv1.DeleteUserResponse{}, nil
}
