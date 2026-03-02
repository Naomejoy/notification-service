package kafka

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"email-service/internal/config"
	"email-service/internal/models"
	workers "email-service/internal/worker"

	"github.com/IBM/sarama"
)

// Consumer reads emails from Kafka topic and routes to priority worker pool
//
// Flow:
//
//	Kafka Topic
//	    ↓
//	Consumer (reads messages)
//	    ↓
//	Priority Worker Pool (routes by priority)
//	    ↓
//	URGENT/HIGH/NORMAL/LOW queues
//	    ↓
//	Workers (process & send via SMTP)
type Consumer struct {
	consumer   sarama.Consumer
	topic      string
	workerPool *workers.PriorityWorkerPool // ✅ Changed from jobQueue
	logger     *log.Logger
	wg         sync.WaitGroup
	stopChan   chan struct{}
}

func NewConsumer(
	cfg config.KafkaConfig,
	workerPool *workers.PriorityWorkerPool,
) (*Consumer, error) {

	saramaConfig := sarama.NewConfig()
	saramaConfig.Version = sarama.V2_6_0_0
	saramaConfig.Consumer.Return.Errors = true

	// Create consumer
	consumer, err := sarama.NewConsumer(cfg.Brokers, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
	}

	return &Consumer{
		consumer:   consumer,
		topic:      cfg.Topic,
		workerPool: workerPool,
		logger:     log.New(log.Writer(), "[Kafka Consumer] ", log.LstdFlags),
		stopChan:   make(chan struct{}),
	}, nil
}

func (c *Consumer) Start() error {
	c.logger.Println("🚀 Starting Kafka consumer...")

	// Read all available partitions for the topic
	partitions, err := c.consumer.Partitions(c.topic)
	if err != nil {
		return fmt.Errorf("failed to get partitions: %w", err)
	}

	c.logger.Printf("Found %d partitions for topic %s", len(partitions), c.topic)

	// Create partition consumer for each partition
	for _, partition := range partitions {
		c.wg.Add(1)
		go c.consumePartition(partition)
	}

	c.logger.Println("✅ Consumer started")
	return nil
}

// consumePartition reads messages from a single partition
func (c *Consumer) consumePartition(partition int32) {
	defer c.wg.Done()

	c.logger.Printf("Starting consumer for partition %d", partition)

	partitionConsumer, err := c.consumer.ConsumePartition(
		c.topic,
		partition,
		sarama.OffsetNewest,
	)
	if err != nil {
		c.logger.Printf("Failed to create partition consumer for partition %d: %v", partition, err)
		return
	}
	defer partitionConsumer.Close()

	// Read messages from partition
	for {
		select {
		case <-c.stopChan:
			c.logger.Printf("Stopping consumer for partition %d", partition)
			return

		case message := <-partitionConsumer.Messages():
			c.handleMessage(message)

		case err := <-partitionConsumer.Errors():
			c.logger.Printf("❌ Partition %d error: %v", partition, err.Err)
		}
	}
}

// handleMessage processes a single Kafka message

func (c *Consumer) handleMessage(message *sarama.ConsumerMessage) {
	// 1. Deserialize JSON to Email
	var email models.Email
	err := json.Unmarshal(message.Value, &email)
	if err != nil {
		c.logger.Printf("❌ Failed to unmarshal email: %v", err)
		return
	}

	// Route to priority worker pool
	c.workerPool.EnqueueEmail(&email)

	c.logger.Printf(" Email %s routed to %s priority queue", email.ID, email.Priority)
}

// Stop gracefully stops the consumer
func (c *Consumer) Stop() {
	c.logger.Println("Stopping Kafka consumer...")
	close(c.stopChan)
	c.wg.Wait()
	c.consumer.Close()
	c.logger.Println(" Consumer stopped")
}
