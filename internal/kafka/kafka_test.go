package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeWriter запоминает отправленные сообщения вместо отправки в Kafka.
type fakeWriter struct {
	messages []kafkago.Message
	err      error
	closed   bool
}

func (w *fakeWriter) WriteMessages(_ context.Context, msgs ...kafkago.Message) error {
	if w.err != nil {
		return w.err
	}
	w.messages = append(w.messages, msgs...)
	return nil
}

func (w *fakeWriter) Close() error {
	w.closed = true
	return nil
}

func TestPublishSendsJSONToTopic(t *testing.T) {
	writer := &fakeWriter{}
	producer := &Producer{writer: writer}

	err := producer.Publish(context.Background(), "lesson.created", "7", map[string]int{"lesson_id": 7})

	require.NoError(t, err)
	require.Len(t, writer.messages, 1)
	assert.Equal(t, "lesson.created", writer.messages[0].Topic)
	assert.Equal(t, "7", string(writer.messages[0].Key))
	assert.JSONEq(t, `{"lesson_id": 7}`, string(writer.messages[0].Value))

	require.NoError(t, producer.Close())
	assert.True(t, writer.closed)
}

func TestPublishReturnsKafkaError(t *testing.T) {
	producer := &Producer{writer: &fakeWriter{err: errors.New("kafka недоступна")}}

	err := producer.Publish(context.Background(), "lesson.created", "1", map[string]int{"lesson_id": 1})

	assert.ErrorContains(t, err, "kafka недоступна")
}

func TestPublishRejectsEventThatIsNotJSON(t *testing.T) {
	writer := &fakeWriter{}
	producer := &Producer{writer: writer}

	// Канал нельзя превратить в JSON.
	err := producer.Publish(context.Background(), "lesson.created", "1", make(chan int))

	assert.Error(t, err)
	assert.Empty(t, writer.messages)
}

// readResult — то, что вернёт очередной вызов ReadMessage.
type readResult struct {
	msg kafkago.Message
	err error
}

// fakeReader по очереди отдаёт заготовленные результаты, а когда они
// заканчиваются, отменяет контекст, как при остановке сервиса.
type fakeReader struct {
	results []readResult
	cancel  context.CancelFunc
	closed  bool
}

func (r *fakeReader) ReadMessage(ctx context.Context) (kafkago.Message, error) {
	if len(r.results) == 0 {
		r.cancel()
		<-ctx.Done()
		return kafkago.Message{}, ctx.Err()
	}
	next := r.results[0]
	r.results = r.results[1:]
	return next.msg, next.err
}

func (r *fakeReader) Close() error {
	r.closed = true
	return nil
}

func TestConsumeLoopContinuesAfterErrors(t *testing.T) {
	setFastRetry(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := &fakeReader{cancel: cancel, results: []readResult{
		{msg: kafkago.Message{Topic: "t", Value: []byte("first")}},
		{err: errors.New("обрыв соединения")}, // ошибка чтения: цикл должен продолжиться
		{msg: kafkago.Message{Topic: "t", Value: []byte("bad")}},
		{msg: kafkago.Message{Topic: "t", Value: []byte("second")}},
	}}

	var handled []string
	consumeLoop(ctx, reader, "t", func(_ context.Context, value []byte) error {
		handled = append(handled, string(value))
		if string(value) == "bad" {
			return errors.New("не удалось разобрать") // ошибка обработки тоже не останавливает цикл
		}
		return nil
	})

	assert.Equal(t, []string{"first", "bad", "second"}, handled)
	assert.True(t, reader.closed)
}

func TestCreateTopicsNeedsBrokerAddress(t *testing.T) {
	err := CreateTopics(context.Background(), nil, []string{"lesson.created"})

	assert.Error(t, err)
}

func TestCreateTopicsStopsWhenServiceStops(t *testing.T) {
	setFastRetry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// На порту 1 Kafka нет, поэтому каждая попытка заканчивается ошибкой.
	err := CreateTopics(ctx, []string{"127.0.0.1:1"}, []string{"lesson.created"})

	assert.Error(t, err)
}

func setFastRetry(t *testing.T) {
	t.Helper()
	old := retryDelay
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = old })
}
