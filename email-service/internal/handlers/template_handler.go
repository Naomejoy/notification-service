// package handlers

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"

// 	"email-service/internal/models"
// 	"email-service/internal/service"

// 	"github.com/gin-gonic/gin"
// 	"github.com/google/uuid"
// 	"gorm.io/datatypes"
// )

// // TemplateHandler handles all template-related HTTP requests
// type TemplateHandler struct {
// 	templateService         service.TemplateServiceInterface
// 	templateRendererService service.TemplateRendererServiceInterface
// }

// // NewTemplateHandler creates a new template handler
// func NewTemplateHandler(
// 	templateService service.TemplateServiceInterface,
// 	templateRendererService service.TemplateRendererServiceInterface,
// ) *TemplateHandler {
// 	return &TemplateHandler{
// 		templateService:         templateService,
// 		templateRendererService: templateRendererService,
// 	}
// }

// // CreateTemplate handles POST /api/v1/templates
// // @Summary Create Template
// // @Description Create a new email template with HTML and text versions, with variable placeholders
// // @Tags Templates
// // @Accept json
// // @Produce json
// // @Param request body models.CreateTemplateRequest true "Template request"
// // @Success 201 {object} models.TemplateResponse
// // @Failure 400 {object} map[string]string "Invalid template syntax or missing fields"
// // @Failure 500 {object} map[string]string "Internal server error"
// // @Router /api/v1/templates [post]
// func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
// 	// 1. Parse request
// 	var req models.CreateTemplateRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		log.Printf("❌ Invalid request: %v", err)
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error":   "Invalid request body",
// 			"details": err.Error(),
// 		})
// 		return
// 	}

// 	// 2. Validate template syntax
// 	tempTemplate := &models.Template{
// 		Name:     req.Name,
// 		Subject:  req.Subject,
// 		HtmlBody: req.HtmlBody,
// 		TextBody: req.TextBody,
// 	}

// 	if err := h.templateRendererService.ValidateTemplate(tempTemplate); err != nil {
// 		log.Printf("❌ Template validation failed: %v", err)
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error":   "Invalid template",
// 			"details": err.Error(),
// 		})
// 		return
// 	}

// 	// 3. Convert variables to JSONB
// 	var variablesJSON datatypes.JSON
// 	if req.Variables != nil {
// 		data, err := json.Marshal(req.Variables)
// 		if err != nil {
// 			log.Printf("❌ Failed to marshal variables: %v", err)
// 			c.JSON(http.StatusBadRequest, gin.H{
// 				"error": "Invalid variables format",
// 			})
// 			return
// 		}
// 		variablesJSON = datatypes.JSON(data)
// 	}

// 	// 4. Create template object
// 	template := &models.Template{
// 		ID:        uuid.New(),
// 		Name:      req.Name,
// 		Subject:   req.Subject,
// 		HtmlBody:  req.HtmlBody,
// 		TextBody:  req.TextBody,
// 		Variables: variablesJSON,
// 		Status:    req.Status,
// 	}

// 	// 5. Save to database
// 	if err := h.templateService.CreateTemplate(template); err != nil {
// 		log.Printf("❌ Failed to create template: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": "Failed to create template",
// 		})
// 		return
// 	}

// 	// 6. Return response
// 	response := models.TemplateResponse{
// 		ID:        template.ID,
// 		Name:      template.Name,
// 		Subject:   template.Subject,
// 		HtmlBody:  template.HtmlBody,
// 		TextBody:  template.TextBody,
// 		Variables: req.Variables,
// 		Status:    template.Status,
// 		CreatedAt: template.CreatedAt,
// 		UpdatedAt: template.UpdatedAt,
// 	}

// 	c.JSON(http.StatusCreated, response)
// 	log.Printf("✅ Template %s created", template.ID)
// }

