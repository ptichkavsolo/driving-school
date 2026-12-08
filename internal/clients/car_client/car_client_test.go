package car_client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc" 
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"driving-school/internal/models"
	carv1 "driving-school/internal/pb/car/v1"
)

type fakeCarServiceClient struct {
	carv1.CarServiceClient
	resp *carv1.CheckCarAvailabilityResponse
	err  error
}

func (f *fakeCarServiceClient) CheckCarAvailability(_ context.Context, _ *carv1.CheckCarAvailabilityRequest, _ ...grpc.CallOption) (*carv1.CheckCarAvailabilityResponse, error) {
	return f.resp, f.err
}

func TestCarClientIsCarAvailable(t *testing.T) {
	client := NewCarClient(&fakeCarServiceClient{resp: &carv1.CheckCarAvailabilityResponse{Available: true, Status: "available"}})
	available, err := client.IsCarAvailable(context.Background(), 10)
	require.NoError(t, err)
	assert.True(t, available)

	client = NewCarClient(&fakeCarServiceClient{err: status.Error(codes.NotFound, "нет такого")})
	_, err = client.IsCarAvailable(context.Background(), 10)
	assert.ErrorIs(t, err, models.ErrCarNotFound)

	client = NewCarClient(&fakeCarServiceClient{err: errors.New("нет связи")})
	_, err = client.IsCarAvailable(context.Background(), 10)
	assert.ErrorContains(t, err, "нет связи")
}
