package models

import "time"

// Роли пользователей.
const (
	RoleStudent    = "student"
	RoleInstructor = "instructor"
	RoleAdmin      = "admin"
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

// CreateUserInput — данные для создания пользователя.
type CreateUserInput struct {
	FullName string
	Email    string
	Password string
	Role     string
	Phone    string
}

// UpdateUserInput — данные для изменения пользователя. Пароль здесь не меняется.
type UpdateUserInput struct {
	ID       int32
	FullName string
	Email    string
	Role     string
	Phone    string
}
