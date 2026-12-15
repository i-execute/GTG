package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	"github.com/segmentio/kafka-go"
)

const (
	defaultQueueSize = 4096
	defaultBatchSize = 64
	defaultFlushTick = 25 * time.Millisecond
)

type Publisher interface {
	Publish(ctx context.Context, event domain.AuditEvent) error
	Close() error
}

type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, domain.AuditEvent) error { return nil }
func (NoopPublisher) Close() error                                     { return nil }

// KafkaPublisher batches events asynchronously so broker stalls never block userbot workers.
type KafkaPublisher struct {
	writer  *kafka.Writer
	queue   chan kafka.Message
	dropped atomic.Int64
	closed  atomic.Bool
	wg      sync.WaitGroup
}

func NewKafka(brokers []string, topic, clientID string) (*KafkaPublisher, error) {
	if len(brokers) == 0 || topic == "" {
		return nil, fmt.Errorf("broker: kafka requires brokers and topic")
	}
	w := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.Hash{},
		BatchSize:              defaultBatchSize,
		BatchTimeout:           defaultFlushTick,
		RequiredAcks:           kafka.RequireOne,
		AllowAutoTopicCreation: true,
		Transport:              &kafka.Transport{ClientID: clientID},
	}
	k := &KafkaPublisher{
		writer: w,
		queue:  make(chan kafka.Message, defaultQueueSize),
	}
	k.wg.Add(1)
	go k.loop()
	return k, nil
}

func (k *KafkaPublisher) Publish(_ context.Context, ev domain.AuditEvent) error {
	if k.closed.Load() {
		return nil
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	key := ev.AccountID
	if key == "" {
		key = ev.Type
	}
	msg := kafka.Message{
		Key:     []byte(key),
		Value:   body,
		Time:    ev.Timestamp,
		Headers: []kafka.Header{{Key: "account_id", Value: []byte(ev.AccountID)}, {Key: "event_type", Value: []byte(ev.Type)}},
	}
	select {
	case k.queue <- msg:
	default:
		k.dropped.Add(1)
	}
	return nil
}

func (k *KafkaPublisher) Dropped() int64 { return k.dropped.Load() }

func (k *KafkaPublisher) loop() {
	defer k.wg.Done()
	batch := make([]kafka.Message, 0, defaultBatchSize)
	ticker := time.NewTicker(defaultFlushTick)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = k.writer.WriteMessages(ctx, batch...)
		cancel()
		clear(batch)
		batch = batch[:0]
	}

	for {
		select {
		case msg, ok := <-k.queue:
			if !ok {
				flush()
				return
			}
			batch = append(batch, msg)
			if len(batch) >= defaultBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (k *KafkaPublisher) Close() error {
	if k == nil || k.writer == nil {
		return nil
	}
	if k.closed.CompareAndSwap(false, true) {
		close(k.queue)
		k.wg.Wait()
	}
	return k.writer.Close()
}
