package api

import (
	"email-service/internal/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up all API endpoints
func RegisterRoutes(
	router *gin.Engine,
	emailHandler *handlers.EmailHandler,
	templateHandler *handlers.TemplateHandler,
) {
	// ==================== Health Check ====================
	// router.GET("/health", emailHandler.HealthCheck)

	// ==================== API v1 ====================
	v1 := router.Group("/api/v1")
	// v1.Use(middleware.APIAuthMiddleware()) // Uncomment when auth is ready
	{
		// ==================== Email Routes ====================
		emails := v1.Group("/emails")
		{
			// Send single email
			emails.POST("", emailHandler.SendEmail)
			// emails.GET("/:id/recipients", emailHandler.GetEmailWithRecipients)
			// Send batch emails
			// emails.POST("/batch", emailHandler.SendBatchEmails)

			// Get all emails (paginated)
			emails.GET("", emailHandler.GetAllEmails)

			// Get email by ID
			emails.GET("/:id", emailHandler.GetEmail)

			// Cancel email
			emails.DELETE("/:id", emailHandler.CancelEmail)

			// Retry failed email
			emails.POST("/:id/retry", emailHandler.RetryEmail)

			// Get email statistics (commented out - implement when ready)
			// emails.GET("/stats", emailHandler.GetEmailStats)
		}

		// ==================== Template Routes ====================
		templates := v1.Group("/templates")
		{
			// Create template
			templates.POST("", templateHandler.CreateTemplate)

			// Get all templates (paginated)
			templates.GET("", templateHandler.GetAllTemplates)

			// Get template by name (MUST come before /:id to avoid conflicts)
			templates.GET("/name/:name", templateHandler.GetTemplateByName)

			// Get template by ID
			templates.GET("/:id", templateHandler.GetTemplate)

			// Update template
			templates.PUT("/:id", templateHandler.UpdateTemplate)

			// Delete template (if you implement it later)
			// templates.DELETE("/:id", templateHandler.DeleteTemplate)

			// Preview template with variables
			templates.POST("/:id/preview", templateHandler.PreviewTemplate)
		}
	}
}
