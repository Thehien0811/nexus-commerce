package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Event is the envelope published to NATS JetStream.
type Event struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

// Handler consumes an event payload.
type Handler func(ctx context.Context, subject string, payload []byte)

// Bus is the event publishing/subscribing abstraction. It uses NATS JetStream
// when NATS_URL is reachable and falls back to an in-process bus otherwise.
type Bus interface {
	Publish(ctx context.Context, subject string, event Event) error
	Subscribe(subject, durable string, handler Handler) error
	Close()
}

type memoryBus struct {
	mu   sync.RWMutex
	subs []memSub
}

func (*memoryBus) Durable() bool { return false }

type memSub struct {
	pattern string
	handler Handler
}

func newMemoryBus() *memoryBus { return &memoryBus{} }

func (m *memoryBus) Publish(ctx context.Context, subject string, event Event) error {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	event.Timestamp = time.Now().UTC()
	if event.Type == "" {
		event.Type = subject
	}
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	m.mu.RLock()
	subs := append([]memSub(nil), m.subs...)
	m.mu.RUnlock()
	for _, s := range subs {
		if matchSubject(s.pattern, subject) {
			go s.handler(context.Background(), subject, b)
		}
	}
	return nil
}

func (m *memoryBus) Subscribe(subject, _ string, handler Handler) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subs = append(m.subs, memSub{pattern: subject, handler: handler})
	return nil
}

func (m *memoryBus) Close() {}

func matchSubject(pattern, subject string) bool {
	if pattern == subject {
		return true
	}
	if strings.HasSuffix(pattern, ".>") {
		return strings.HasPrefix(subject, strings.TrimSuffix(pattern, ">"))
	}
	if pattern == ">" {
		return true
	}
	return false
}

type natsBus struct {
	conn *nats.Conn
	js   jetstream.JetStream
	subs []jetstream.ConsumeContext
	log  *slog.Logger
}

func (*natsBus) Durable() bool { return true }

const streamName = "NEXUS"

func newNATSBus(url string, log *slog.Logger) (*natsBus, error) {
	conn, err := nats.Connect(url, nats.Name("nexus-services"), nats.Timeout(3*time.Second))
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := js.Stream(ctx, streamName); err != nil {
		if _, err := js.CreateStream(ctx, jetstream.StreamConfig{
			Name:     streamName,
			Subjects: []string{"orders.>", "inventory.>", "notifications.>"},
			Storage:  jetstream.FileStorage,
		}); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return &natsBus{conn: conn, js: js, log: log}, nil
}

func (n *natsBus) Publish(ctx context.Context, subject string, event Event) error {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	event.Timestamp = time.Now().UTC()
	if event.Type == "" {
		event.Type = subject
	}
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if event.ID != "" {
		_, err = n.js.Publish(ctx, subject, b, jetstream.WithMsgID(event.ID))
	} else {
		_, err = n.js.Publish(ctx, subject, b)
	}
	return err
}

func (n *natsBus) Subscribe(subject, durable string, handler Handler) error {
	cons, err := n.js.CreateOrUpdateConsumer(context.Background(), streamName, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       30 * time.Second,
	})
	if err != nil {
		return err
	}
	cc, err := cons.Consume(func(msg jetstream.Msg) {
		handler(context.Background(), msg.Subject(), msg.Data())
		if err := msg.Ack(); err != nil && n.log != nil {
			n.log.Warn("nats_ack_failed", "error", err)
		}
	})
	if err != nil {
		return err
	}
	n.subs = append(n.subs, cc)
	return nil
}

func (n *natsBus) Close() {
	for _, cc := range n.subs {
		cc.Stop()
	}
	_ = n.conn.Flush()
	n.conn.Close()
}

// Open connects to NATS JetStream when url is provided, otherwise returns the
// in-process fallback. The boolean reports whether NATS JetStream is active.
func Open(url string, log *slog.Logger) (Bus, bool) {
	if url == "" {
		return newMemoryBus(), false
	}
	bus, err := newNATSBus(url, log)
	if err != nil {
		if log != nil {
			log.Warn("nats_unavailable_using_memory_bus", "error", err)
		}
		return newMemoryBus(), false
	}
	return bus, true
}
