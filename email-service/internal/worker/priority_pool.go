// package workers

// import (
// 	"log"
// 	"sync"

// 	"email-service/internal/models"
// 	"email-service/internal/service"
// 	"email-service/internal/smtp"
// )

// type WorkerPoolConfig struct {
// 	UrgentWorkers int
// 	HighWorkers   int
// 	NormalWorkers int
// 	LowWorkers    int
// 	QueueSize     int
// }

// type PriorityWorkerPool struct {
// 	urgentQueue  chan *models.Email
// 	highQueue    chan *models.Email
// 	normalQueue  chan *models.Email
// 	lowQueue     chan *models.Email
// 	emailService service.EmailServiceInterface
// 	smtpService  *smtp.SMTPService
// 	config       WorkerPoolConfig
// 	wg           sync.WaitGroup
// 	stopChan     chan struct{}
// 	logger       *log.Logger
// }

// func NewPriorityWorkerPool(
// 	emailService service.EmailServiceInterface,
// 	smtpService *smtp.SMTPService,
// 	config WorkerPoolConfig,
// ) *PriorityWorkerPool {
// 	return &PriorityWorkerPool{
// 		urgentQueue:  make(chan *models.Email, config.QueueSize),
// 		highQueue:    make(chan *models.Email, config.QueueSize),
// 		normalQueue:  make(chan *models.Email, config.QueueSize),
// 		lowQueue:     make(chan *models.Email, config.QueueSize),
// 		emailService: emailService,
// 		smtpService:  smtpService,
// 		config:       config,
// 		stopChan:     make(chan struct{}),
// 		logger:       log.New(log.Writer(), "[PriorityWorkerPool] ", log.LstdFlags),
// 	}
// }

// func (p *PriorityWorkerPool) Start() {
// 	p.logger.Println("🚀 Starting...")
// 	p.startWorkers("URGENT", p.urgentQueue, p.config.UrgentWorkers)
// 	p.startWorkers("HIGH", p.highQueue, p.config.HighWorkers)
// 	p.startWorkers("NORMAL", p.normalQueue, p.config.NormalWorkers)
// 	p.startWorkers("LOW", p.lowQueue, p.config.LowWorkers)
// }

// func (p *PriorityWorkerPool) startWorkers(priority string, queue chan *models.Email, count int) {
// 	for i := 0; i < count; i++ {
// 		p.wg.Add(1)
// 		go p.worker(priority, i+1, queue)
// 	}
// }

// func (p *PriorityWorkerPool) worker(priority string, id int, queue chan *models.Email) {
// 	defer p.wg.Done()
// 	p.logger.Printf("[%s #%d] Started", priority, id)

// 	for {
// 		select {
// 		case <-p.stopChan:
// 			p.logger.Printf("[%s #%d] Stopped", priority, id)
// 			return
// 		case email := <-queue:
// 			p.processEmail(priority, id, email)
// 		}
// 	}
// }

// func (p *PriorityWorkerPool) processEmail(priority string, id int, email *models.Email) {
// 	p.logger.Printf("[%s #%d] Processing %s", priority, id, email.ID)

// 	if err := p.emailService.MarkAsProcessing(email.ID); err != nil {
// 		p.logger.Printf("❌ Failed to mark as processing: %v", err)
// 		return
// 	}

// 	recipients, err := p.emailService.GetRecipients(email)
// 	if err != nil {
// 		p.handleError(email, "Failed to get recipients: "+err.Error())
// 		return
// 	}

// 	if err := p.smtpService.SendEmail(recipients, email.Subject, email.Body, ""); err != nil {
// 		p.handleError(email, "SMTP failed: "+err.Error())
// 		return
// 	}

// 	if err := p.emailService.MarkEmailAsSent(email.ID); err != nil {
// 		p.logger.Printf("⚠️ Sent but failed to update: %v", err)
// 		return
// 	}

// 	p.logger.Printf("✅ [%s #%d] Email %s sent", priority, id, email.ID)
// }

// func (p *PriorityWorkerPool) handleError(email *models.Email, errMsg string) {
// 	email.RetryCount++
// 	if email.RetryCount >= email.MaxRetries {
// 		p.logger.Printf("❌ Email %s failed permanently: %s", email.ID, errMsg)
// 		p.emailService.MarkAsFailed(email.ID, errMsg)
// 	} else {
// 		p.logger.Printf("⚠️ Email %s retry %d/%d: %s", email.ID, email.RetryCount, email.MaxRetries, errMsg)
// 		p.emailService.RetryEmail(email.ID)
// 		p.EnqueueEmail(email)
// 	}
// }

