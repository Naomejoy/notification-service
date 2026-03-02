// package service

// import (
// 	"email-service/internal/models"
// 	"email-service/internal/repository"
// 	"email-service/internal/utils"

// 	"github.com/google/uuid"
// )

// // EmailServiceInterface defines all email operations
// type EmailServiceInterface interface {
// 	// CRUD Operations
// 	CreateEmail(email *models.Email) error
// 	GetEmailByID(id uuid.UUID) (*models.Email, error)
// 	ListEmails(pagination utils.PaginationParams, filters utils.FilterParams) ([]models.Email, int64, error)

// 	// Status Operations
// 	MarkAsProcessing(id uuid.UUID) error
// 	MarkEmailAsSent(id uuid.UUID) error
// 	MarkAsFailed(id uuid.UUID, errorMessage string) error
// 	CancelEmail(id uuid.UUID) error
// 	RetryEmail(id uuid.UUID) error

// 	// Helper Operations
// 	GetRecipients(email *models.Email) ([]string, error)

// 	// Statistics
// 	// GetEmailStats() (*models.EmailStatistics, error)
// }

// // EmailService implements EmailServiceInterface
// type EmailService struct {
// 	emailRepo *repository.EmailRepository
// }

// // NewEmailService creates a new email service
// func NewEmailService(emailRepo *repository.EmailRepository) *EmailService {
// 	return &EmailService{
// 		emailRepo: emailRepo,
// 	}
// }

// // ==================== CRUD Operations ====================

// // CreateEmail creates a new email record
// func (s *EmailService) CreateEmail(email *models.Email) error {
// 	return s.emailRepo.Create(email)
// }

// // GetEmailByID retrieves an email by ID
// func (s *EmailService) GetEmailByID(id uuid.UUID) (*models.Email, error) {
// 	return s.emailRepo.GetByID(id)
// }

// // ListEmails retrieves emails with pagination and filters
// func (s *EmailService) ListEmails(
// 	pagination utils.PaginationParams,
// 	filters utils.FilterParams,
// ) ([]models.Email, int64, error) {
// 	return s.emailRepo.List(pagination, filters)
// }

// // ==================== Status Operations ====================

// // MarkAsProcessing transitions email from PENDING to PROCESSING
// func (s *EmailService) MarkAsProcessing(id uuid.UUID) error {
// 	return s.emailRepo.UpdateStatus(id, models.StatusProcessing)
// }

// // MarkEmailAsSent marks email as successfully sent
// func (s *EmailService) MarkEmailAsSent(id uuid.UUID) error {
// 	return s.emailRepo.MarkEmailAsSent(id)
// }

// // MarkAsFailed marks email as failed and increments retry count
// func (s *EmailService) MarkAsFailed(id uuid.UUID, errorMessage string) error {
// 	return s.emailRepo.MarkAsFailed(id, errorMessage)
// }

// // CancelEmail cancels a pending email
// func (s *EmailService) CancelEmail(id uuid.UUID) error {
// 	return s.emailRepo.UpdateStatus(id, models.StatusCancelled)
// }

// // RetryEmail resets a failed email to pending for retry
// func (s *EmailService) RetryEmail(id uuid.UUID) error {
// 	return s.emailRepo.ResetToPending(id)
// }

// // ==================== Helper Operations ====================

// // GetRecipients extracts recipients from email
// func (s *EmailService) GetRecipients(email *models.Email) ([]string, error) {
// 	return email.GetRecipients()
// }

// // ==================== Statistics ====================

// // GetEmailStats retrieves email statistics
// // func (s *EmailService) GetEmailStats() (*models.EmailStatistics, error) {
// // 	return s.emailRepo.GetStats()
// // }
package service

import (
	"errors"
	"log"

	"email-service/internal/models"
	"email-service/internal/repository"
	"email-service/internal/utils"

	"github.com/google/uuid"
)

// EmailServiceInterface defines all email operations
type EmailServiceInterface interface {
	// CRUD Operations
	CreateEmailWithRecipients(email *models.Email, recipients []string) error
	GetEmailByID(id uuid.UUID) (*models.Email, error)
	ListEmails(pagination utils.PaginationParams, filters utils.FilterParams) ([]models.Email, int64, error)

	// Email Status Operations
	MarkEmailAsProcessing(id uuid.UUID) error
	MarkEmailAsSent(id uuid.UUID) error
	MarkEmailAsFailed(id uuid.UUID, errorMessage string) error
	CancelEmail(id uuid.UUID) error
	RetryEmail(id uuid.UUID) error

	// Recipient Operations
	MarkRecipientAsSent(recipientID uuid.UUID) error
	MarkRecipientAsFailed(recipientID uuid.UUID, errorMessage string) error
	GetPendingRecipientsByEmail(emailID uuid.UUID) ([]models.EmailRecipient, error)

	// Batch Operations
	GetPendingEmailsByPriority(limit int) ([]models.Email, error)

	// Cleanup Operations
	DeleteEmail(id uuid.UUID) error
	DeleteOldEmails(daysOld int) (int64, error)
}

