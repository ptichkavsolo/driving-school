// Package car_client — клиент car-service: синхронные gRPC-вызовы.
package car_client

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	carv1 "driving-school/internal/pb/car/v1"
)

// grpcTimeout — сколько ждать ответа от другого сервиса.
const grpcTimeout = 3 * time.Second

// CarClient проверяет автомобили синхронным gRPC-вызовом в car-service.
type CarClient struct {
	client carv1.CarServiceClient
}

// NewCarClient создаёт клиента car-service.
func NewCarClient(client carv1.CarServiceClient) *CarClient {
	return &CarClient{client: client}
}

// IsCarAvailable вызывает CarService.CheckCarAvailability.
func (c *CarClient) IsCarAvailable(ctx context.Context, id int32) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, grpcTimeout)
	defer cancel()

	slog.Info("gRPC-запрос в car-service: CheckCarAvailability", "id", id)
	resp, err := c.client.CheckCarAvailability(ctx, &carv1.CheckCarAvailabilityRequest{Id: id})
	if status.Code(err) == codes.NotFound {
		return false, models.ErrCarNotFound
	}
	if err != nil {
		return false, err
	}
	return resp.GetAvailable(), nil
}
