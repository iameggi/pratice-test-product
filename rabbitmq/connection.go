package rabbitmq

import (
	"fmt"
	"log"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ConnectionConfig holds settings for a single AMQP connection.
type ConnectionConfig struct {
	URL            string
	ReconnectDelay time.Duration
	MaxRetries     int
}

// ConnectionManager manages a single AMQP connection with automatic
// reconnection and exponential backoff.
//
// RabbitMQ recommends using separate connections for publishing and consuming
// to avoid head-of-line blocking. Create one ConnectionManager per role.
type ConnectionManager struct {
	cfg  ConnectionConfig
	conn *amqp.Connection
	mu   sync.RWMutex
	done chan struct{}
}

func NewConnectionManager(cfg ConnectionConfig) *ConnectionManager {
	if cfg.ReconnectDelay == 0 {
		cfg.ReconnectDelay = 3 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 10
	}
	return &ConnectionManager{cfg: cfg, done: make(chan struct{})}
}

// Connect establishes the initial connection with exponential backoff retries.
func (cm *ConnectionManager) Connect() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	return cm.dial()
}

// Channel opens a new channel on the current connection.
// Channels are not thread-safe in amqp091-go; callers must create one
// channel per goroutine and close it after use.
func (cm *ConnectionManager) Channel() (*amqp.Channel, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if cm.conn == nil || cm.conn.IsClosed() {
		return nil, fmt.Errorf("rabbitmq: connection not available")
	}
	return cm.conn.Channel()
}

// Close shuts down the connection gracefully.
func (cm *ConnectionManager) Close() {
	close(cm.done)
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.conn != nil && !cm.conn.IsClosed() {
		_ = cm.conn.Close()
	}
}

// dial connects to the broker with exponential backoff.
// Caller must hold cm.mu (write lock).
func (cm *ConnectionManager) dial() error {
	delay := cm.cfg.ReconnectDelay
	for attempt := 1; attempt <= cm.cfg.MaxRetries; attempt++ {
		conn, err := amqp.Dial(cm.cfg.URL)
		if err == nil {
			cm.conn = conn
			go cm.watchConnection()
			log.Printf("[RabbitMQ] Connected to broker (attempt %d)", attempt)
			return nil
		}
		log.Printf("[RabbitMQ] Connect attempt %d/%d failed: %v — retrying in %s",
			attempt, cm.cfg.MaxRetries, err, delay)
		time.Sleep(delay)
		if delay < 30*time.Second {
			delay *= 2 // exponential backoff, capped at 30 s
		}
	}
	return fmt.Errorf("rabbitmq: could not connect after %d attempts", cm.cfg.MaxRetries)
}

// watchConnection monitors the live connection and triggers reconnect on drop.
func (cm *ConnectionManager) watchConnection() {
	notifyClose := cm.conn.NotifyClose(make(chan *amqp.Error, 1))
	select {
	case amqpErr := <-notifyClose:
		if amqpErr != nil {
			log.Printf("[RabbitMQ] Connection lost: %v — reconnecting...", amqpErr)
			cm.handleReconnect()
		}
	case <-cm.done:
	}
}

func (cm *ConnectionManager) handleReconnect() {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	for {
		select {
		case <-cm.done:
			return
		default:
		}
		if err := cm.dial(); err == nil {
			return
		}
		log.Printf("[RabbitMQ] Reconnect failed — next attempt in %s", cm.cfg.ReconnectDelay)
		time.Sleep(cm.cfg.ReconnectDelay)
	}
}
