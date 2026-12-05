// Package kafka содержит общий код для отправки и чтения сообщений Kafka.
// Используется библиотека segmentio/kafka-go, как в примере преподавателя.
package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

// retryDelay — пауза перед повторной попыткой. В тестах её уменьшают.
var retryDelay = 2 * time.Second

// messageWriter — то, что умеет kafkago.Writer. Интерфейс нужен, чтобы
// в тестах подменить настоящую Kafka заглушкой.
type messageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafkago.Message) error
	Close() error
}

// messageReader — то, что умеет kafkago.Reader.
type messageReader interface {
	ReadMessage(ctx context.Context) (kafkago.Message, error)
	Close() error
}

// Producer отправляет события в Kafka в формате JSON.
type Producer struct {
	writer messageWriter
}

// NewProducer создаёт отправителя. Топик указывается при каждой отправке.
func NewProducer(brokers []string) *Producer {
	return &Producer{writer: &kafkago.Writer{
		Addr:                   kafkago.TCP(brokers...),
		Balancer:               &kafkago.LeastBytes{},
		RequiredAcks:           kafkago.RequireOne,
		BatchTimeout:           10 * time.Millisecond, // не ждать накопления пачки сообщений
		AllowAutoTopicCreation: true,
	}}
}

// Publish превращает событие в JSON и отправляет его в топик.
// key — ключ сообщения, например ID занятия.
func (p *Producer) Publish(ctx context.Context, topic, key string, event any) error {
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("не удалось превратить событие в JSON: %w", err)
	}
	err = p.writer.WriteMessages(ctx, kafkago.Message{Topic: topic, Key: []byte(key), Value: value})
	if err != nil {
		return fmt.Errorf("не удалось отправить событие в топик %s: %w", topic, err)
	}
	slog.Info("событие отправлено в Kafka", "topic", topic, "key", key, "value", string(value))
	return nil
}

// Close закрывает соединение с Kafka.
func (p *Producer) Close() error {
	return p.writer.Close()
}

// Handler обрабатывает содержимое одного сообщения (JSON).
type Handler func(ctx context.Context, value []byte) error

// Consume читает топик, пока не отменён ctx, и передаёт каждое сообщение в handle.
// groupID — имя группы потребителей: Kafka запоминает, какие сообщения группа уже прочитала.
func Consume(ctx context.Context, brokers []string, groupID, topic string, handle Handler) {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: brokers,
		GroupID: groupID,
		Topic:   topic,
	})
	slog.Info("подписка на топик Kafka", "topic", topic, "group", groupID)
	consumeLoop(ctx, reader, topic, handle)
}

// consumeLoop — сам цикл чтения. Вынесен отдельно, чтобы его можно было
// проверить в unit-тесте без настоящей Kafka.
func consumeLoop(ctx context.Context, reader messageReader, topic string, handle Handler) {
	defer func() {
		if err := reader.Close(); err != nil {
			slog.Error("ошибка при закрытии подписки Kafka", "topic", topic, "error", err)
		}
	}()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return // сервис останавливается
			}
			// Ошибку чтения пишем в лог и пробуем снова. Пустое сообщение не разбираем.
			slog.Error("ошибка чтения из Kafka", "topic", topic, "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(retryDelay):
			}
			continue
		}

		slog.Info("получено событие из Kafka", "topic", msg.Topic, "key", string(msg.Key), "value", string(msg.Value))
		if err := handle(ctx, msg.Value); err != nil {
			slog.Error("не удалось обработать событие", "topic", msg.Topic, "error", err)
		}
	}
}

// CreateTopics создаёт топики, если их ещё нет. Kafka может запуститься позже
// сервиса, поэтому функция делает несколько попыток.
func CreateTopics(ctx context.Context, brokers []string, topics []string) error {
	if len(brokers) == 0 {
		return errors.New("не указан адрес Kafka (KAFKA_BROKERS)")
	}
	var err error
	for attempt := 1; attempt <= 15; attempt++ {
		err = createTopics(brokers[0], topics)
		if err == nil {
			slog.Info("топики Kafka готовы", "topics", topics)
			return nil
		}
		slog.Warn("Kafka ещё не готова, повторяю", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	return fmt.Errorf("не удалось создать топики Kafka: %w", err)
}

// createTopics подключается к контроллеру Kafka и создаёт топики
// с одной партицией (для учебного проекта этого достаточно).
func createTopics(broker string, topics []string) error {
	conn, err := kafkago.Dial("tcp", broker)
	if err != nil {
		return err
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return err
	}
	controllerConn, err := kafkago.Dial("tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		return err
	}
	defer controllerConn.Close()

	configs := make([]kafkago.TopicConfig, 0, len(topics))
	for _, topic := range topics {
		configs = append(configs, kafkago.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1})
	}
	err = controllerConn.CreateTopics(configs...)
	if err != nil && !errors.Is(err, kafkago.TopicAlreadyExists) {
		return err
	}
	return nil
}