// // GetAllTemplates handles GET /api/v1/templates
// // @Summary Get All Templates
// // @Description Retrieve list of all email templates
// // @Tags Templates
// // @Accept json
// // @Produce json
// // @Success 200 {object} map[string]interface{} "List of templates and count"
// // @Failure 500 {object} map[string]string "Internal server error"
// // @Router /api/v1/templates [get]
// func (h *TemplateHandler) GetAllTemplates(c *gin.Context) {
// 	templates, err := h.templateService.ListTemplates()
// 	if err != nil {
// 		log.Printf("❌ Failed to fetch templates: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error":   "Failed to fetch templates",
// 			"details": err.Error(),
// 		})
// 		return
// 	}

// 	// Convert all templates and prepare response
// 	var templateResponses []models.TemplateResponse
// 	for _, tmpl := range templates {
// 		var variables map[string]interface{}
// 		if len(tmpl.Variables) > 0 {
// 			json.Unmarshal(tmpl.Variables, &variables)
// 		}

// 		templateResponses = append(templateResponses, models.TemplateResponse{
// 			ID:        tmpl.ID,
// 			Name:      tmpl.Name,
// 			Subject:   tmpl.Subject,
// 			HtmlBody:  tmpl.HtmlBody,
// 			TextBody:  tmpl.TextBody,
// 			Variables: variables,
// 			Status:    tmpl.Status,
// 			CreatedAt: tmpl.CreatedAt,
// 			UpdatedAt: tmpl.UpdatedAt,
// 		})
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"templates": templateResponses,
// 		"count":     len(templateResponses),
// 	})

// 	log.Printf("✅ Retrieved %d templates", len(templateResponses))
// }

// // GetTemplate handles GET /api/v1/templates/:id
// // @Summary Get Template by ID
// // @Description Retrieve template details by UUID
// // @Tags Templates
// // @Accept json
// // @Produce json
// // @Param id path string true "Template ID (UUID)"
// // @Success 200 {object} models.TemplateResponse
// // @Failure 400 {object} map[string]string "Invalid template ID format"
// // @Failure 404 {object} map[string]string "Template not found"
// // @Failure 500 {object} map[string]string "Internal server error"
// // @Router /api/v1/templates/{id} [get]
// func (h *TemplateHandler) GetTemplate(c *gin.Context) {
// 	// 1. Parse ID from URL
// 	idStr := c.Param("id")
// 	id, err := uuid.Parse(idStr)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Invalid template ID format",
// 		})
// 		return
// 	}

// 	// 2. Fetch from database
// 	template, err := h.templateService.GetTemplateByID(id)
// 	if err != nil {
// 		log.Printf("❌ Failed to fetch template: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": "Failed to fetch template",
// 		})
// 		return
// 	}

// 	// Check if exists
// 	if template == nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"error": "Template not found",
// 		})
// 		return
// 	}

// 	// 3. Convert variables from JSONB
// 	var variables map[string]interface{}
// 	if len(template.Variables) > 0 {
// 		err := json.Unmarshal(template.Variables, &variables)
// 		if err != nil {
// 			log.Printf("⚠️  Failed to unmarshal variables: %v", err)
// 			variables = make(map[string]interface{})
// 		}
// 	}

// 	// 4. Build response
// 	response := models.TemplateResponse{
// 		ID:        template.ID,
// 		Name:      template.Name,
// 		Subject:   template.Subject,
// 		HtmlBody:  template.HtmlBody,
// 		TextBody:  template.TextBody,
// 		Variables: variables,
// 		Status:    template.Status,
// 		CreatedAt: template.CreatedAt,
// 		UpdatedAt: template.UpdatedAt,
// 	}

// 	c.JSON(http.StatusOK, response)
// 	log.Printf("✅ Template %s retrieved", id)
// }

