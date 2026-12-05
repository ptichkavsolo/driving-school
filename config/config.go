// Package config читает настройки сервисов из переменных окружения.
//
// В Docker переменные задаются в docker-compose.yaml. Если переменной нет,
// берётся значение по умолчанию, рассчитанное на запуск на своём компьютере.
package config

import (
	"os"
	"strings"
)

// Config содержит все настройки. Каждый сервис использует только нужные ему поля.
type Config struct {
	GRPCPort          string   // порт gRPC-сервера сервиса
	HTTPPort          string   // порт REST API у api-gateway
	DatabaseURL       string   // строка подключения к PostgreSQL
	RedisAddr         string   // адрес Redis
	KafkaBrokers      []string // адреса Kafka через запятую
	UserServiceAddr   string   // где искать user-service
	CarServiceAddr    string   // где искать car-service
	LessonServiceAddr string   // где искать lesson-service
}

// Load читает настройки из переменных окружения.
func Load() Config {
	return Config{
		GRPCPort:          get("GRPC_PORT", "50051"),
		HTTPPort:          get("HTTP_PORT", "8080"),
		DatabaseURL:       get("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/driving_school?sslmode=disable"),
		RedisAddr:         get("REDIS_ADDR", "localhost:6379"),
		KafkaBrokers:      splitList(get("KAFKA_BROKERS", "localhost:9092")),
		UserServiceAddr:   get("USER_SERVICE_ADDR", "localhost:50051"),
		CarServiceAddr:    get("CAR_SERVICE_ADDR", "localhost:50052"),
		LessonServiceAddr: get("LESSON_SERVICE_ADDR", "localhost:50053"),
	}
}

// get возвращает значение переменной окружения или значение по умолчанию.
func get(key, defaultValue string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return defaultValue
}

// splitList превращает "a:1, b:2" в []string{"a:1", "b:2"}.
func splitList(value string) []string {
	var result []string
	for _, part := range strings.Split(value, ",") {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}
