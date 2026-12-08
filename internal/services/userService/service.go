// Package userService содержит бизнес-логику пользователей: ученики, инструкторы и администраторы.
//
// Код разделён по слоям, как в примере преподавателя:
//   - internal/api/user_service_api принимает gRPC-запросы;
//   - internal/services/userService проверяет данные и содержит логику (этот пакет);
//   - internal/storage/userstorage читает и пишет таблицу users.users в PostgreSQL;
//   - internal/models хранит общие структуры и ошибки.
package userService

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"driving-school/internal/models"
)

// Storage — хранилище пользователей. Настоящая реализация в storage.go,
// в тестах её заменяет заглушка.
type Storage interface {
	Create(ctx context.Context, u models.User) (models.User, error)
	GetByID(ctx context.Context, id int32) (models.User, error)
	List(ctx context.Context, role string) ([]models.User, error)
	Update(ctx context.Context, u models.User) (models.User, error)
	Delete(ctx context.Context, id int32) error
}

// Service содержит логику работы с пользователями.
type Service struct {
	storage  Storage
	hashCost int // сложность bcrypt; в тестах ставится минимальной, чтобы тесты шли быстро
}

// NewService создаёт сервис пользователей.
func NewService(storage Storage) *Service {
	return &Service{storage: storage, hashCost: bcrypt.DefaultCost}
}

// SetHashCost меняет сложность bcrypt. Нужна тестам других пакетов:
// с минимальной сложностью они проходят быстрее.
func (s *Service) SetHashCost(cost int) {
	s.hashCost = cost
}

// Create проверяет данные, хеширует пароль и сохраняет пользователя.
func (s *Service) Create(ctx context.Context, in models.CreateUserInput) (models.User, error) {
	u := models.User{
		FullName: strings.TrimSpace(in.FullName),
		Email:    normalizeEmail(in.Email),
		Role:     strings.TrimSpace(in.Role),
		Phone:    strings.TrimSpace(in.Phone),
	}
	if err := validate(u); err != nil {
		return models.User{}, err
	}
	if err := validatePassword(in.Password); err != nil {
		return models.User{}, err
	}

	// В базе хранится только хеш. Из хеша нельзя получить исходный пароль.
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.hashCost)
	if err != nil {
		return models.User{}, fmt.Errorf("не удалось захешировать пароль: %w", err)
	}
	u.PasswordHash = string(hash)

	return s.storage.Create(ctx, u)
}

// Get возвращает пользователя по ID.
func (s *Service) Get(ctx context.Context, id int32) (models.User, error) {
	return s.storage.GetByID(ctx, id)
}

// List возвращает пользователей. Если role не пустая, только с этой ролью.
func (s *Service) List(ctx context.Context, role string) ([]models.User, error) {
	role = strings.TrimSpace(role)
	if role != "" && !isValidRole(role) {
		return nil, fmt.Errorf("%w: роль должна быть student, instructor или admin", models.ErrInvalid)
	}
	return s.storage.List(ctx, role)
}

// Update проверяет данные и сохраняет изменения.
func (s *Service) Update(ctx context.Context, in models.UpdateUserInput) (models.User, error) {
	u := models.User{
		ID:       in.ID,
		FullName: strings.TrimSpace(in.FullName),
		Email:    normalizeEmail(in.Email),
		Role:     strings.TrimSpace(in.Role),
		Phone:    strings.TrimSpace(in.Phone),
	}
	if err := validate(u); err != nil {
		return models.User{}, err
	}
	return s.storage.Update(ctx, u)
}

// Delete удаляет пользователя.
func (s *Service) Delete(ctx context.Context, id int32) error {
	return s.storage.Delete(ctx, id)
}

// validate проверяет обязательные поля пользователя.
func validate(u models.User) error {
	if u.FullName == "" {
		return fmt.Errorf("%w: укажите ФИО", models.ErrInvalid)
	}
	if !isValidEmail(u.Email) {
		return fmt.Errorf("%w: некорректный email %q", models.ErrInvalid, u.Email)
	}
	if !isValidRole(u.Role) {
		return fmt.Errorf("%w: роль должна быть student, instructor или admin", models.ErrInvalid)
	}
	return nil
}

// validatePassword проверяет длину пароля. bcrypt не принимает пароли длиннее 72 байт.
func validatePassword(password string) error {
	if len(password) < 6 {
		return fmt.Errorf("%w: пароль должен быть не короче 6 символов", models.ErrInvalid)
	}
	if len(password) > 72 {
		return fmt.Errorf("%w: пароль должен быть не длиннее 72 байт", models.ErrInvalid)
	}
	return nil
}

func isValidRole(role string) bool {
	switch role {
	case models.RoleStudent, models.RoleInstructor, models.RoleAdmin:
		return true
	}
	return false
}

// isValidEmail принимает только адрес вида name@domain, без имени в угловых скобках.
func isValidEmail(email string) bool {
	if email == "" || len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