// func (p *PriorityWorkerPool) EnqueueEmail(email *models.Email) {
// 	var queue chan *models.Email
// 	switch email.Priority {
// 	case models.PriorityUrgent:
// 		queue = p.urgentQueue
// 	case models.PriorityHigh:
// 		queue = p.highQueue
// 	case models.PriorityNormal:
// 		queue = p.normalQueue
// 	case models.PriorityLow:
// 		queue = p.lowQueue
// 	default:
// 		queue = p.normalQueue
// 	}

// 	select {
// 	case queue <- email:
// 	case <-p.stopChan:
// 	default:
// 		p.logger.Printf("⚠️ Queue full, email %s dropped", email.ID)
// 	}
// }

// func (p *PriorityWorkerPool) Stop() {
// 	p.logger.Println("🛑 Stopping...")
// 	close(p.stopChan)
// 	p.wg.Wait()
// 	p.logger.Println("✅ Stopped")
// }

//	func (p *PriorityWorkerPool) GetQueueLengths() map[string]int {
//		return map[string]int{
//			"URGENT": len(p.urgentQueue),
//			"HIGH":   len(p.highQueue),
//			"NORMAL": len(p.normalQueue),
//			"LOW":    len(p.lowQueue),
//		}
//	}

// package workers

// import (
// 	"fmt"
// 	"log"
// 	"sync"

// 	"email-service/internal/models"
// 	"email-service/internal/service"
// 	"email-service/internal/smtp"
// )

// type WorkerPoolConfig struct {
// 	UrgentWorkers int
// 	HighWorkers   int
// 	NormalWorkers int
// 	LowWorkers    int
// 	QueueSize     int
// }

// type PriorityWorkerPool struct {
// 	urgentQueue  chan *models.Email
// 	highQueue    chan *models.Email
// 	normalQueue  chan *models.Email
// 	lowQueue     chan *models.Email
// 	emailService service.EmailServiceInterface
// 	smtpService  *smtp.SMTPService
// 	config       WorkerPoolConfig
// 	wg           sync.WaitGroup
// 	stopChan     chan struct{}
// 	logger       *log.Logger
// }

// func NewPriorityWorkerPool(
// 	emailService service.EmailServiceInterface,
// 	smtpService *smtp.SMTPService,
// 	config WorkerPoolConfig,
// ) *PriorityWorkerPool {
// 	return &PriorityWorkerPool{
// 		urgentQueue:  make(chan *models.Email, config.QueueSize),
// 		highQueue:    make(chan *models.Email, config.QueueSize),
// 		normalQueue:  make(chan *models.Email, config.QueueSize),
// 		lowQueue:     make(chan *models.Email, config.QueueSize),
// 		emailService: emailService,
// 		smtpService:  smtpService,
// 		config:       config,
// 		stopChan:     make(chan struct{}),
// 		logger:       log.New(log.Writer(), "[PriorityWorkerPool] ", log.LstdFlags),
// 	}
// }

// func (p *PriorityWorkerPool) Start() {
// 	p.logger.Println("🚀 Starting...")
// 	p.startWorkers("URGENT", p.urgentQueue, p.config.UrgentWorkers)
// 	p.startWorkers("HIGH", p.highQueue, p.config.HighWorkers)
// 	p.startWorkers("NORMAL", p.normalQueue, p.config.NormalWorkers)
// 	p.startWorkers("LOW", p.lowQueue, p.config.LowWorkers)
// }

// func (p *PriorityWorkerPool) startWorkers(priority string, queue chan *models.Email, count int) {
// 	for i := 0; i < count; i++ {
// 		p.wg.Add(1)
// 		go p.worker(priority, i+1, queue)
// 	}
// }

// func (p *PriorityWorkerPool) worker(priority string, id int, queue chan *models.Email) {
// 	defer p.wg.Done()
// 	p.logger.Printf("[%s #%d] Started", priority, id)

// 	for {
// 		select {
// 		case <-p.stopChan:
// 			p.logger.Printf("[%s #%d] Stopped", priority, id)
// 			return
// 		case email := <-queue:
// 			p.processEmail(priority, id, email)
// 		}
// 	}
// }

