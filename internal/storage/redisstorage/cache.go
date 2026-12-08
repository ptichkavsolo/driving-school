// Package redisstorage кэширует расписание пользователей в Redis.
package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"driving-school/internal/models"
)

// RedisCache хранит расписание пользователей в Redis в виде JSON.
// Ключ: schedule:user:{id}. Через ttl ключ удаляется автоматически.
type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisCache создаёт кэш расписания.
func NewRedisCache(client *redis.Client, ttl time.Duration) *RedisCache {
	return &RedisCache{client: client, ttl: ttl}
}

// ScheduleKey возвращает ключ Redis для расписания пользователя.
func ScheduleKey(userID int32) string {
	return fmt.Sprintf("schedule:user:%d", userID)
}

// GetSchedule возвращает расписание из кэша. Второе значение false, если ключа нет.
func (c *RedisCache) GetSchedule(ctx context.Context, userID int32) ([]models.Lesson, bool, error) {
	data, err := c.client.Get(ctx, ScheduleKey(userID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil // ключа нет: это промах кэша, а не ошибка
	}
	if err != nil {
		return nil, false, err
	}
	var lessons []models.Lesson
	if err := json.Unmarshal(data, &lessons); err != nil {
		return nil, false, fmt.Errorf("в кэше испорченные данные: %w", err)
	}
	return lessons, true, nil
}

// SetSchedule сохраняет расписание в кэш на время ttl.
func (c *RedisCache) SetSchedule(ctx context.Context, userID int32, lessons []models.Lesson) error {
	if lessons == nil {
		lessons = []models.Lesson{} // пустое расписание тоже кэшируется
	}
	data, err := json.Marshal(lessons)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, ScheduleKey(userID), data, c.ttl).Err()
}

// DeleteSchedule удаляет расписание пользователей из кэша.
func (c *RedisCache) DeleteSchedule(ctx context.Context, userIDs ...int32) error {
	if len(userIDs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		keys = append(keys, ScheduleKey(id))
	}
	return c.client.Del(ctx, keys...).Err()
}
