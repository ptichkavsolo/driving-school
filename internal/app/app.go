// Package app содержит общий код запуска сервисов: подключение к PostgreSQL
// и Redis с ожиданием готовности и запуск gRPC-сервера.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

// attempts и retryDelay задают, сколько раз и с какой паузой ждать базу.
var (
	attempts   = 15
	retryDelay = 2 * time.Second
)

// ConnectPostgres подключается к PostgreSQL и ждёт, пока база начнёт отвечать.
func ConnectPostgres(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("неверная строка подключения к PostgreSQL: %w", err)
	}
	err = waitFor(ctx, "PostgreSQL", func() error { return pool.Ping(ctx) })
	if err != nil {
		pool.Close()
		return nil, err
	}
	slog.Info("подключение к PostgreSQL установлено")
	return pool, nil
}

// ConnectRedis подключается к Redis и ждёт, пока он начнёт отвечать.
func ConnectRedis(ctx context.Context, addr string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})
	err := waitFor(ctx, "Redis", func() error { return client.Ping(ctx).Err() })
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	slog.Info("подключение к Redis установлено", "addr", addr)
	return client, nil
}

// waitFor вызывает check, пока он не вернёт nil или не кончатся попытки.
func waitFor(ctx context.Context, name string, check func() error) error {
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err = check(); err == nil {
			return nil
		}
		slog.Warn(name+" ещё не отвечает, повторяю", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	return fmt.Errorf("%s не отвечает: %w", name, err)
}

// ServeGRPC открывает порт и обслуживает gRPC-запросы, пока не отменён ctx.
func ServeGRPC(ctx context.Context, server *grpc.Server, port, serviceName string) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("не удалось открыть порт %s: %w", port, err)
	}
	go func() {
		<-ctx.Done()
		slog.Info("остановка gRPC-сервера", "service", serviceName)
		server.GracefulStop()
	}()
	slog.Info("gRPC-сервер запущен", "service", serviceName, "port", port)
	return server.Serve(listener)
}

// Fatal пишет ошибку в лог и завершает программу с кодом 1.
// Docker увидит код ошибки и перезапустит контейнер (restart: on-failure).
func Fatal(message string, err error) {
	slog.Error(message, "error", err)
	os.Exit(1)
}
