// Package events описывает события, которыми сервисы обмениваются через Kafka.
// Сообщения передаются в формате JSON.
package events

import "time"

// Названия топиков Kafka.
const (
	TopicLessonCreated   = "lesson.created"
	TopicLessonCancelled = "lesson.cancelled"
	TopicCarUnavailable  = "car.unavailable"
)

// AllTopics — топики, которые сервисы создают при старте, если их ещё нет.
var AllTopics = []string{TopicLessonCreated, TopicLessonCancelled, TopicCarUnavailable}

// LessonCreated отправляет lesson-service, когда создано занятие.
// Получатель: car-service.
type LessonCreated struct {
	LessonID     int32     `json:"lesson_id"`
	StudentID    int32     `json:"student_id"`
	InstructorID int32     `json:"instructor_id"`
	CarID        int32     `json:"car_id"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
}

// LessonCancelled отправляет lesson-service, когда занятие отменено.
// Получатель: car-service.
type LessonCancelled struct {
	LessonID int32  `json:"lesson_id"`
	CarID    int32  `json:"car_id"`
	Reason   string `json:"reason"`
}

// CarUnavailable отправляет car-service, когда автомобиль стал недоступен.
// Получатель: lesson-service, он отменяет будущие занятия с этим автомобилем.
type CarUnavailable struct {
	CarID              int32  `json:"car_id"`
	RegistrationNumber string `json:"registration_number"`
}
