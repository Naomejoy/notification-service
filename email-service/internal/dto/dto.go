package dto

import (
	"time"

	"email-service/internal/models"
	"email-service/internal/utils"

	"github.com/google/uuid"
)

// ==================== Request DTOs ====================

// SendEmailRequest - Request body for sending an email
type SendEmailRequest struct {
	TemplateID  uuid.UUID              `json:"template_id"`
	Variables   map[string]interface{} `json:"variables"`
	Recipients  []string               `json:"recipients"`
	Subject     string                 `json:"subject"`
	CustomText  string                 `json:"custom_text"`
	Priority    string                 `json:"priority" binding:"omitempty,oneof=LOW NORMAL HIGH URGENT"`
	ScheduledAt *time.Time             `json:"scheduled_at"`
	Emails      []SendEmailRequest     `json:"emails,omitempty"`
}

// CreateTemplateRequest
type CreateTemplateRequest struct {
	Name      string                 `json:"name" binding:"required"`
	Title     string                 `json:"title" binding:"required"`
	HtmlBody  string                 `json:"html_body" binding:"required"`
	Variables map[string]interface{} `json:"variables"`
	Status    string                 `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

// UpdateTemplateRequest -
type UpdateTemplateRequest struct {
	Title     string                 `json:"title"`
	HtmlBody  string                 `json:"html_body"`
	Variables map[string]interface{} `json:"variables"`
	Status    string                 `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

// ==================== Recipient DTOs ====================

// - Detailed recipient information
type RecipientDetailDTO struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	Status       string     `json:"status"`
	RetryCount   int        `json:"retry_count"`
	ErrorMessage string     `json:"error_message,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// - Summary counts for recipients
type RecipientSummary struct {
	TotalRecipients int `json:"total_recipients"`
	SentCount       int `json:"sent_count"`
	FailedCount     int `json:"failed_count"`
	PendingCount    int `json:"pending_count"`
	ProcessingCount int `json:"processing_count"`
}

// ==================== Response DTOs ====================

// Response body for email create operations
type EmailResponse struct {
	ID              uuid.UUID `json:"id"`
	Status          string    `json:"status"`
	Priority        string    `json:"priority"`
	RecipientsCount int       `json:"recipients_count"`
	Message         string    `json:"message"`
	CreatedAt       time.Time `json:"created_at"`
}

// Response body for template operations
type TemplateResponse struct {
	ID        uuid.UUID              `json:"id"`
	Name      string                 `json:"name"`
	Title     string                 `json:"title"`
	HtmlBody  string                 `json:"html_body,omitempty"`
	Variables map[string]interface{} `json:"variables,omitempty"`
	Status    string                 `json:"status"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// GetEmailResponse - Response body for getting email details (UPDATED)
type GetEmailResponse struct {
	ID           uuid.UUID  `json:"id"`
	TemplateID   uuid.UUID  `json:"template_id"`
	Subject      string     `json:"subject"`
	Body         string     `json:"body"`
	CustomText   string     `json:"custom_text,omitempty"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	RetryCount   int        `json:"retry_count"`
	MaxRetries   int        `json:"max_retries"`
	ErrorMessage string     `json:"error_message,omitempty"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	//NEW: Recipient details
	Recipients       []string             `json:"recipients"`        // Simple email list
	RecipientDetails []RecipientDetailDTO `json:"recipient_details"` // Detailed info per recipient
	Summary          RecipientSummary     `json:"summary"`           // Counts

	Template *TemplateResponse `json:"template,omitempty"`
}

// EmailListItem - Single email item in list response (UPDATED)
type EmailListItem struct {
	ID           uuid.UUID  `json:"id"`
	TemplateID   uuid.UUID  `json:"template_id"`
	Subject      string     `json:"subject"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	RetryCount   int        `json:"retry_count"`
	ErrorMessage string     `json:"error_message,omitempty"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	//  NEW: Recipient summary
	Summary RecipientSummary `json:"summary"`
}

// ==================== List Response DTOs ====================

// EmailListResponse - Paginated list of emails
type EmailListResponse struct {
	Data       []EmailListItem        `json:"data"`
	Pagination utils.PaginationParams `json:"pagination"`
}

// TemplateListResponse - Paginated list of templates
type TemplateListResponse struct {
	Data       []TemplateResponse     `json:"data"`
	Pagination utils.PaginationParams `json:"pagination"`
}

// ListQueryParams - Query parameters for filtering, sorting, and pagination
type ListQueryParams struct {
	Status    string `form:"status"`
	Priority  string `form:"priority"`
	Search    string `form:"search"`
	Page      int    `form:"page" binding:"omitempty,min=1"`
	PageSize  int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// ErrorResponse - Standard error response
type ErrorResponse struct {
	Error      string    `json:"error"`
	Message    string    `json:"message"`
	StatusCode int       `json:"status_code"`
	Timestamp  time.Time `json:"timestamp"`
}

// ==================== Success Response ====================

// SuccessResponse - Standard success response
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ==================== Batch Operations ====================

// SendBatchEmailRequest - Request for sending multiple emails
type SendBatchEmailRequest struct {
	Emails []SendEmailRequest `json:"emails" binding:"required,min=1,max=100"`
}

// BatchEmailResponse - Response for batch operations
type BatchEmailResponse struct {
	TotalCount   int               `json:"total_count"`
	SuccessCount int               `json:"success_count"`
	FailureCount int               `json:"failure_count"`
	Emails       []EmailResponse   `json:"emails"`
	Errors       []BatchEmailError `json:"errors,omitempty"`
}

// BatchEmailError - Error for a single email in batch operation
type BatchEmailError struct {
	Index   int    `json:"index"`
	Email   string `json:"email"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ==================== Statistics ====================

// EmailStatistics - Email statistics
type EmailStatistics struct {
	Total       int64                          `json:"total"`
	ByStatus    map[models.EmailStatus]int64   `json:"by_status"`
	ByPriority  map[models.EmailPriority]int64 `json:"by_priority"`
	LastHour    int64                          `json:"last_hour"`
	LastDay     int64                          `json:"last_day"`
	FailureRate float64                        `json:"failure_rate"`
}

// TemplateStatistics - Template statistics
type TemplateStatistics struct {
	Total    int64                `json:"total"`
	Active   int64                `json:"active"`
	Inactive int64                `json:"inactive"`
	MostUsed []TemplateUsageStats `json:"most_used,omitempty"`
}

// TemplateUsageStats - Template usage statistics
type TemplateUsageStats struct {
	TemplateID   uuid.UUID `json:"template_id"`
	TemplateName string    `json:"template_name"`
	UsageCount   int64     `json:"usage_count"`
}
