package userService

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"driving-school/internal/models"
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
func newTestService() (*Service, *fakeStorage) {
	storage := newFakeStorage()
	service := NewService(storage)
	service.hashCost = bcrypt.MinCost
	return service, storage
}

func validInput() models.CreateUserInput {
	return models.CreateUserInput{
		FullName: "Иван Петров",
		Email:    "Ivan@Example.com ",
		Password: "secret123",
		Role:     models.RoleStudent,
		Phone:    "+79990000001",
	}
}

func TestCreateUserStoresOnlyPasswordHash(t *testing.T) {
	service, storage := newTestService()

	u, err := service.Create(context.Background(), validInput())

	require.NoError(t, err)
	assert.Equal(t, int32(1), u.ID)
	assert.Equal(t, "ivan@example.com", u.Email, "email приводится к нижнему регистру")

	stored := storage.users[u.ID]
	assert.NotEqual(t, "secret123", stored.PasswordHash, "пароль не должен храниться открытым текстом")
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("secret123")))
}

func TestCreateUserValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(in *models.CreateUserInput)
	}{
		{"пустое ФИО", func(in *models.CreateUserInput) { in.FullName = "   " }},
		{"email без @", func(in *models.CreateUserInput) { in.Email = "ivan.example.com" }},
		{"email с именем", func(in *models.CreateUserInput) { in.Email = "Иван <ivan@example.com>" }},
		{"неизвестная роль", func(in *models.CreateUserInput) { in.Role = "director" }},
		{"короткий пароль", func(in *models.CreateUserInput) { in.Password = "123" }},
		{"слишком длинный пароль", func(in *models.CreateUserInput) { in.Password = strings.Repeat("a", 73) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, storage := newTestService()
			in := validInput()
			tt.change(&in)

			_, err := service.Create(context.Background(), in)

			assert.ErrorIs(t, err, models.ErrInvalid)
			assert.Empty(t, storage.users, "неверные данные не должны попасть в базу")
		})
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	service, _ := newTestService()
	_, err := service.Create(context.Background(), validInput())
	require.NoError(t, err)

	_, err = service.Create(context.Background(), validInput())

	assert.ErrorIs(t, err, models.ErrEmailTaken)
}

func TestGetUser(t *testing.T) {
	service, _ := newTestService()
	created, err := service.Create(context.Background(), validInput())
	require.NoError(t, err)

	found, err := service.Get(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Иван Петров", found.FullName)

	_, err = service.Get(context.Background(), 999)
	assert.ErrorIs(t, err, models.ErrUserNotFound)
}

func TestListUsersFiltersByRole(t *testing.T) {
	service, _ := newTestService()
	student := validInput()
	instructor := validInput()
	instructor.Email = "teacher@example.com"
	instructor.Role = models.RoleInstructor
	_, err := service.Create(context.Background(), student)
	require.NoError(t, err)
	_, err = service.Create(context.Background(), instructor)
	require.NoError(t, err)

	all, err := service.List(context.Background(), "")
	require.NoError(t, err)
	assert.Len(t, all, 2)

	instructors, err := service.List(context.Background(), "instructor")
	require.NoError(t, err)
	require.Len(t, instructors, 1)
	assert.Equal(t, "teacher@example.com", instructors[0].Email)

	_, err = service.List(context.Background(), "director")
	assert.ErrorIs(t, err, models.ErrInvalid)
}

func TestUpdateUser(t *testing.T) {
	service, _ := newTestService()
	created, err := service.Create(context.Background(), validInput())
	require.NoError(t, err)

	updated, err := service.Update(context.Background(), models.UpdateUserInput{
		ID:       created.ID,
		FullName: "Иван Сидоров",
		Email:    "ivan@example.com",
		Role:     models.RoleInstructor,
		Phone:    "+79990000002",
	})

	require.NoError(t, err)
	assert.Equal(t, "Иван Сидоров", updated.FullName)
	assert.Equal(t, models.RoleInstructor, updated.Role)
	assert.Equal(t, created.PasswordHash, updated.PasswordHash, "пароль при изменении данных не меняется")
}

func TestUpdateUserErrors(t *testing.T) {
	service, _ := newTestService()

	_, err := service.Update(context.Background(), models.UpdateUserInput{ID: 5, FullName: "", Email: "a@b.ru", Role: models.RoleAdmin})
	assert.ErrorIs(t, err, models.ErrInvalid)

	_, err = service.Update(context.Background(), models.UpdateUserInput{ID: 5, FullName: "Анна", Email: "a@b.ru", Role: models.RoleAdmin})
	assert.ErrorIs(t, err, models.ErrUserNotFound)
}

func TestDeleteUser(t *testing.T) {
	service, storage := newTestService()
	created, err := service.Create(context.Background(), validInput())
	require.NoError(t, err)

	require.NoError(t, service.Delete(context.Background(), created.ID))
	assert.Empty(t, storage.users)

	assert.ErrorIs(t, service.Delete(context.Background(), created.ID), models.ErrUserNotFound)
}
