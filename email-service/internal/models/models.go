package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// EmailStatus represents the state of an email or recipient
type EmailStatus string

const (
	StatusPending    EmailStatus = "PENDING"
	StatusProcessing EmailStatus = "PROCESSING"
	StatusSent       EmailStatus = "SENT"
	StatusFailed     EmailStatus = "FAILED"
	StatusCancelled  EmailStatus = "CANCELLED"
)

// EmailPriority determines queue order
type EmailPriority string

const (
	PriorityLow    EmailPriority = "LOW"
	PriorityNormal EmailPriority = "NORMAL"
	PriorityHigh   EmailPriority = "HIGH"
	PriorityUrgent EmailPriority = "URGENT"
)

// TemplateStatus determines template availability
type TemplateStatus string

const (
	TemplateStatusActive   TemplateStatus = "ACTIVE"
	TemplateStatusInactive TemplateStatus = "INACTIVE"
)

// Template represents an email template
type Template struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	Name      string         `gorm:"uniqueIndex;not null;column:name" json:"name"`
	Title     string         `gorm:"not null;column:title" json:"title"`
	HtmlBody  string         `gorm:"type:text;not null;column:html_body" json:"html_body"`
	Variables datatypes.JSON `gorm:"type:jsonb;default:'{}';column:variables" json:"variables"`
	Status    TemplateStatus `gorm:"default:'ACTIVE';index;column:status" json:"status"`

	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Email struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	TemplateID uuid.UUID `gorm:"type:uuid;index;column:template_id" json:"template_id"`

	Subject    string `gorm:"type:text;not null;column:subject" json:"subject"`
	Body       string `gorm:"type:text;not null;column:body" json:"body"`
	CustomText string `gorm:"type:text;column:custom_text" json:"custom_text"`

	Status   EmailStatus   `gorm:"default:'PENDING';index;column:status" json:"status"`
	Priority EmailPriority `gorm:"default:'NORMAL';index;column:priority" json:"priority"`

	RetryCount   int    `gorm:"default:0;column:retry_count" json:"retry_count"`
	MaxRetries   int    `gorm:"default:3;column:max_retries" json:"max_retries"`
	ErrorMessage string `gorm:"type:text;column:error_message" json:"error_message"`

	ScheduledAt *time.Time `gorm:"column:scheduled_at" json:"scheduled_at"`
	SentAt      *time.Time `gorm:"column:sent_at" json:"sent_at"`

	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	EmailRecipients []EmailRecipient `gorm:"foreignKey:EmailID;constraint:OnDelete:CASCADE" json:"email_recipients,omitempty"`
}

// EmailRecipient represents a single recipient of an email
type EmailRecipient struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	EmailID uuid.UUID `gorm:"type:uuid;index;not null;column:email_id" json:"email_id"`

	RecipientEmail string `gorm:"type:varchar(255);not null;index;column:recipient_email" json:"recipient_email"`

	Status       EmailStatus `gorm:"default:'PENDING';index;column:status" json:"status"`
	RetryCount   int         `gorm:"default:0;column:retry_count" json:"retry_count"`
	ErrorMessage string      `gorm:"type:text;column:error_message" json:"error_message"`
	SentAt       *time.Time  `gorm:"column:sent_at" json:"sent_at"`

	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Template) TableName() string {
	return "templates"
}

func (Email) TableName() string {
	return "emails"
}

func (EmailRecipient) TableName() string {
	return "email_recipients"
}

//
// ==================== HOOKS ====================
//

func (t *Template) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

func (e *Email) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

func (r *EmailRecipient) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
func (e *Email) GetRecipientsEmails() ([]string, error) {
	if len(e.EmailRecipients) == 0 {
		return []string{}, nil
	}

	recipients := make([]string, len(e.EmailRecipients))
	for i, recipient := range e.EmailRecipients {
		recipients[i] = recipient.RecipientEmail
	}

	return recipients, nil
}