// // ✅ UPDATED: Process email with per-recipient tracking
// func (p *PriorityWorkerPool) processEmail(priority string, id int, email *models.Email) {
// 	p.logger.Printf("[%s #%d] Processing %s", priority, id, email.ID)

// 	// ✅ Mark email as processing (correct method name)
// 	if err := p.emailService.MarkEmailAsProcessing(email.ID); err != nil {
// 		p.logger.Printf("❌ Failed to mark as processing: %v", err)
// 		return
// 	}

// 	// ✅ Get PENDING recipients for this email (from EmailRecipient table)
// 	recipients, err := p.emailService.GetPendingRecipientsByEmail(email.ID)
// 	if err != nil {
// 		p.logger.Printf("❌ Failed to get recipients: %v", err)
// 		p.emailService.MarkEmailAsFailed(email.ID, "Failed to get recipients: "+err.Error())
// 		return
// 	}

// 	if len(recipients) == 0 {
// 		p.logger.Printf("✅ [%s #%d] No pending recipients for %s", priority, id, email.ID)
// 		return
// 	}

// 	// ✅ Send to EACH recipient individually
// 	allSent := true
// 	failedCount := 0

// 	for _, recipient := range recipients {
// 		// Send to this recipient only
// 		err := p.smtpService.SendEmail(
// 			[]string{recipient.RecipientEmail}, // ✅ One recipient at a time
// 			email.Subject,
// 			email.Body,
// 			"",
// 		)

// 		if err != nil {
// 			allSent = false
// 			failedCount++
// 			p.logger.Printf("❌ [%s #%d] Failed to send to %s: %v", priority, id, recipient.RecipientEmail, err)
// 			// ✅ Mark THIS recipient as failed (correct method name)
// 			p.emailService.MarkRecipientAsFailed(recipient.ID, err.Error())
// 		} else {
// 			p.logger.Printf("✅ [%s #%d] Sent to %s", priority, id, recipient.RecipientEmail)
// 			// ✅ Mark THIS recipient as sent (correct method name)
// 			p.emailService.MarkRecipientAsSent(recipient.ID)
// 		}
// 	}

// 	// ✅ Update email status based on all recipients
// 	if allSent {
// 		// All recipients sent successfully
// 		p.emailService.MarkEmailAsSent(email.ID)
// 		p.logger.Printf("✅ [%s #%d] Email %s sent to all %d recipients", priority, id, email.ID, len(recipients))
// 	} else {
// 		// Some recipients failed
// 		failureMsg := fmt.Sprintf("Some recipients failed: %d/%d", failedCount, len(recipients))
// 		p.emailService.MarkEmailAsFailed(email.ID, failureMsg)
// 		p.logger.Printf("⚠️ [%s #%d] Email %s: %d/%d recipients failed", priority, id, email.ID, failedCount, len(recipients))
// 	}
// }

// func (p *PriorityWorkerPool) EnqueueEmail(email *models.Email) {
// 	var queue chan *models.Email
// 	switch email.Priority {
// 	case models.PriorityUrgent:
// 		queue = p.urgentQueue
// 	case models.PriorityHigh:
// 		queue = p.highQueue
// 	case models.PriorityNormal:
// 		queue = p.normalQueue
// 	case models.PriorityLow:
// 		queue = p.lowQueue
// 	default:
// 		queue = p.normalQueue
// 	}

// 	select {
// 	case queue <- email:
// 	case <-p.stopChan:
// 	default:
// 		p.logger.Printf("⚠️ Queue full, email %s dropped", email.ID)
// 	}
// }

// func (p *PriorityWorkerPool) Stop() {
// 	p.logger.Println("🛑 Stopping...")
// 	close(p.stopChan)
// 	p.wg.Wait()
// 	p.logger.Println("✅ Stopped")
// }

//	func (p *PriorityWorkerPool) GetQueueLengths() map[string]int {
//		return map[string]int{
//			"URGENT": len(p.urgentQueue),
//			"HIGH":   len(p.highQueue),
//			"NORMAL": len(p.normalQueue),
//			"LOW":    len(p.lowQueue),
//		}
//	}
package workers

