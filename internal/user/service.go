// Package user — сервис пользователей: ученики, инструкторы и администраторы.
//
// Код разделён на три части, как в примере преподавателя:
//   - handler.go принимает gRPC-запросы;
//   - service.go проверяет данные и содержит логику (этот файл);
//   - storage.go читает и пишет таблицу users.users в PostgreSQL.
package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Роли пользователей.
const (
	RoleStudent    = "student"
	RoleInstructor = "instructor"
	RoleAdmin      = "admin"
)

// Ошибки, по которым handler выбирает код ответа.
var (
	ErrNotFound   = errors.New("пользователь не найден")
	ErrEmailTaken = errors.New("пользователь с таким email уже есть")
	ErrInvalid    = errors.New("неверные данные")
)

// User — пользователь системы.
type User struct {
	ID           int32
	FullName     string
	Email        string
	PasswordHash string
	Role         string
	Phone        string
	CreatedAt    time.Time
}

// CreateInput — данные для создания пользователя.
type CreateInput struct {
	FullName string
	Email    string
	Password string
	Role     string
	Phone    string
}

// UpdateInput — данные для изменения пользователя. Пароль здесь не меняется.
type UpdateInput struct {
	ID       int32
	FullName string
	Email    string
	Role     string
	Phone    string
}

// Storage — хранилище пользователей. Настоящая реализация в storage.go,
// в тестах её заменяет заглушка.
type Storage interface {
	Create(ctx context.Context, u User) (User, error)
	GetByID(ctx context.Context, id int32) (User, error)
	List(ctx context.Context, role string) ([]User, error)
	Update(ctx context.Context, u User) (User, error)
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

// Create проверяет данные, хеширует пароль и сохраняет пользователя.
func (s *Service) Create(ctx context.Context, in CreateInput) (User, error) {
	u := User{
		FullName: strings.TrimSpace(in.FullName),
		Email:    normalizeEmail(in.Email),
		Role:     strings.TrimSpace(in.Role),
		Phone:    strings.TrimSpace(in.Phone),
	}
	if err := validate(u); err != nil {
		return User{}, err
	}
	if err := validatePassword(in.Password); err != nil {
		return User{}, err
	}

	// В базе хранится только хеш. Из хеша нельзя получить исходный пароль.
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.hashCost)
	if err != nil {
		return User{}, fmt.Errorf("не удалось захешировать пароль: %w", err)
	}
	u.PasswordHash = string(hash)

	return s.storage.Create(ctx, u)
}

// Get возвращает пользователя по ID.
func (s *Service) Get(ctx context.Context, id int32) (User, error) {
	return s.storage.GetByID(ctx, id)
}

// List возвращает пользователей. Если role не пустая, только с этой ролью.
func (s *Service) List(ctx context.Context, role string) ([]User, error) {
	role = strings.TrimSpace(role)
	if role != "" && !isValidRole(role) {
		return nil, fmt.Errorf("%w: роль должна быть student, instructor или admin", ErrInvalid)
	}
	return s.storage.List(ctx, role)
}

// Update проверяет данные и сохраняет изменения.
func (s *Service) Update(ctx context.Context, in UpdateInput) (User, error) {
	u := User{
		ID:       in.ID,
		FullName: strings.TrimSpace(in.FullName),
		Email:    normalizeEmail(in.Email),
		Role:     strings.TrimSpace(in.Role),
		Phone:    strings.TrimSpace(in.Phone),
	}
	if err := validate(u); err != nil {
		return User{}, err
	}
	return s.storage.Update(ctx, u)
}

// Delete удаляет пользователя.
func (s *Service) Delete(ctx context.Context, id int32) error {
	return s.storage.Delete(ctx, id)
}

// validate проверяет обязательные поля пользователя.
func validate(u User) error {
	if u.FullName == "" {
		return fmt.Errorf("%w: укажите ФИО", ErrInvalid)
	}
	if !isValidEmail(u.Email) {
		return fmt.Errorf("%w: некорректный email %q", ErrInvalid, u.Email)
	}
	if !isValidRole(u.Role) {
		return fmt.Errorf("%w: роль должна быть student, instructor или admin", ErrInvalid)
	}
	return nil
}

// validatePassword проверяет длину пароля. bcrypt не принимает пароли длиннее 72 байт.
func validatePassword(password string) error {
	if len(password) < 6 {
		return fmt.Errorf("%w: пароль должен быть не короче 6 символов", ErrInvalid)
	}
	if len(password) > 72 {
		return fmt.Errorf("%w: пароль должен быть не длиннее 72 байт", ErrInvalid)
	}
	return nil
}

func isValidRole(role string) bool {
	switch role {
	case RoleStudent, RoleInstructor, RoleAdmin:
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
