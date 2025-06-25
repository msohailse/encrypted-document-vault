package services

import (
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQService struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

type ShareDeletionEvent struct {
	ShareID   string    `json:"shareId"`
	UserID    string    `json:"userId"`
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"` // "delete", "expire", etc.
}

func NewRabbitMQService(rabbitMQURL string) (*RabbitMQService, error) {
	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Declare exchange for share events
	err = ch.ExchangeDeclare(
		"share_events", // name
		"fanout",       // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return nil, err
	}

	return &RabbitMQService{
		conn:    conn,
		channel: ch,
	}, nil
}

// PublishShareDeletion publishes a share deletion event to all instances
func (r *RabbitMQService) PublishShareDeletion(shareID, userID string) error {
	event := ShareDeletionEvent{
		ShareID:   shareID,
		UserID:    userID,
		Timestamp: time.Now(),
		Action:    "delete",
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = r.channel.Publish(
		"share_events", // exchange
		"",             // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err == nil {
		log.Printf("🚀 RabbitMQ: Published share deletion event - shareId: %s, userId: %s", shareID, userID)
	}

	return err
}

// ConsumeShareDeletions starts consuming share deletion events
func (r *RabbitMQService) ConsumeShareDeletions(onShareDeleted func(ShareDeletionEvent)) error {
	// Declare queue for this instance
	q, err := r.channel.QueueDeclare(
		"",    // name (empty = auto-generate)
		false, // durable
		false, // delete when unused
		true,  // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return err
	}

	// Bind queue to exchange
	err = r.channel.QueueBind(
		q.Name,         // queue name
		"",             // routing key
		"share_events", // exchange
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Start consuming
	msgs, err := r.channel.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return err
	}

	go func() {
		for d := range msgs {
			var event ShareDeletionEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("❌ Error unmarshaling event: %v", err)
				continue
			}

			log.Printf("📨 RabbitMQ: Received share deletion event - shareId: %s, userId: %s, action: %s",
				event.ShareID, event.UserID, event.Action)
			onShareDeleted(event)
		}
	}()

	return nil
}

// Close closes the RabbitMQ connection
func (r *RabbitMQService) Close() error {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