import (
	"fmt"
	"log"
	"sync"

	"email-service/internal/models"
	"email-service/internal/service"
	"email-service/internal/smtp"
)

type WorkerPoolConfig struct {
	UrgentWorkers int
	HighWorkers   int
	NormalWorkers int
	LowWorkers    int
	QueueSize     int
}

type PriorityWorkerPool struct {
	urgentQueue  chan *models.Email
	highQueue    chan *models.Email
	normalQueue  chan *models.Email
	lowQueue     chan *models.Email
	emailService service.EmailServiceInterface
	smtpService  *smtp.SMTPService
	config       WorkerPoolConfig
	wg           sync.WaitGroup
	stopChan     chan struct{}
	logger       *log.Logger
}

func NewPriorityWorkerPool(
	emailService service.EmailServiceInterface,
	smtpService *smtp.SMTPService,
	config WorkerPoolConfig,
) *PriorityWorkerPool {
	return &PriorityWorkerPool{
		urgentQueue:  make(chan *models.Email, config.QueueSize),
		highQueue:    make(chan *models.Email, config.QueueSize),
		normalQueue:  make(chan *models.Email, config.QueueSize),
		lowQueue:     make(chan *models.Email, config.QueueSize),
		emailService: emailService,
		smtpService:  smtpService,
		config:       config,
		stopChan:     make(chan struct{}),
		logger:       log.New(log.Writer(), "[PriorityWorkerPool] ", log.LstdFlags),
	}
}

func (p *PriorityWorkerPool) Start() {
	p.logger.Println("🚀 Starting Priority Worker Pool...")
	p.startWorkers("URGENT", p.urgentQueue, p.config.UrgentWorkers)
	p.startWorkers("HIGH", p.highQueue, p.config.HighWorkers)
	p.startWorkers("NORMAL", p.normalQueue, p.config.NormalWorkers)
	p.startWorkers("LOW", p.lowQueue, p.config.LowWorkers)
	p.logger.Printf("✅ Started %d total workers",
		p.config.UrgentWorkers+p.config.HighWorkers+p.config.NormalWorkers+p.config.LowWorkers)
}

func (p *PriorityWorkerPool) startWorkers(priority string, queue chan *models.Email, count int) {
	for i := 0; i < count; i++ {
		p.wg.Add(1)
		go p.worker(priority, i+1, queue)
	}
	p.logger.Printf("  → Started %d %s workers", count, priority)
}

func (p *PriorityWorkerPool) worker(priority string, id int, queue chan *models.Email) {
	defer p.wg.Done()
	workerID := fmt.Sprintf("%s #%d", priority, id)
	p.logger.Printf("[%s] Started", workerID)

	for {
		select {
		case <-p.stopChan:
			p.logger.Printf("[%s] Stopped", workerID)
			return
		case email := <-queue:
			p.processEmail(workerID, email)
		}
	}
}

// processEmail processes an email by sending to each recipient individually
func (p *PriorityWorkerPool) processEmail(workerID string, email *models.Email) {
	p.logger.Printf("[%s] 📧 Processing email %s", workerID, email.ID)

	// Mark email as processing
	if err := p.emailService.MarkEmailAsProcessing(email.ID); err != nil {
		p.logger.Printf("[%s] ❌ Failed to mark as processing: %v", workerID, err)
		return
	}

	// Get PENDING recipients for this email
	recipients, err := p.emailService.GetPendingRecipientsByEmail(email.ID)
	if err != nil {
		p.logger.Printf("[%s] ❌ Failed to get recipients: %v", workerID, err)
		p.emailService.MarkEmailAsFailed(email.ID, "Failed to get recipients: "+err.Error())
		return
	}

	if len(recipients) == 0 {
		p.logger.Printf("[%s] ✅ No pending recipients for %s - marking as sent", workerID, email.ID)
		p.emailService.MarkEmailAsSent(email.ID)
		return
	}

	p.logger.Printf("[%s] 📬 Sending to %d recipients", workerID, len(recipients))

	// Send to EACH recipient individually
	var sentCount, failedCount int

	for i, recipient := range recipients {
		p.logger.Printf("[%s] 📤 Sending %d/%d to %s", workerID, i+1, len(recipients), recipient.RecipientEmail)

		err := p.smtpService.SendEmail(
			[]string{recipient.RecipientEmail},
			email.Subject,
			email.Body,
			"",
		)

		if err != nil {
			failedCount++
			errMsg := fmt.Sprintf("SMTP error: %v", err)
			p.logger.Printf("[%s] ❌ Failed to send to %s: %v", workerID, recipient.RecipientEmail, err)
			p.emailService.MarkRecipientAsFailed(recipient.ID, errMsg)
		} else {
			sentCount++
			p.logger.Printf("[%s] ✅ Sent to %s", workerID, recipient.RecipientEmail)
			p.emailService.MarkRecipientAsSent(recipient.ID)
		}
	}

	// Update email status based on results
	p.updateEmailStatus(workerID, email, sentCount, failedCount, len(recipients))
}

