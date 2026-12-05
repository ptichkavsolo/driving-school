// api-gateway: REST API и Swagger UI.
// Принимает HTTP-запросы от пользователя и передаёт их сервисам по gRPC.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"driving-school/config"
	"driving-school/internal/app"
	"driving-school/internal/gateway"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	handler, err := gateway.NewHandler(ctx, cfg.UserServiceAddr, cfg.CarServiceAddr, cfg.LessonServiceAddr)
	if err != nil {
		app.Fatal("не удалось настроить api-gateway", err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("ошибка при остановке api-gateway", "error", err)
		}
	}()

	slog.Info("api-gateway запущен", "port", cfg.HTTPPort, "swagger", "http://localhost:"+cfg.HTTPPort+"/docs/index.html")
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		app.Fatal("api-gateway остановился с ошибкой", err)
	}
}
