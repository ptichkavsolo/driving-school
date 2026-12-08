package redisstorage

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"driving-school/internal/models"
)

// newTestCache запускает miniredis (Redis в памяти) и создаёт кэш поверх него.
func newTestCache(t *testing.T) (*RedisCache, *miniredis.Miniredis) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewRedisCache(client, 10*time.Minute), server
}

func TestRedisCacheSetGetDelete(t *testing.T) {
	cache, server := newTestCache(t)
	ctx := context.Background()
	lessons := []models.Lesson{{
		ID: 1, StudentID: 1, InstructorID: 2, CarID: 10,
		StartTime: at(10, 0), EndTime: at(11, 0), Status: models.LessonStatusPlanned,
	}}

	_, found, err := cache.GetSchedule(ctx, 2)
	require.NoError(t, err)
	assert.False(t, found, "пока ничего не сохранено, кэш пуст")

	require.NoError(t, cache.SetSchedule(ctx, 2, lessons))
	assert.True(t, server.Exists("schedule:user:2"), "ключ появился в Redis")
	assert.Equal(t, 10*time.Minute, server.TTL("schedule:user:2"), "у ключа есть срок жизни")

	cached, found, err := cache.GetSchedule(ctx, 2)
	require.NoError(t, err)
	require.True(t, found)
	require.Len(t, cached, 1)
	assert.Equal(t, int32(1), cached[0].ID)
	assert.True(t, cached[0].StartTime.Equal(at(10, 0)))

	require.NoError(t, cache.DeleteSchedule(ctx, 1, 2))
	assert.False(t, server.Exists("schedule:user:2"), "ключ удалён")
}

func TestRedisCacheStoresEmptySchedule(t *testing.T) {
	cache, _ := newTestCache(t)
	ctx := context.Background()

	require.NoError(t, cache.SetSchedule(ctx, 5, nil))

	cached, found, err := cache.GetSchedule(ctx, 5)
	require.NoError(t, err)
	assert.True(t, found, "пустое расписание тоже считается найденным")
	assert.Empty(t, cached)
}

func TestRedisCacheExpires(t *testing.T) {
	cache, server := newTestCache(t)
	ctx := context.Background()
	require.NoError(t, cache.SetSchedule(ctx, 3, []models.Lesson{{ID: 7}}))

	server.FastForward(11 * time.Minute) // «прошло» больше 10 минут

	_, found, err := cache.GetSchedule(ctx, 3)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestRedisCacheBrokenData(t *testing.T) {
	cache, server := newTestCache(t)
	require.NoError(t, server.Set("schedule:user:4", "не json"))

	_, found, err := cache.GetSchedule(context.Background(), 4)

	assert.Error(t, err)
	assert.False(t, found)
}

func TestRedisCacheDeleteWithoutKeys(t *testing.T) {
	cache, _ := newTestCache(t)

	assert.NoError(t, cache.DeleteSchedule(context.Background()))
}

func TestRedisCacheReportsRedisError(t *testing.T) {
	server, err := miniredis.Run()
	require.NoError(t, err)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer client.Close()
	cache := NewRedisCache(client, time.Minute)
	server.Close() // Redis «упал»

	_, _, err = cache.GetSchedule(context.Background(), 1)

	assert.Error(t, err)
}

func TestScheduleKey(t *testing.T) {
	assert.Equal(t, "schedule:user:12", ScheduleKey(12))
}

// at возвращает момент времени 15 декабря 2026 года в указанный час.
func at(hour, minute int) time.Time {
	return time.Date(2026, 12, 15, hour, minute, 0, 0, time.UTC)
}
