// Package gateway — REST API Gateway.
//
// Принимает HTTP-запросы с JSON и передаёт их нужному сервису по gRPC.
// Код перевода REST → gRPC сгенерирован grpc-gateway из аннотаций google.api.http
// в .proto-файлах (файлы *.pb.gw.go). Здесь только подключение и Swagger UI.
package gateway

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	carv1 "driving-school/internal/pb/car/v1"
	lessonv1 "driving-school/internal/pb/lesson/v1"
	userv1 "driving-school/internal/pb/user/v1"
)

// swaggerJSON — описание API, сгенерированное protoc-gen-openapiv2 из .proto.
// Файл встраивается в программу при сборке, поэтому путь к нему не нужен.
//
//go:embed api.swagger.json
var swaggerJSON []byte

// NewHandler собирает HTTP-обработчик:
//   - /swagger.json — описание API;
//   - /docs/ — Swagger UI;
//   - /api/v1/... — REST API, запросы уходят в сервисы по gRPC.
func NewHandler(ctx context.Context, userAddr, carAddr, lessonAddr string) (http.Handler, error) {
	gw := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := userv1.RegisterUserServiceHandlerFromEndpoint(ctx, gw, userAddr, opts); err != nil {
		return nil, fmt.Errorf("подключение к user-service: %w", err)
	}
	if err := carv1.RegisterCarServiceHandlerFromEndpoint(ctx, gw, carAddr, opts); err != nil {
		return nil, fmt.Errorf("подключение к car-service: %w", err)
	}
	if err := lessonv1.RegisterLessonServiceHandlerFromEndpoint(ctx, gw, lessonAddr, opts); err != nil {
		return nil, fmt.Errorf("подключение к lesson-service: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(swaggerJSON); err != nil {
			slog.Error("не удалось отдать swagger.json", "error", err)
		}
	})
	mux.Handle("/docs/", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	mux.Handle("/", gw)

	return logRequests(mux), nil
}

// statusRecorder запоминает код ответа, чтобы записать его в лог.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// logRequests пишет в лог каждый HTTP-запрос: метод, путь, код ответа и время.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		slog.Info("HTTP", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "duration", time.Since(started).String())
	})
}
