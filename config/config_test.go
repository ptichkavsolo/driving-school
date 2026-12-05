package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadUsesDefaults(t *testing.T) {
	// t.Setenv с пустым значением имитирует незаданную переменную.
	t.Setenv("GRPC_PORT", "")
	t.Setenv("KAFKA_BROKERS", "")

	cfg := Load()

	assert.Equal(t, "50051", cfg.GRPCPort)
	assert.Equal(t, []string{"localhost:9092"}, cfg.KafkaBrokers)
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("GRPC_PORT", "50053")
	t.Setenv("DATABASE_URL", "postgres://u:p@postgres:5432/db")
	t.Setenv("KAFKA_BROKERS", "kafka:9094, kafka2:9094")
	t.Setenv("USER_SERVICE_ADDR", "user-service:50051")

	cfg := Load()

	assert.Equal(t, "50053", cfg.GRPCPort)
	assert.Equal(t, "postgres://u:p@postgres:5432/db", cfg.DatabaseURL)
	assert.Equal(t, []string{"kafka:9094", "kafka2:9094"}, cfg.KafkaBrokers)
	assert.Equal(t, "user-service:50051", cfg.UserServiceAddr)
}

func TestSplitListSkipsEmptyItems(t *testing.T) {
	assert.Equal(t, []string{"a", "b"}, splitList(" a ,, b ,"))
	assert.Nil(t, splitList(""))
}
