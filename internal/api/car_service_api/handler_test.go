package car_service_api

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	carv1 "driving-school/internal/pb/car/v1"
)

func TestHandlerCarLifecycle(t *testing.T) {
	service, _, publisher := newTestService()
	handler := NewHandler(service)
	ctx := context.Background()

	created, err := handler.CreateCar(ctx, &carv1.CreateCarRequest{Brand: "Kia", Model: "Rio", RegistrationNumber: "в001ор77"})
	require.NoError(t, err)
	assert.Equal(t, "В001ОР77", created.GetRegistrationNumber())
	assert.Equal(t, "available", created.GetStatus())

	check, err := handler.CheckCarAvailability(ctx, &carv1.CheckCarAvailabilityRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.True(t, check.GetAvailable())

	changed, err := handler.UpdateCarStatus(ctx, &carv1.UpdateCarStatusRequest{Id: created.GetId(), Status: "unavailable"})
	require.NoError(t, err)
	assert.Equal(t, "unavailable", changed.GetStatus())
	assert.Len(t, publisher.sent, 1)

	check, err = handler.CheckCarAvailability(ctx, &carv1.CheckCarAvailabilityRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.False(t, check.GetAvailable())
	assert.Equal(t, "unavailable", check.GetStatus())

	updated, err := handler.UpdateCar(ctx, &carv1.UpdateCarRequest{Id: created.GetId(), Brand: "Kia", Model: "Ceed", RegistrationNumber: "В001ОР77"})
	require.NoError(t, err)
	assert.Equal(t, "Ceed", updated.GetModel())

	got, err := handler.GetCar(ctx, &carv1.GetCarRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "Ceed", got.GetModel())

	list, err := handler.ListCars(ctx, &carv1.ListCarsRequest{})
	require.NoError(t, err)
	assert.Len(t, list.GetCars(), 1)

	_, err = handler.DeleteCar(ctx, &carv1.DeleteCarRequest{Id: created.GetId()})
	require.NoError(t, err)
}

func TestHandlerCarErrorCodes(t *testing.T) {
	service, storage, _ := newTestService()
	handler := NewHandler(service)
	ctx := context.Background()

	_, err := handler.CreateCar(ctx, &carv1.CreateCarRequest{Brand: "Kia"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	_, err = handler.CreateCar(ctx, &carv1.CreateCarRequest{Brand: "Kia", Model: "Rio", RegistrationNumber: "В001ОР77"})
	require.NoError(t, err)
	_, err = handler.CreateCar(ctx, &carv1.CreateCarRequest{Brand: "Kia", Model: "Rio", RegistrationNumber: "В001ОР77"})
	assert.Equal(t, codes.AlreadyExists, status.Code(err))

	_, err = handler.CheckCarAvailability(ctx, &carv1.CheckCarAvailabilityRequest{Id: 99})
	assert.Equal(t, codes.NotFound, status.Code(err))

	_, err = handler.UpdateCarStatus(ctx, &carv1.UpdateCarStatusRequest{Id: 1, Status: "сломан"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	_, err = handler.UpdateCar(ctx, &carv1.UpdateCarRequest{Id: 99, Brand: "Kia", Model: "Rio", RegistrationNumber: "Е555КХ77"})
	assert.Equal(t, codes.NotFound, status.Code(err))

	_, err = handler.DeleteCar(ctx, &carv1.DeleteCarRequest{Id: 99})
	assert.Equal(t, codes.NotFound, status.Code(err))

	storage.err = errors.New("база упала")
	_, err = handler.ListCars(ctx, &carv1.ListCarsRequest{})
	assert.Equal(t, codes.Internal, status.Code(err))
	_, err = handler.GetCar(ctx, &carv1.GetCarRequest{Id: 1})
	assert.Equal(t, codes.Internal, status.Code(err))
}