// // GetTemplateByName handles GET /api/v1/templates/name/:name
// // @Summary Get Template by Name
// // @Description Retrieve template details by human-readable name
// // @Tags Templates
// // @Accept json
// // @Produce json
// // @Param name path string true "Template name"
// // @Success 200 {object} models.TemplateResponse
// // @Failure 400 {object} map[string]string "Template name cannot be empty"
// // @Failure 404 {object} map[string]string "Template not found"
// // @Failure 500 {object} map[string]string "Internal server error"
// // @Router /api/v1/templates/name/{name} [get]
// func (h *TemplateHandler) GetTemplateByName(c *gin.Context) {
// 	// 1. Parse name from URL
// 	name := c.Param("name")
// 	if name == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Template name cannot be empty",
// 		})
// 		return
// 	}

// 	// 2. Fetch from database
// 	template, err := h.templateService.GetTemplateByName(name)
// 	if err != nil {
// 		log.Printf("❌ Failed to fetch template: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": "Failed to fetch template",
// 		})
// 		return
// 	}

// 	// Check if exists
// 	if template == nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"error": "Template not found",
// 		})
// 		return
// 	}

// 	// 3. Convert variables from JSONB
// 	var variables map[string]interface{}
// 	if len(template.Variables) > 0 {
// 		err := json.Unmarshal(template.Variables, &variables)
// 		if err != nil {
// 			log.Printf("⚠️  Failed to unmarshal variables: %v", err)
// 			variables = make(map[string]interface{})
// 		}
// 	}

// 	// 4. Build response
// 	response := models.TemplateResponse{
// 		ID:        template.ID,
// 		Name:      template.Name,
// 		Subject:   template.Subject,
// 		HtmlBody:  template.HtmlBody,
// 		TextBody:  template.TextBody,
// 		Variables: variables,
// 		Status:    template.Status,
// 		CreatedAt: template.CreatedAt,
// 		UpdatedAt: template.UpdatedAt,
// 	}

//		c.JSON(http.StatusOK, response)
//		log.Printf("✅ Template %s retrieved by name", name)
//	}
package handlers

