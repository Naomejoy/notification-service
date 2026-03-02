package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"email-service/internal/dto"
	"email-service/internal/models"
	"email-service/internal/service"
	"email-service/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EmailHandler struct {
	emailService            service.EmailServiceInterface
	templateService         service.TemplateServiceInterface
	templateRendererService service.TemplateRendererServiceInterface
	kafkaProducer           KafkaProducerInterface
	startTime               time.Time
}

type KafkaProducerInterface interface {
	PublishEmail(email *models.Email) error
}

func NewEmailHandler(
	emailService service.EmailServiceInterface,
	templateService service.TemplateServiceInterface,
	templateRendererService service.TemplateRendererServiceInterface,
	kafkaProducer KafkaProducerInterface,
) *EmailHandler {
	return &EmailHandler{
		emailService:            emailService,
		templateService:         templateService,
		templateRendererService: templateRendererService,
		kafkaProducer:           kafkaProducer,
		startTime:               time.Now(),
	}
}

// ==================== Helper Functions ====================

func buildRecipientSummary(recipients []models.EmailRecipient) dto.RecipientSummary {
	summary := dto.RecipientSummary{
		TotalRecipients: len(recipients),
	}

	for _, r := range recipients {
		switch r.Status {
		case models.StatusSent:
			summary.SentCount++
		case models.StatusFailed:
			summary.FailedCount++
		case models.StatusPending:
			summary.PendingCount++
		case models.StatusProcessing:
			summary.ProcessingCount++
		}
	}

	return summary
}

func buildRecipientDetails(recipients []models.EmailRecipient) []dto.RecipientDetailDTO {
	details := make([]dto.RecipientDetailDTO, len(recipients))

	for i, r := range recipients {
		details[i] = dto.RecipientDetailDTO{
			ID:           r.ID,
			Email:        r.RecipientEmail,
			Status:       string(r.Status),
			RetryCount:   r.RetryCount,
			ErrorMessage: r.ErrorMessage,
			SentAt:       r.SentAt,
			CreatedAt:    r.CreatedAt,
			UpdatedAt:    r.UpdatedAt,
		}
	}

	return details
}

// ==================== UNIFIED Send Email Endpoint ====================

// SendEmail godoc
// @Summary      Send email - Single or Batch
// @Description  Unified endpoint that handles both single and batch email operations with smart detection
// @Description
// @Description  **Single Email:** Include template_id, recipients, and variables. Returns single EmailResponse.
// @Description  **Batch Email:** Include "emails" array with multiple email objects. Each can have different template and recipients. Returns BatchEmailResponse.
// @Description
// @Description  **Smart Detection:** Automatically detects operation type based on request structure.
// @Description  - If "emails" array present → Batch mode
// @Description  - Otherwise → Single mode
// @Description
// @Description  **Single Email Example:**
// @Description  ```json
// @Description  {
// @Description    "template_id": "e91d6bcd-765f-43a1-ba6e-792b71d3b394",
// @Description    "recipients": ["user@example.com"],
// @Description    "subject": "Welcome",
// @Description    "priority": "HIGH",
// @Description    "variables": {
// @Description      "Name": "John",
// @Description      "Email": "john@example.com",
// @Description      "Date": "2026-02-27",
// @Description      "ActivationLink": "https://example.com/activate"
// @Description    }
// @Description  }
// @Description  ```
// @Description
// @Description  **Batch Email Example:**
// @Description  ```json
// @Description  {
// @Description    "emails": [
// @Description      {
// @Description        "template_id": "e91d6bcd-765f-43a1-ba6e-792b71d3b394",
// @Description        "recipients": ["alice@example.com"],
// @Description        "subject": "Welcome Alice",
// @Description        "variables": {"Name": "Alice", ...}
// @Description      },
// @Description      {
// @Description        "template_id": "e91d6bcd-765f-43a1-ba6e-792b71d3b394",
// @Description        "recipients": ["bob@example.com"],
// @Description        "subject": "Welcome Bob",
// @Description        "variables": {"Name": "Bob", ...}
// @Description      }
// @Description    ]
// @Description  }
// @Description  ```
// @Tags         Emails
// @Accept       json
// @Produce      json
// @Param        request body dto.SendEmailRequest true "Single or batch email request"
// @Success      202 {object} dto.EmailResponse "Single email queued successfully"
// @Success      202 {object} dto.BatchEmailResponse "Batch emails processed successfully"
// @Failure      400 {object} dto.ErrorResponse "Invalid request format or missing recipients"
// @Failure      404 {object} dto.ErrorResponse "Template not found or inactive"
// @Failure      500 {object} dto.ErrorResponse "Internal server error"
// @Router       /api/v1/emails [post]
func (h *EmailHandler) SendEmail(c *gin.Context) {
	var req dto.SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	// ✅ Smart detection: Check if it's batch request (has "emails" array)
	if len(req.Emails) > 0 {
		h.sendBatchEmails(c, req.Emails)
		return
	}

	// ✅ Otherwise send single email
	h.sendSingleEmail(c, req)
}

