// package kafka

// import (
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"sync"

// 	"email-service/internal/config"
// 	"email-service/internal/models"

// 	"github.com/IBM/sarama"
// )

// // Consumer reads emails from Kafka topic
// //
// // Flow:
// //
// //	Kafka Topic
// //	    ↓
// //	Consumer (reads messages)
// //	    ↓
// //	Job Queue (chan)
// //	    ↓
// //	Worker Pool (processes)
// type Consumer struct {
// 	consumer       sarama.Consumer
// 	topic          string
// 	consumerGroup  string
// 	jobQueue       chan *models.Email
// 	logger         *log.Logger
// 	wg             sync.WaitGroup
// 	stopChan       chan struct{}
// 	partitionCount int
// }

// func NewConsumer(
// 	cfg config.KafkaConfig,
// 	jobQueue chan *models.Email,
// 	partitionCount int,
// ) (*Consumer, error) {
// 	// Create Sarama consumer configuration
// 	config := sarama.NewConfig()
// 	config.Version = sarama.V2_6_0_0
// 	config.Consumer.Return.Errors = true

// 	// Create consumer
// 	consumer, err := sarama.NewConsumer(cfg.Brokers, config)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
// 	}

// 	return &Consumer{
// 		consumer:       consumer,
// 		topic:          cfg.Topic,
// 		consumerGroup:  cfg.ConsumerGroup,
// 		jobQueue:       jobQueue,
// 		logger:         log.New(log.Writer(), "[Kafka Consumer] ", log.LstdFlags),
// 		stopChan:       make(chan struct{}),
// 		partitionCount: partitionCount,
// 	}, nil
// }

// func (c *Consumer) Start() error {
// 	c.logger.Println("🚀 Starting Kafka consumer...")

// 	// Read all available partitions for the topic
// 	partitions, err := c.consumer.Partitions(c.topic)
// 	if err != nil {
// 		return fmt.Errorf("failed to get partitions: %w", err)
// 	}

// 	c.logger.Printf("Found %d partitions for topic %s", len(partitions), c.topic)

// 	// Create partition consumer for each partition
// 	// This allows parallel reading from multiple partitions
// 	for _, partition := range partitions {
// 		c.wg.Add(1)
// 		go c.consumePartition(partition)
// 	}

// 	c.logger.Println("✅ Consumer started")
// 	return nil
// }

// // consumePartition reads messages from a single partition
// //
// // This runs in a goroutine for each partition
// // Allows parallel consumption from multiple partitions
// func (c *Consumer) consumePartition(partition int32) {
// 	defer c.wg.Done()

// 	c.logger.Printf("Starting consumer for partition %d", partition)

// 	// Create partition consumer
// 	// OffsetNewest = start from newest message
// 	// (use OffsetOldest to replay all messages)
// 	partitionConsumer, err := c.consumer.ConsumePartition(
// 		c.topic,
// 		partition,
// 		sarama.OffsetNewest,
// 	)
// 	if err != nil {
// 		c.logger.Printf("❌ Failed to create partition consumer for partition %d: %v", partition, err)
// 		return
// 	}
// 	defer partitionConsumer.Close()

// 	// Read messages from partition
// 	for {
// 		select {
// 		// Stop signal received
// 		case <-c.stopChan:
// 			c.logger.Printf("Stopping consumer for partition %d", partition)
// 			return

// 		// New message received
// 		case message := <-partitionConsumer.Messages():
// 			c.handleMessage(message)

// 		// Error occurred
// 		case err := <-partitionConsumer.Errors():
// 			c.logger.Printf("❌ Partition %d error: %v", partition, err.Err)
// 		}
// 	}
// }

// // handleMessage processes a single Kafka message
// //
// // What it does:
// //  1. Deserialize JSON to Email model
// //  2. Send to job queue
// //  3. Log success/failure
// //
// // If deserialization fails, message is skipped
// // (Bad messages won't block consumer)
// func (c *Consumer) handleMessage(message *sarama.ConsumerMessage) {
// 	// 1. Deserialize JSON to Email
// 	var email models.Email
// 	err := json.Unmarshal(message.Value, &email)
// 	if err != nil {
// 		c.logger.Printf("❌ Failed to unmarshal email: %v", err)
// 		// Skip bad message and continue
// 		return
// 	}

// 	// 2. Send to job queue
// 	// Non-blocking send - if queue is full, log warning
// 	select {
// 	case c.jobQueue <- &email:
// 		c.logger.Printf("✅ Email %s sent to job queue", email.ID)

// 	case <-c.stopChan:
// 		// Consumer is stopping
// 		return

// 	default:
// 		// Queue is full - this shouldn't happen in normal operation
// 		c.logger.Printf("⚠️  Job queue is full, email %s not queued", email.ID)
// 	}
// }

// // Stop gracefully stops the consumer
// //
// // What it does:
// //  1. Sends stop signal to all partition consumers
// //  2. Waits for all goroutines to finish
// //  3. Closes Kafka connection
// //
// // Important:
// //   - Waits for pending messages to be processed
// //   - Must be called before application shutdown
// //
// // Example:
// //
// //	defer consumer.Stop()
// func (c *Consumer) Stop() {
// 	c.logger.Println("Stopping Kafka consumer...")
// 	close(c.stopChan)
// 	c.wg.Wait()
// 	c.consumer.Close()
// 	c.logger.Println("✅ Consumer stopped")
// }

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

// NewConsumer creates a new Kafka consumer
//
// Parameters:
//   - cfg: Kafka configuration (brokers, topic)
//   - workerPool: Priority-based worker pool for processing emails
func NewConsumer(
	cfg config.KafkaConfig,
	workerPool *workers.PriorityWorkerPool, // ✅ Changed parameter
) (*Consumer, error) {
	// Create Sarama consumer configuration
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
		workerPool: workerPool, // ✅ Store worker pool
		logger:     log.New(log.Writer(), "[Kafka Consumer] ", log.LstdFlags),
		stopChan:   make(chan struct{}),
	}, nil
}

// Start begins consuming messages from all partitions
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
		c.logger.Printf("❌ Failed to create partition consumer for partition %d: %v", partition, err)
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
//
// What it does:
//  1. Deserialize JSON to Email model
//  2. Route to priority-based worker pool
//  3. Log success/failure
//
// The worker pool will:
//   - Route URGENT emails to urgent queue (5 workers)
//   - Route HIGH emails to high queue (3 workers)
//   - Route NORMAL emails to normal queue (2 workers)
//   - Route LOW emails to low queue (1 worker)
func (c *Consumer) handleMessage(message *sarama.ConsumerMessage) {
	// 1. Deserialize JSON to Email
	var email models.Email
	err := json.Unmarshal(message.Value, &email)
	if err != nil {
		c.logger.Printf("❌ Failed to unmarshal email: %v", err)
		return
	}

	// 2. ✅ Route to priority worker pool
	c.workerPool.EnqueueEmail(&email)

	c.logger.Printf("✅ Email %s routed to %s priority queue", email.ID, email.Priority)
}

// Stop gracefully stops the consumer
func (c *Consumer) Stop() {
	c.logger.Println("Stopping Kafka consumer...")
	close(c.stopChan)
	c.wg.Wait()
	c.consumer.Close()
	c.logger.Println("✅ Consumer stopped")
}
