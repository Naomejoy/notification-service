package repository

import (
	"errors"
	"log" // ✅ ADDED: for logging
	"time"

	"email-service/internal/models"
	"email-service/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EmailRepository struct {
	db *gorm.DB
}

func NewEmailRepository(db *gorm.DB) *EmailRepository {
	return &EmailRepository{db: db}
}

//////////////////// CREATE OPERATIONS /////////////////////

// CreateWithRecipients creates email + recipients in one transaction
func (r *EmailRepository) CreateWithRecipients(
	email *models.Email,
	recipients []string,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if email.ID == uuid.Nil {
			email.ID = uuid.New()
		}

		// 1️⃣ Create email
		if err := tx.Create(email).Error; err != nil {
			return err
		}

		// 2️⃣ Create recipients
		var recipientModels []models.EmailRecipient
		for _, rcp := range recipients {
			recipientModels = append(recipientModels, models.EmailRecipient{
				ID:             uuid.New(),
				EmailID:        email.ID,
				RecipientEmail: rcp,
				Status:         models.StatusPending,
			})
		}

		if len(recipientModels) > 0 {
			if err := tx.Create(&recipientModels).Error; err != nil {
				return err
			}
			// ✅ ADDED: Attach created recipients to email struct
			email.EmailRecipients = recipientModels
		}

		return nil
	})
}

//////////////////// READ OPERATIONS ///////////////////////

// GetByID returns email WITH recipients
func (r *EmailRepository) GetByID(id uuid.UUID) (*models.Email, error) {
	var email models.Email

	err := r.db.
		Preload("EmailRecipients"). // ✅ SAME - using EmailRecipients
		First(&email, "id = ?", id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &email, err
}

// List emails with pagination
func (r *EmailRepository) List(
	pagination utils.PaginationParams,
	filters utils.FilterParams,
) ([]models.Email, int64, error) {
	var emails []models.Email
	var total int64

	query := r.db.Model(&models.Email{})

	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}

	if filters.Priority != "" {
		query = query.Where("priority = ?", filters.Priority)
	}

	if filters.Search != "" {
		query = query.Where("subject ILIKE ?", "%"+filters.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pagination.Page - 1) * pagination.PageSize

	err := query.
		Preload("EmailRecipients"). // ✅ SAME - using EmailRecipients
		Order("created_at DESC").
		Offset(offset).
		Limit(pagination.PageSize).
		Find(&emails).Error

	return emails, total, err
}

//////////////////// EMAIL STATUS //////////////////////////

func (r *EmailRepository) MarkEmailAsProcessing(id uuid.UUID) error {
	return r.UpdateEmailStatus(id, models.StatusProcessing)
}

func (r *EmailRepository) MarkEmailAsSent(id uuid.UUID) error {
	now := time.Now()

	return r.db.Model(&models.Email{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  models.StatusSent,
			"sent_at": now,
		}).Error
}

func (r *EmailRepository) MarkEmailAsFailed(id uuid.UUID, errMsg string) error {
	return r.db.Model(&models.Email{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        models.StatusFailed,
			"error_message": errMsg,
			"retry_count":   gorm.Expr("retry_count + 1"),
		}).Error
}

func (r *EmailRepository) UpdateEmailStatus(id uuid.UUID, status models.EmailStatus) error {
	result := r.db.Model(&models.Email{}).
		Where("id = ?", id).
		Update("status", status)

	if result.RowsAffected == 0 {
		return errors.New("email not found")
	}

	return result.Error
}

// MarkRecipientAsSent updates a single recipient
func (r *EmailRepository) MarkRecipientAsSent(recipientID uuid.UUID) error {
	now := time.Now()

	return r.db.Model(&models.EmailRecipient{}).
		Where("id = ?", recipientID).
		Updates(map[string]interface{}{
			"status":  models.StatusSent,
			"sent_at": now,
		}).Error
}

// MarkRecipientAsFailed updates a single recipient

func (r *EmailRepository) MarkRecipientAsFailed(recipientID uuid.UUID, errMsg string) error {
	return r.db.Model(&models.EmailRecipient{}).
		Where("id = ?", recipientID).
		Updates(map[string]interface{}{
			"status":        models.StatusFailed,
			"error_message": errMsg,
			"retry_count":   gorm.Expr("retry_count + 1"), // ✅ ADDED
		}).Error
}

// GetPendingRecipientsByEmail fetches recipients not yet sent
// ✅ CHANGED: Added Order clause
func (r *EmailRepository) GetPendingRecipientsByEmail(emailID uuid.UUID) ([]models.EmailRecipient, error) {
	var recipients []models.EmailRecipient

	err := r.db.
		Where("email_id = ? AND status = ?", emailID, models.StatusPending).
		Order("created_at ASC"). // ✅ ADDED
		Find(&recipients).Error

	return recipients, err
}

// ✅ NEW METHOD: ResetFailedRecipientsForRetry
func (r *EmailRepository) ResetFailedRecipientsForRetry(emailID uuid.UUID) error {
	result := r.db.Model(&models.EmailRecipient{}).
		Where("email_id = ? AND status = ?", emailID, models.StatusFailed).
		Updates(map[string]interface{}{
			"status":        models.StatusPending,
			"error_message": "",
			"retry_count":   0,
		})

	if result.Error != nil {
		return result.Error
	}

	log.Printf("✅ Reset %d failed recipients for email %s", result.RowsAffected, emailID)

	return nil
}

////////////////////////////////////////////////////////////
//////////////////// BATCH OPERATIONS //////////////////////
////////////////////////////////////////////////////////////

// GetPendingEmailsByPriority for worker

func (r *EmailRepository) GetPendingEmailsByPriority(limit int) ([]models.Email, error) {
	var emails []models.Email

	err := r.db.
		Preload("EmailRecipients", "status = ?", models.StatusPending). // ✅ CHANGED: Filter pending only
		Where("status = ?", models.StatusPending).
		Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now()).
		Order(`
			CASE priority
				WHEN 'URGENT' THEN 1
				WHEN 'HIGH' THEN 2
				WHEN 'NORMAL' THEN 3
				WHEN 'LOW' THEN 4
			END
		`).
		Order("created_at ASC").
		Limit(limit).
		Find(&emails).Error

	return emails, err
}

// DeleteEmail deletes email + recipients (if FK cascade enabled)
func (r *EmailRepository) DeleteEmail(id uuid.UUID) error {
	return r.db.Delete(&models.Email{}, "id = ?", id).Error
}

// DeleteOldEmails removes old sent/cancelled emails
func (r *EmailRepository) DeleteOldEmails(daysOld int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -daysOld)

	result := r.db.
		Where("created_at < ? AND status IN ?", cutoff,
			[]models.EmailStatus{
				models.StatusSent,
				models.StatusCancelled,
			},
		).
		Delete(&models.Email{})

	return result.RowsAffected, result.Error
}