func (h *EmailHandler) sendSingleEmail(c *gin.Context, req dto.SendEmailRequest) {
	// Validate recipients
	if len(req.Recipients) == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    "Recipients cannot be empty",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	// Fetch template
	template, err := h.templateService.GetTemplateByID(req.TemplateID)
	if err != nil {
		log.Printf("❌ Failed to fetch template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "template_error",
			Message:    "Failed to fetch template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	if template == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Template not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  time.Now(),
		})
		return
	}

	if template.Status != models.TemplateStatusActive {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "template_inactive",
			Message:    "Template is not active",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	// Prepare variables
	variables := req.Variables
	if variables == nil {
		variables = make(map[string]interface{})
	}
	if req.CustomText != "" {
		variables["CustomText"] = req.CustomText
	}

	// Render template
	htmlBody, renderErr := h.templateRendererService.RenderTemplate(template, variables)
	if renderErr != nil {
		log.Printf("❌ Failed to render template: %v", renderErr)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "render_error",
			Message:    renderErr.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	// Determine subject
	subject := req.Subject
	if subject == "" {
		subject = template.Title
	}

	// Set priority
	priority := models.EmailPriority(req.Priority)
	if priority == "" {
		priority = models.PriorityNormal
	}

	// Create email
	email := &models.Email{
		ID:          uuid.New(),
		TemplateID:  req.TemplateID,
		Subject:     subject,
		Body:        htmlBody,
		CustomText:  req.CustomText,
		Status:      models.StatusPending,
		Priority:    priority,
		ScheduledAt: req.ScheduledAt,
	}

	// Save to database with recipients
	if err := h.emailService.CreateEmailWithRecipients(email, req.Recipients); err != nil {
		log.Printf("❌ Failed to create email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to create email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	// Publish to Kafka
	if err := h.kafkaProducer.PublishEmail(email); err != nil {
		log.Printf("⚠️ Failed to publish to Kafka: %v", err)
	}

	// ✅ Return single email response
	c.JSON(http.StatusAccepted, dto.EmailResponse{
		ID:              email.ID,
		Status:          string(email.Status),
		Priority:        string(email.Priority),
		RecipientsCount: len(req.Recipients),
		Message:         "Email queued for sending",
		CreatedAt:       email.CreatedAt,
	})

	log.Printf("✅ Email %s queued (priority: %s, recipients: %d)", email.ID, email.Priority, len(req.Recipients))
}

func (h *EmailHandler) sendBatchEmails(c *gin.Context, emailRequests []dto.SendEmailRequest) {
	var (
		successCount int
		failureCount int
		responses    []dto.EmailResponse
		errors       []dto.BatchEmailError
	)

	// Process each email in batch
	for index, emailReq := range emailRequests {
		email, err := h.processSingleEmail(emailReq)
		if err != nil {
			failureCount++
			recipient := ""
			if len(emailReq.Recipients) > 0 {
				recipient = emailReq.Recipients[0]
			}
			errors = append(errors, dto.BatchEmailError{
				Index:   index,
				Email:   recipient,
				Error:   "processing_error",
				Message: err.Error(),
			})
			continue
		}

		successCount++
		responses = append(responses, dto.EmailResponse{
			ID:              email.ID,
			Status:          string(email.Status),
			Priority:        string(email.Priority),
			RecipientsCount: len(emailReq.Recipients),
			Message:         "Email queued",
			CreatedAt:       email.CreatedAt,
		})
	}

	// ✅ Return batch response
	c.JSON(http.StatusAccepted, dto.BatchEmailResponse{
		TotalCount:   len(emailRequests),
		SuccessCount: successCount,
		FailureCount: failureCount,
		Emails:       responses,
		Errors:       errors,
	})

	log.Printf("✅ Batch complete: %d success, %d failed", successCount, failureCount)
}

func (h *EmailHandler) processSingleEmail(req dto.SendEmailRequest) (*models.Email, error) {
	template, err := h.templateService.GetTemplateByID(req.TemplateID)
	if err != nil {
		return nil, err
	}
	if template == nil {
		return nil, fmt.Errorf("template not found")
	}
	if template.Status != models.TemplateStatusActive {
		return nil, fmt.Errorf("template is not active")
	}

	variables := req.Variables
	if variables == nil {
		variables = make(map[string]interface{})
	}
	if req.CustomText != "" {
		variables["CustomText"] = req.CustomText
	}

	htmlBody, err := h.templateRendererService.RenderTemplate(template, variables)
	if err != nil {
		return nil, err
	}

	subject := req.Subject
	if subject == "" {
		subject = template.Title
	}

	priority := models.EmailPriority(req.Priority)
	if priority == "" {
		priority = models.PriorityNormal
	}

	email := &models.Email{
		ID:          uuid.New(),
		TemplateID:  req.TemplateID,
		Subject:     subject,
		Body:        htmlBody,
		CustomText:  req.CustomText,
		Status:      models.StatusPending,
		Priority:    priority,
		ScheduledAt: req.ScheduledAt,
	}

	if err := h.emailService.CreateEmailWithRecipients(email, req.Recipients); err != nil {
		return nil, err
	}

	h.kafkaProducer.PublishEmail(email)

	return email, nil
}

// ==================== Get All Emails ====================

// GetAllEmails godoc
// @Summary      List all emails with pagination and filtering
// @Description  Retrieve a paginated list of all emails with advanced filtering and search capabilities
// @Description
// @Description  **Pagination Parameters:**
// @Description  - page: Page number (default: 1, min: 1)
// @Description  - page_size: Items per page (default: 10, max: 100)
// @Description
// @Description  - priority: Filter by priority (LOW, NORMAL, HIGH, URGENT)
// @Description  - search: Search in email subject line
// @Description
// @Description
// @Description  **Example Queries:**
// @Description  - /emails?page=1&page_size=20
// @Description  - /emails?page=1&page_size=10&status=FAILED
// @Description  - /emails?page=1&page_size=10&priority=URGENT
// @Description  - /emails?page=1&page_size=10&search=Welcome
// @Description  - /emails?page=1&page_size=10&status=PENDING&priority=HIGH
// @Tags         Emails
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number (default: 1)"
// @Param        page_size query int false "Items per page (default: 10, max: 100)"
// @Param        status query string false "Filter by status: PENDING, SENT, FAILED, PROCESSING, CANCELLED"
// @Param        priority query string false "Filter by priority: LOW, NORMAL, HIGH, URGENT"
// @Param        search query string false "Search in email subject"
// @Success      200 {object} dto.EmailListResponse "Email list with pagination info"
// @Failure      500 {object} dto.ErrorResponse "Internal server error"
// @Router       /api/v1/emails [get]
func (h *EmailHandler) GetAllEmails(c *gin.Context) {
	pagination := utils.GetPaginationParams(c)

	filters := utils.FilterParams{
		Status:   c.Query("status"),
		Priority: c.Query("priority"),
		Search:   c.Query("search"),
	}

	emails, total, err := h.emailService.ListEmails(pagination, filters)
	if err != nil {
		log.Printf("❌ Failed to list emails: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch emails",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	pagination.Total = total
	pagination.Pages = utils.CalculatePages(total, pagination.PageSize)

	// ✅ Convert to EmailListItem with recipient summary
	var emailItems []dto.EmailListItem
	for _, email := range emails {
		emailItems = append(emailItems, dto.EmailListItem{
			ID:           email.ID,
			TemplateID:   email.TemplateID,
			Subject:      email.Subject,
			Status:       string(email.Status),
			Priority:     string(email.Priority),
			RetryCount:   email.RetryCount,
			ErrorMessage: email.ErrorMessage,
			ScheduledAt:  email.ScheduledAt,
			SentAt:       email.SentAt,
			CreatedAt:    email.CreatedAt,
			UpdatedAt:    email.UpdatedAt,
			Summary:      buildRecipientSummary(email.EmailRecipients),
		})
	}

	c.JSON(http.StatusOK, dto.EmailListResponse{
		Data:       emailItems,
		Pagination: pagination,
	})
}

// ==================== Get Email by ID ====================

// GetEmail godoc
// @Summary      Get detailed email information
// @Description  Retrieve complete information about a specific email including:
// @Description  - Full email details and body
// @Description  - All recipients with their individual statuses
// @Description  - Per-recipient error messages
// @Description  - Recipient summary (sent, failed, pending, processing counts)
// @Description  - Associated template information
// @Description  - Retry count and error history
// @Description
// @Description  **Recipient Details Include:**
// @Description  - Recipient email address
// @Description  - Delivery status (SENT, FAILED, PENDING, PROCESSING)
// @Description  - When email was sent (if successful)
// @Description  - Error message (if failed)
// @Description  - Retry count for that recipient
// @Description
// @Description  **Use Case:** See which specific recipients failed and why
// @Tags         Emails
// @Accept       json
// @Produce      json
// @Param        id path string true "Email ID (UUID format)"
// @Success      200 {object} dto.GetEmailResponse "Complete email details with recipient breakdown"
// @Failure      400 {object} dto.ErrorResponse "Invalid email ID format"
// @Failure      404 {object} dto.ErrorResponse "Email not found"
// @Failure      500 {object} dto.ErrorResponse "Internal server error"
// @Router       /api/v1/emails/{id} [get]
func (h *EmailHandler) GetEmail(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid email ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	email, err := h.emailService.GetEmailByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	if email == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Email not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  time.Now(),
		})
		return
	}

	// ✅ Get simple recipient email list
	recipientEmails, _ := email.GetRecipientsEmails()

	// ✅ Build detailed recipient info
	recipientDetails := buildRecipientDetails(email.EmailRecipients)

	// ✅ Build recipient summary
	summary := buildRecipientSummary(email.EmailRecipients)

	// Fetch template details
	var templateResponse *dto.TemplateResponse
	if email.TemplateID != uuid.Nil {
		template, _ := h.templateService.GetTemplateByID(email.TemplateID)
		if template != nil {
			templateResponse = &dto.TemplateResponse{
				ID:        template.ID,
				Name:      template.Name,
				Title:     template.Title,
				Status:    string(template.Status),
				CreatedAt: template.CreatedAt,
				UpdatedAt: template.UpdatedAt,
			}
		}
	}

	// ✅ Return full response with recipient details
	c.JSON(http.StatusOK, dto.GetEmailResponse{
		ID:               email.ID,
		TemplateID:       email.TemplateID,
		Subject:          email.Subject,
		Body:             email.Body,
		CustomText:       email.CustomText,
		Status:           string(email.Status),
		Priority:         string(email.Priority),
		RetryCount:       email.RetryCount,
		MaxRetries:       email.MaxRetries,
		ErrorMessage:     email.ErrorMessage,
		ScheduledAt:      email.ScheduledAt,
		SentAt:           email.SentAt,
		CreatedAt:        email.CreatedAt,
		UpdatedAt:        email.UpdatedAt,
		Recipients:       recipientEmails,
		RecipientDetails: recipientDetails,
		Summary:          summary,
		Template:         templateResponse,
	})
}

// ==================== Cancel Email ====================

// CancelEmail godoc
// @Summary      Cancel a pending email
// @Description  Cancel an email that is in PENDING status and has not been sent yet
// @Description
// @Description  **Restrictions:**
// @Description  - Only emails with status PENDING can be cancelled
// @Description  - Cannot cancel emails that are SENT, FAILED, PROCESSING, or CANCELLED
// @Description  - All associated recipients will be marked as CANCELLED
// @Description
// @Description  **When to use:**
// @Description  - User wants to cancel a queued email before it's sent
// @Description
// @Description  **Note:** Once cancelled, an email cannot be retried
// @Tags         Emails
// @Accept       json
// @Produce      json
// @Param        id path string true "Email ID (UUID format)"
// @Success      200 {object} dto.SuccessResponse "Email successfully cancelled"
// @Failure      400 {object} dto.ErrorResponse "Email not in PENDING status or invalid ID format"
// @Failure      404 {object} dto.ErrorResponse "Email not found"
// @Failure      500 {object} dto.ErrorResponse "Internal server error"
// @Router       /api/v1/emails/{id} [delete]
func (h *EmailHandler) CancelEmail(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid email ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	email, err := h.emailService.GetEmailByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	if email == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Email not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  time.Now(),
		})
		return
	}

	if email.Status != models.StatusPending {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_status",
			Message:    "Only pending emails can be cancelled",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	if err := h.emailService.CancelEmail(id); err != nil {
		log.Printf("❌ Failed to cancel email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to cancel email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Email cancelled successfully",
	})

	log.Printf("✅ Email %s cancelled", id)
}