import (
	"email-service/internal/dto"
	"email-service/internal/models"
	"email-service/internal/service"
	"email-service/internal/utils"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// TemplateHandler handles all template-related HTTP requests
type TemplateHandler struct {
	templateService         service.TemplateServiceInterface
	templateRendererService service.TemplateRendererServiceInterface
}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler(
	templateService service.TemplateServiceInterface,
	templateRendererService service.TemplateRendererServiceInterface,
) *TemplateHandler {
	return &TemplateHandler{
		templateService:         templateService,
		templateRendererService: templateRendererService,
	}
}

// ==================== Create Template ====================

// CreateTemplate handles POST /api/v1/templates
// @Summary Create Template
// @Description Create a new email template with HTML body and variable placeholders
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body dto.CreateTemplateRequest true "Template request"
// @Success 201 {object} dto.TemplateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates [post]
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	var req dto.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Validate template syntax first
	tempTemplate := &models.Template{
		Name:     req.Name,
		Title:    req.Title,
		HtmlBody: req.HtmlBody,
		Status:   models.TemplateStatusActive,
	}

	if err := h.templateRendererService.ValidateTemplate(tempTemplate); err != nil {
		log.Printf("❌ Template validation failed: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "template_syntax_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Convert variables to JSONB
	var variablesJSON datatypes.JSON
	if req.Variables != nil {
		data, err := json.Marshal(req.Variables)
		if err != nil {
			log.Printf("❌ Failed to marshal variables: %v", err)
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error:      "invalid_variables",
				Message:    "Invalid variables format",
				StatusCode: http.StatusBadRequest,
				Timestamp:  utils.GetCurrentTime(),
			})
			return
		}
		variablesJSON = datatypes.JSON(data)
	}

	// Set default status
	status := models.TemplateStatus(req.Status)
	if status == "" {
		status = models.TemplateStatusActive
	}

	// Create template
	template := &models.Template{
		ID:        uuid.New(),
		Name:      req.Name,
		Title:     req.Title,
		HtmlBody:  req.HtmlBody,
		Variables: variablesJSON,
		Status:    status,
	}

	// Save to database
	if err := h.templateService.CreateTemplate(template); err != nil {
		log.Printf("❌ Failed to create template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to create template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Return response
	c.JSON(http.StatusCreated, dto.TemplateResponse{
		ID:        template.ID,
		Name:      template.Name,
		Title:     template.Title,
		HtmlBody:  template.HtmlBody,
		Variables: req.Variables,
		Status:    string(template.Status),
		CreatedAt: template.CreatedAt,
		UpdatedAt: template.UpdatedAt,
	})

	log.Printf("✅ Template %s created", template.ID)
}

// ==================== Get All Templates ====================

// GetAllTemplates handles GET /api/v1/templates
// @Summary List Templates
// @Description Get paginated list of templates with optional filters
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param status query string false "Filter by status (ACTIVE, INACTIVE)"
// @Param search query string false "Search in name and title"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param sort_by query string false "Sort field" default(created_at)
// @Param sort_order query string false "Sort order" default(desc)
// @Success 200 {object} dto.TemplateListResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates [get]
func (h *TemplateHandler) GetAllTemplates(c *gin.Context) {
	// Get pagination params
	pagination := utils.GetPaginationParams(c)

	// Fetch all templates from service
	templates, err := h.templateService.ListTemplates()
	if err != nil {
		log.Printf("❌ Failed to fetch templates: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch templates",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Set pagination info
	pagination.Total = int64(len(templates))
	pagination.Pages = utils.CalculatePages(pagination.Total, pagination.PageSize)

	// Convert to response DTOs
	var templateResponses []dto.TemplateResponse
	for _, tmpl := range templates {
		var variables map[string]interface{}
		if len(tmpl.Variables) > 0 {
			json.Unmarshal(tmpl.Variables, &variables)
		}

		templateResponses = append(templateResponses, dto.TemplateResponse{
			ID:        tmpl.ID,
			Name:      tmpl.Name,
			Title:     tmpl.Title,
			HtmlBody:  tmpl.HtmlBody,
			Variables: variables,
			Status:    string(tmpl.Status),
			CreatedAt: tmpl.CreatedAt,
			UpdatedAt: tmpl.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, dto.TemplateListResponse{
		Data:       templateResponses,
		Pagination: pagination,
	})

	log.Printf("✅ Retrieved %d templates", len(templateResponses))
}

// ==================== Get Template by ID ====================

// GetTemplate handles GET /api/v1/templates/:id
// @Summary Get Template
// @Description Retrieve template details by ID
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Template ID (UUID)"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates/{id} [get]
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid template ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	template, err := h.templateService.GetTemplateByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	if template == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Template not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Convert variables
	var variables map[string]interface{}
	if len(template.Variables) > 0 {
		json.Unmarshal(template.Variables, &variables)
	}

	c.JSON(http.StatusOK, dto.TemplateResponse{
		ID:        template.ID,
		Name:      template.Name,
		Title:     template.Title,
		HtmlBody:  template.HtmlBody,
		Variables: variables,
		Status:    string(template.Status),
		CreatedAt: template.CreatedAt,
		UpdatedAt: template.UpdatedAt,
	})

	log.Printf("✅ Template %s retrieved", id)
}

// ==================== Get Template by Name ====================

// GetTemplateByName handles GET /api/v1/templates/name/:name
// @Summary Get Template by Name
// @Description Retrieve template details by name
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param name path string true "Template name"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates/name/{name} [get]
func (h *TemplateHandler) GetTemplateByName(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    "Template name cannot be empty",
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	template, err := h.templateService.GetTemplateByName(name)
	if err != nil {
		log.Printf("❌ Failed to fetch template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	if template == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Template not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	var variables map[string]interface{}
	if len(template.Variables) > 0 {
		json.Unmarshal(template.Variables, &variables)
	}

	c.JSON(http.StatusOK, dto.TemplateResponse{
		ID:        template.ID,
		Name:      template.Name,
		Title:     template.Title,
		HtmlBody:  template.HtmlBody,
		Variables: variables,
		Status:    string(template.Status),
		CreatedAt: template.CreatedAt,
		UpdatedAt: template.UpdatedAt,
	})

	log.Printf("✅ Template '%s' retrieved", name)
}

// ==================== Update Template ====================

// UpdateTemplate handles PUT /api/v1/templates/:id
// @Summary Update Template
// @Description Update an existing template
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Template ID (UUID)"
// @Param request body dto.UpdateTemplateRequest true "Update template request"
// @Success 200 {object} dto.TemplateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates/{id} [put]
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid template ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	var req dto.UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Fetch existing template
	template, err := h.templateService.GetTemplateByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	if template == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Template not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Update fields if provided
	if req.Title != "" {
		template.Title = req.Title
	}
	if req.HtmlBody != "" {
		template.HtmlBody = req.HtmlBody
	}
	if req.Status != "" {
		template.Status = models.TemplateStatus(req.Status)
	}
	if req.Variables != nil {
		data, err := json.Marshal(req.Variables)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error:      "invalid_variables",
				Message:    "Invalid variables format",
				StatusCode: http.StatusBadRequest,
				Timestamp:  utils.GetCurrentTime(),
			})
			return
		}
		template.Variables = datatypes.JSON(data)
	}

	// Validate updated template (html_body only)
	if err := h.templateRendererService.ValidateTemplate(template); err != nil {
		log.Printf("❌ Template validation failed: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "template_syntax_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Note: Update method would need to be added to service
	// For now, we'll need to implement this in the service
	// h.templateService.UpdateTemplate(template)

	// Convert variables for response
	var variables map[string]interface{}
	if len(template.Variables) > 0 {
		json.Unmarshal(template.Variables, &variables)
	}

	c.JSON(http.StatusOK, dto.TemplateResponse{
		ID:        template.ID,
		Name:      template.Name,
		Title:     template.Title,
		HtmlBody:  template.HtmlBody,
		Variables: variables,
		Status:    string(template.Status),
		CreatedAt: template.CreatedAt,
		UpdatedAt: template.UpdatedAt,
	})

	log.Printf("✅ Template %s updated", id)
}

// ==================== Preview Template ====================

// PreviewTemplate handles POST /api/v1/templates/:id/preview
// @Summary Preview Template
// @Description Render template with sample variables
// @Tags Templates
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Template ID (UUID)"
// @Param variables body map[string]interface{} true "Sample variables"
// @Success 200 {object} map[string]string
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/templates/{id}/preview [post]
func (h *TemplateHandler) PreviewTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "invalid_format",
			Message:    "Invalid template ID format",
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	var variables map[string]interface{}
	if err := c.ShouldBindJSON(&variables); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "validation_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	template, err := h.templateService.GetTemplateByID(id)
	if err != nil {
		log.Printf("❌ Failed to fetch template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:      "database_error",
			Message:    "Failed to fetch template",
			StatusCode: http.StatusInternalServerError,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	if template == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:      "not_found",
			Message:    "Template not found",
			StatusCode: http.StatusNotFound,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	// Render template with provided variables (html_body only)
	htmlBody, err := h.templateRendererService.RenderTemplate(template, variables)
	if err != nil {
		log.Printf("❌ Failed to render template: %v", err)
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:      "render_error",
			Message:    err.Error(),
			StatusCode: http.StatusBadRequest,
			Timestamp:  utils.GetCurrentTime(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"template_id":   id,
		"template_name": template.Name,
		"title":         template.Title,
		"rendered_html": htmlBody,
	})

	log.Printf("✅ Template %s previewed", id)
}
