package user_service_api

import (
	"context"
	"sort"
	"time"

	"golang.org/x/crypto/bcrypt"

	"driving-school/internal/models"
	"driving-school/internal/services/userService"
)

// fakeStorage — заглушка хранилища: держит пользователей в map вместо PostgreSQL.
type fakeStorage struct {
	users  map[int32]models.User
	nextID int32
	err    error // если задана, все методы возвращают эту ошибку (имитация сбоя базы)
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{users: map[int32]models.User{}}
}

func (f *fakeStorage) Create(_ context.Context, u models.User) (models.User, error) {
	if f.err != nil {
		return models.User{}, f.err
	}
	for _, existing := range f.users {
		if existing.Email == u.Email {
			return models.User{}, models.ErrEmailTaken
		}
	}
	f.nextID++
	u.ID = f.nextID
	u.CreatedAt = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	f.users[u.ID] = u
	return u, nil
}

func (f *fakeStorage) GetByID(_ context.Context, id int32) (models.User, error) {
	if f.err != nil {
		return models.User{}, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return models.User{}, models.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeStorage) List(_ context.Context, role string) ([]models.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	var result []models.User
	for _, u := range f.users {
		if role == "" || u.Role == role {
			result = append(result, u)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (f *fakeStorage) Update(_ context.Context, u models.User) (models.User, error) {
	if f.err != nil {
		return models.User{}, f.err
	}
	old, ok := f.users[u.ID]
	if !ok {
		return models.User{}, models.ErrUserNotFound
	}
	for id, existing := range f.users {
		if id != u.ID && existing.Email == u.Email {
			return models.User{}, models.ErrEmailTaken
		}
	}
	u.PasswordHash = old.PasswordHash
	u.CreatedAt = old.CreatedAt
	f.users[u.ID] = u
	return u, nil
}

func (f *fakeStorage) Delete(_ context.Context, id int32) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.users[id]; !ok {
		return models.ErrUserNotFound
	}
	delete(f.users, id)
	return nil
}

// newTestService создаёт сервис с заглушкой и быстрым bcrypt.
func newTestService() (*userService.Service, *fakeStorage) {
	storage := newFakeStorage()
	service := userService.NewService(storage)
	service.SetHashCost(bcrypt.MinCost)
	return service, storage
}