// updateEmailStatus updates the email status based on recipient results
func (p *PriorityWorkerPool) updateEmailStatus(
	workerID string,
	email *models.Email,
	sentCount, failedCount, totalCount int,
) {
	p.logger.Printf("[%s] 📊 Results: %d sent, %d failed, %d total",
		workerID, sentCount, failedCount, totalCount)

	switch {
	case sentCount == totalCount:
		// All recipients sent successfully
		if err := p.emailService.MarkEmailAsSent(email.ID); err != nil {
			p.logger.Printf("[%s] ⚠️ Failed to mark email as sent: %v", workerID, err)
		}
		p.logger.Printf("[%s] ✅ Email %s fully sent to all %d recipients", workerID, email.ID, totalCount)

	case failedCount == totalCount:
		// All recipients failed
		errMsg := fmt.Sprintf("All %d recipients failed", totalCount)
		if err := p.emailService.MarkEmailAsFailed(email.ID, errMsg); err != nil {
			p.logger.Printf("[%s] ⚠️ Failed to mark email as failed: %v", workerID, err)
		}
		p.logger.Printf("[%s] ❌ Email %s failed - all recipients failed", workerID, email.ID)

	default:
		// Partial success - some sent, some failed
		errMsg := fmt.Sprintf("Partial: %d/%d sent, %d failed", sentCount, totalCount, failedCount)
		if err := p.emailService.MarkEmailAsFailed(email.ID, errMsg); err != nil {
			p.logger.Printf("[%s] ⚠️ Failed to mark email as partial failure: %v", workerID, err)
		}
		p.logger.Printf("[%s] ⚠️ Email %s partial: %d sent, %d failed", workerID, email.ID, sentCount, failedCount)
	}
}

// EnqueueEmail adds an email to the appropriate priority queue
func (p *PriorityWorkerPool) EnqueueEmail(email *models.Email) {
	var queue chan *models.Email
	var queueName string

	switch email.Priority {
	case models.PriorityUrgent:
		queue = p.urgentQueue
		queueName = "URGENT"
	case models.PriorityHigh:
		queue = p.highQueue
		queueName = "HIGH"
	case models.PriorityNormal:
		queue = p.normalQueue
		queueName = "NORMAL"
	case models.PriorityLow:
		queue = p.lowQueue
		queueName = "LOW"
	default:
		queue = p.normalQueue
		queueName = "NORMAL"
	}

	select {
	case queue <- email:
		p.logger.Printf("📥 Email %s enqueued to %s queue", email.ID, queueName)
	case <-p.stopChan:
		p.logger.Printf("⚠️ Pool stopped, email %s not enqueued", email.ID)
	default:
		p.logger.Printf("⚠️ %s queue full, email %s dropped", queueName, email.ID)
	}
}

func (p *PriorityWorkerPool) Stop() {
	p.logger.Println("🛑 Stopping Priority Worker Pool...")
	close(p.stopChan)
	p.wg.Wait()
	p.logger.Println("✅ Priority Worker Pool stopped")
}

func (p *PriorityWorkerPool) GetQueueLengths() map[string]int {
	return map[string]int{
		"URGENT": len(p.urgentQueue),
		"HIGH":   len(p.highQueue),
		"NORMAL": len(p.normalQueue),
		"LOW":    len(p.lowQueue),
	}
}

// GetStats returns worker pool statistics
func (p *PriorityWorkerPool) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"queue_lengths": p.GetQueueLengths(),
		"workers": map[string]int{
			"urgent": p.config.UrgentWorkers,
			"high":   p.config.HighWorkers,
			"normal": p.config.NormalWorkers,
			"low":    p.config.LowWorkers,
		},
	}
}
