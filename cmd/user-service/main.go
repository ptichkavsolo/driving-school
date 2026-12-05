// user-service: пользователи (ученики, инструкторы, администраторы).
// Отвечает на gRPC-запросы api-gateway и lesson-service.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"driving-school/config"
	"driving-school/internal/app"
	userv1 "driving-school/internal/pb/user/v1"
	"driving-school/internal/user"
)

func main() {
	// ctx отменяется, когда Docker останавливает контейнер (сигнал SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	pool, err := app.ConnectPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		app.Fatal("не удалось подключиться к PostgreSQL", err)
	}
	defer pool.Close()

	service := user.NewService(user.NewPGStorage(pool))

	server := grpc.NewServer()
	userv1.RegisterUserServiceServer(server, user.NewHandler(service))

	if err := app.ServeGRPC(ctx, server, cfg.GRPCPort, "user-service"); err != nil {
		app.Fatal("gRPC-сервер остановился с ошибкой", err)
	}
}
