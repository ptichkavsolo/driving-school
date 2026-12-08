package models

import "errors"

// Ошибки, по которым слой api выбирает код ответа.
// Их возвращают и хранилища, и сервисы, поэтому они лежат в общем пакете.
var (
	ErrInvalid  = errors.New("неверные данные")
	ErrConflict = errors.New("действие невозможно")

	ErrUserNotFound   = errors.New("пользователь не найден")
	ErrEmailTaken     = errors.New("пользователь с таким email уже есть")
	ErrCarNotFound    = errors.New("автомобиль не найден")
	ErrRegTaken       = errors.New("автомобиль с таким госномером уже есть")
	ErrLessonNotFound = errors.New("занятие не найдено")
)