// ==================== Retry Email ====================

// RetryEmail godoc
// @Summary      Retry a failed email
// @Description  Retry sending a failed email by resetting it to PENDING status
// @Description
// @Description  **How it works:**
// @Description  - Resets email status to PENDING
// @Description  - Resets all FAILED recipients to PENDING
// @Description  - Republishes email to message queue
// @Description  - Workers will pick up and retry sending
// @Description
// @Description  **Restrictions:**
// @Description  - Only emails with status FAILED can be retried
// @Description  - Cannot retry PENDING, SENT, PROCESSING, or CANCELLED emails
// @Description
// @Description  **Per-Recipient Retry:**
// @Description  - Only recipients that failed will be retried
// @Description  - Successfully sent recipients are NOT retried
// @Description  - Failed recipients are reset to PENDING status
// @Description
// @Description  **When to use:**
// @Description  - Network temporarily failed, now recovered
// @Description  - Recipient email server was temporarily down
// @Description  - After fixing recipient email address issues
// @Description  - When retry count hasn't reached max_retries
// @Description
// @Description  **Example Response:** Email with 3 recipients where 2 failed
// @Description  - Before: Email status=FAILED, 1 recipient SENT, 2 FAILED
// @Description  - After /retry: Email status=PENDING, 1 SENT, 2 PENDING (ready for retry)
// @Tags         Emails
// @Accept       json
// @Produce      json
// @Param        id path string true "Email ID (UUID format)"
// @Success      200 {object} dto.SuccessResponse "Email successfully queued for retry"
// @Failure      400 {object} dto.ErrorResponse "Email not in FAILED status or invalid ID format"
// @Failure      404 {object} dto.ErrorResponse "Email not found"
// @Failure      500 {object} dto.ErrorResponse "Internal server error"
// @Router       /api/v1/emails/{id}/retry [post]
func (h *EmailHandler) RetryEmail(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid email ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	email, err := h.emailService.GetEmailByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	if email == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Email not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  time.Now(),
		})
		return
	}

	if email.Status != models.StatusFailed {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_status",
			Message:    "Only failed emails can be retried",
			StatusCode: http.StatusBadRequest,
			Timestamp:  time.Now(),
		})
		return
	}

	// ✅ This now resets failed recipients to pending
	if err := h.emailService.RetryEmail(id); err != nil {
		log.Printf("❌ Failed to retry email: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to retry email",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  time.Now(),
		})
		return
	}

	// Re-publish to Kafka
	email.Status = models.StatusPending
	if err := h.kafkaProducer.PublishEmail(email); err != nil {
		log.Printf("⚠️ Failed to publish to Kafka: %v", err)
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Email queued for retry",
	})

	log.Printf("✅ Email %s queued for retry", id)
}
