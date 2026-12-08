// car-service: автомобили автошколы.
// Отвечает на gRPC-запросы, отправляет в Kafka событие CarUnavailable
// и читает из Kafka события LessonCreated и LessonCancelled.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"driving-school/config"
	"driving-school/internal/api/car_service_api"
	"driving-school/internal/app"
	"driving-school/internal/events"
	"driving-school/internal/kafka"
	carv1 "driving-school/internal/pb/car/v1"
	"driving-school/internal/services/carService"
	"driving-school/internal/storage/carstorage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	pool, err := app.ConnectPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		app.Fatal("не удалось подключиться к PostgreSQL", err)
	}
	defer pool.Close()

	if err := kafka.CreateTopics(ctx, cfg.KafkaBrokers, events.AllTopics); err != nil {
		app.Fatal("Kafka недоступна", err)
	}
	producer := kafka.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()

	service := carService.NewService(carstorage.NewPGStorage(pool), producer)

	// Подписки на события занятий работают в отдельных горутинах.
	// У каждой подписки своя группа потребителей, чтобы они не мешали друг другу.
	go kafka.Consume(ctx, cfg.KafkaBrokers, "car-service-lesson-created", events.TopicLessonCreated, carService.LogLessonCreated)
	go kafka.Consume(ctx, cfg.KafkaBrokers, "car-service-lesson-cancelled", events.TopicLessonCancelled, carService.LogLessonCancelled)

	server := grpc.NewServer()
	carv1.RegisterCarServiceServer(server, car_service_api.NewHandler(service))

	if err := app.ServeGRPC(ctx, server, cfg.GRPCPort, "car-service"); err != nil {
		app.Fatal("gRPC-сервер остановился с ошибкой", err)
	}
}
