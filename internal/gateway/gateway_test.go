package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestServer запускает gateway. Сервисов по этим адресам нет:
// тест проверяет маршруты и Swagger, а не работу сервисов.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	handler, err := NewHandler(ctx, "127.0.0.1:1", "127.0.0.1:1", "127.0.0.1:1")
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestSwaggerJSONIsServed(t *testing.T) {
	server := newTestServer(t)

	resp, err := http.Get(server.URL + "/swagger.json")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
	assert.Contains(t, string(swaggerJSON), "/api/v1/lessons", "в описании API есть адрес занятий")
	assert.Contains(t, string(swaggerJSON), "/api/v1/users")
	assert.Contains(t, string(swaggerJSON), "/api/v1/cars")
}

func TestSwaggerUIIsServed(t *testing.T) {
	server := newTestServer(t)

	resp, err := http.Get(server.URL + "/docs/index.html")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestRESTRequestGoesToGRPCService(t *testing.T) {
	server := newTestServer(t)

	// Сервис недоступен, поэтому gateway должен вернуть ошибку 5xx,
	// а не 404: значит, маршрут /api/v1/users существует и ведёт в gRPC.
	resp, err := http.Get(server.URL + "/api/v1/users")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.GreaterOrEqual(t, resp.StatusCode, 500)
}

func TestUnknownPathReturnsNotFound(t *testing.T) {
	server := newTestServer(t)

	resp, err := http.Get(server.URL + "/no-such-page")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