// EmailService implements EmailServiceInterface
type EmailService struct {
	emailRepo *repository.EmailRepository
}

// NewEmailService creates a new email service
func NewEmailService(emailRepo *repository.EmailRepository) *EmailService {
	return &EmailService{
		emailRepo: emailRepo,
	}
}

// ==================== CRUD Operations ====================

func (s *EmailService) CreateEmailWithRecipients(
	email *models.Email,
	recipients []string,
) error {
	if email == nil {
		return errors.New("email cannot be nil")
	}

	if len(recipients) == 0 {
		return errors.New("recipients list cannot be empty")
	}

	return s.emailRepo.CreateWithRecipients(email, recipients)
}

func (s *EmailService) GetEmailByID(id uuid.UUID) (*models.Email, error) {
	if id == uuid.Nil {
		return nil, errors.New("invalid email ID")
	}

	return s.emailRepo.GetByID(id)
}

func (s *EmailService) ListEmails(
	pagination utils.PaginationParams,
	filters utils.FilterParams,
) ([]models.Email, int64, error) {
	return s.emailRepo.List(pagination, filters)
}

// ==================== Email Status Operations ====================

func (s *EmailService) MarkEmailAsProcessing(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	return s.emailRepo.MarkEmailAsProcessing(id)
}

func (s *EmailService) MarkEmailAsSent(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	return s.emailRepo.MarkEmailAsSent(id)
}

func (s *EmailService) MarkEmailAsFailed(id uuid.UUID, errorMessage string) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	if errorMessage == "" {
		errorMessage = "Unknown error"
	}

	return s.emailRepo.MarkEmailAsFailed(id, errorMessage)
}

func (s *EmailService) CancelEmail(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	return s.emailRepo.UpdateEmailStatus(id, models.StatusCancelled)
}

// ✅ FIXED: RetryEmail now resets failed recipients to pending
func (s *EmailService) RetryEmail(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	log.Printf("🔄 Retrying email %s", id)

	// 1️⃣ Reset failed recipients to pending
	if err := s.emailRepo.ResetFailedRecipientsForRetry(id); err != nil {
		log.Printf("❌ Failed to reset recipients: %v", err)
		return err
	}

	// 2️⃣ Reset email to pending
	if err := s.emailRepo.UpdateEmailStatus(id, models.StatusPending); err != nil {
		log.Printf("❌ Failed to reset email status: %v", err)
		return err
	}

	log.Printf("✅ Email %s reset to PENDING", id)
	return nil
}

// ==================== Recipient Operations ====================

func (s *EmailService) MarkRecipientAsSent(recipientID uuid.UUID) error {
	if recipientID == uuid.Nil {
		return errors.New("invalid recipient ID")
	}

	return s.emailRepo.MarkRecipientAsSent(recipientID)
}

func (s *EmailService) MarkRecipientAsFailed(recipientID uuid.UUID, errorMessage string) error {
	if recipientID == uuid.Nil {
		return errors.New("invalid recipient ID")
	}

	if errorMessage == "" {
		errorMessage = "Unknown error"
	}

	return s.emailRepo.MarkRecipientAsFailed(recipientID, errorMessage)
}

func (s *EmailService) GetPendingRecipientsByEmail(emailID uuid.UUID) ([]models.EmailRecipient, error) {
	if emailID == uuid.Nil {
		return nil, errors.New("invalid email ID")
	}

	return s.emailRepo.GetPendingRecipientsByEmail(emailID)
}

// ==================== Batch Operations ====================

func (s *EmailService) GetPendingEmailsByPriority(limit int) ([]models.Email, error) {
	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	return s.emailRepo.GetPendingEmailsByPriority(limit)
}

// ==================== Cleanup Operations ====================

func (s *EmailService) DeleteEmail(id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid email ID")
	}

	return s.emailRepo.DeleteEmail(id)
}

func (s *EmailService) DeleteOldEmails(daysOld int) (int64, error) {
	if daysOld <= 0 {
		daysOld = 30
	}

	return s.emailRepo.DeleteOldEmails(daysOld)
}
