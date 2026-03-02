package kafka

import (
	"encoding/json"
	"fmt"
	"log"

	"email-service/internal/config"
	"email-service/internal/models"

	"github.com/IBM/sarama"
)

// Producer handles publishing emails to Kafka topic
type Producer struct {
	producer sarama.SyncProducer
	topic    string
}

// NewProducer creates a new Kafka producer
//
// Parameters:
//   - cfg: Kafka configuration from environment
//   - Brokers: List of Kafka broker addresses
//   - Topic: Kafka topic to publish to
//
// Example config:
//
//	KAFKA_BROKERS=localhost:9092
//	KAFKA_TOPIC=email-events
//
// Returns: Producer instance ready to publish emails
//
// Error handling:
//   - Returns error if cannot connect to Kafka brokers
//   - Failed connections should cause application startup to fail
func NewProducer(cfg config.KafkaConfig) (*Producer, error) {
	// Create Sarama producer configuration
	config := sarama.NewConfig()
	config.Version = sarama.V2_6_0_0
	config.Producer.Return.Successes = true // Wait for successful send
	config.Producer.Return.Errors = true    // Return any errors

	// Create synchronous producer
	// Synchronous = waits for response before returning
	// (unlike async which fires and forgets)
	producer, err := sarama.NewSyncProducer(cfg.Brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	return &Producer{
		producer: producer,
		topic:    cfg.Topic,
	}, nil
}

// PublishEmail publishes an email to Kafka topic
//
// What it does:
//  1. Converts email model to JSON
//  2. Sends to Kafka topic
//  3. Returns success or error
//
// Parameters:
//   - email: Email model with all fields populated
//
// Returns:
//   - error: nil if published successfully
//
// Why Kafka?
//   - Decouples sender from processor
//   - Enables async processing
//   - Provides durability (messages persisted)
//   - Allows multiple consumers (workers)
//   - Natural buffering if workers are slow
//
// Flow:
//
//	Handler (fast) → Kafka → Worker Pool (slow)
//	Handler returns immediately while workers process in background
//
// Example:
//
//	email := &models.Email{
//	    ID: uuid.New(),
//	    TemplateID: templateID,
//	    Recipients: [...],
//	    Subject: "Welcome",
//	    Body: "<h1>Welcome John</h1>",
//	    Status: "PENDING",
//	}
//	err := producer.PublishEmail(email)
//	if err != nil {
//	    log.Printf("Failed to publish: %v", err)
//	}
func (p *Producer) PublishEmail(email *models.Email) error {
	// 1. Convert email to JSON
	// This serializes the entire email struct into bytes
	emailJSON, err := json.Marshal(email)
	if err != nil {
		log.Printf("❌ Failed to marshal email: %v", err)
		return fmt.Errorf("failed to marshal email: %w", err)
	}

	// 2. Create Kafka message
	// Key: Use email ID as key for partitioning
	//      Ensures same email always goes to same partition
	//      Allows ordering of operations on same email
	// Value: The serialized email JSON
	message := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(email.ID.String()),
		Value: sarama.ByteEncoder(emailJSON),
	}

	// 3. Send to Kafka synchronously
	// partition: Which partition the message went to
	// offset: Position in partition
	// err: Any error from Kafka
	partition, offset, err := p.producer.SendMessage(message)
	if err != nil {
		log.Printf("❌ Failed to publish email %s to Kafka: %v", email.ID, err)
		return fmt.Errorf("failed to publish email: %w", err)
	}

	// 4. Log success
	log.Printf("✅ Email %s published to Kafka (partition=%d, offset=%d)",
		email.ID, partition, offset)

	return nil
}

// Close closes the Kafka producer connection
//
// Why important:
//   - Flushes any pending messages
//   - Closes TCP connections
//   - Releases resources
//
// Should be called during graceful shutdown:
//
//	defer producer.Close()
func (p *Producer) Close() error {
	return p.producer.Close()
}
