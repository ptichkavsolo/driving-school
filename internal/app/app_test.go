package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectRedisWorksWithRunningRedis(t *testing.T) {
	// miniredis — Redis в памяти, работает только внутри теста.
	server := miniredis.RunT(t)

	client, err := ConnectRedis(context.Background(), server.Addr())

	require.NoError(t, err)
	defer client.Close()
	assert.NoError(t, client.Ping(context.Background()).Err())
}

func TestConnectRedisGivesUpAfterAttempts(t *testing.T) {
	setFastRetry(t, 2)

	_, err := ConnectRedis(context.Background(), "127.0.0.1:1")

	assert.ErrorContains(t, err, "Redis не отвечает")
}

func TestConnectPostgresRejectsBadURL(t *testing.T) {
	_, err := ConnectPostgres(context.Background(), "это не адрес базы")

	assert.ErrorContains(t, err, "неверная строка подключения")
}

func TestWaitForRetriesUntilSuccess(t *testing.T) {
	setFastRetry(t, 5)
	calls := 0

	err := waitFor(context.Background(), "тест", func() error {
		calls++
		if calls < 3 {
			return errors.New("ещё не готово")
		}
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestWaitForStopsWhenContextCancelled(t *testing.T) {
	setFastRetry(t, 100)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := waitFor(ctx, "тест", func() error { return errors.New("не готово") })

	assert.ErrorIs(t, err, context.Canceled)
}

func setFastRetry(t *testing.T, n int) {
	t.Helper()
	oldAttempts, oldDelay := attempts, retryDelay
	attempts, retryDelay = n, time.Millisecond
	t.Cleanup(func() { attempts, retryDelay = oldAttempts, oldDelay })
}
