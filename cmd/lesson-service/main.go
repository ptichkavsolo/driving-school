// lesson-service: занятия, запись учеников и расписание.
// Перед созданием занятия вызывает user-service и car-service по gRPC,
// кэширует расписание в Redis, отправляет LessonCreated и LessonCancelled в Kafka
// и читает из Kafka событие CarUnavailable.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"driving-school/config"
	"driving-school/internal/app"
	"driving-school/internal/events"
	"driving-school/internal/kafka"
	"driving-school/internal/lesson"
	carv1 "driving-school/internal/pb/car/v1"
	lessonv1 "driving-school/internal/pb/lesson/v1"
	userv1 "driving-school/internal/pb/user/v1"
)

// scheduleTTL — сколько расписание хранится в кэше Redis.
const scheduleTTL = 10 * time.Minute

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	pool, err := app.ConnectPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		app.Fatal("не удалось подключиться к PostgreSQL", err)
	}
	defer pool.Close()

	redisClient, err := app.ConnectRedis(ctx, cfg.RedisAddr)
	if err != nil {
		app.Fatal("не удалось подключиться к Redis", err)
	}
	defer redisClient.Close()

	if err := kafka.CreateTopics(ctx, cfg.KafkaBrokers, events.AllTopics); err != nil {
		app.Fatal("Kafka недоступна", err)
	}
	producer := kafka.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()

	// gRPC-клиенты других сервисов. grpc.NewClient не подключается сразу:
	// соединение открывается при первом вызове.
	dialOption := grpc.WithTransportCredentials(insecure.NewCredentials())
	userConn, err := grpc.NewClient(cfg.UserServiceAddr, dialOption)
	if err != nil {
		app.Fatal("неверный адрес user-service", err)
	}
	defer userConn.Close()
	carConn, err := grpc.NewClient(cfg.CarServiceAddr, dialOption)
	if err != nil {
		app.Fatal("неверный адрес car-service", err)
	}
	defer carConn.Close()

	service := lesson.NewService(
		lesson.NewPGStorage(pool),
		lesson.NewUserClient(userv1.NewUserServiceClient(userConn)),
		lesson.NewCarClient(carv1.NewCarServiceClient(carConn)),
		lesson.NewRedisCache(redisClient, scheduleTTL),
		producer,
	)

	// Подписка на событие CarUnavailable работает в отдельной горутине.
	go kafka.Consume(ctx, cfg.KafkaBrokers, "lesson-service", events.TopicCarUnavailable, service.HandleCarUnavailable)

	server := grpc.NewServer()
	lessonv1.RegisterLessonServiceServer(server, lesson.NewHandler(service))

	if err := app.ServeGRPC(ctx, server, cfg.GRPCPort, "lesson-service"); err != nil {
		app.Fatal("gRPC-сервер остановился с ошибкой", err)
	}
}
