package user

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "driving-school/internal/pb/user/v1"
)

// Handler принимает gRPC-запросы и передаёт их в Service.
// Он реализует интерфейс userv1.UserServiceServer из сгенерированного кода.
type Handler struct {
	userv1.UnimplementedUserServiceServer
	service *Service
}

// NewHandler создаёт gRPC-обработчик.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.User, error) {
	u, err := h.service.Create(ctx, CreateInput{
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
	u, err := h.service.Update(ctx, UpdateInput{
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

// toProto превращает User в сообщение gRPC. Хеш пароля не передаётся.
func toProto(u User) *userv1.User {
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
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrEmailTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("внутренняя ошибка user-service", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
