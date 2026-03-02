package service

import (
	"email-service/internal/models"
	"email-service/internal/repository"

	"github.com/google/uuid"
)

// TemplateServiceInterface defines all template operations
type TemplateServiceInterface interface {
	GetTemplateByID(id uuid.UUID) (*models.Template, error)
	GetTemplateByName(name string) (*models.Template, error)
	CreateTemplate(template *models.Template) error
	ListTemplates() ([]models.Template, error)
}

// TemplateService implements TemplateServiceInterface
type TemplateService struct {
	templateRepo *repository.TemplateRepository
}

// NewTemplateService creates a new template service
func NewTemplateService(templateRepo *repository.TemplateRepository) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
	}
}

// GetTemplateByID retrieves a template by ID
func (s *TemplateService) GetTemplateByID(id uuid.UUID) (*models.Template, error) {
	return s.templateRepo.GetTemplateByID(id)
}

// GetTemplateByName retrieves a template by name
func (s *TemplateService) GetTemplateByName(name string) (*models.Template, error) {
	return s.templateRepo.GetTemplateByName(name)
}

// CreateTemplate creates a new template
func (s *TemplateService) CreateTemplate(template *models.Template) error {
	return s.templateRepo.CreateTemplate(template)
}

// ListTemplates retrieves all templates
func (s *TemplateService) ListTemplates() ([]models.Template, error) {
	return s.templateRepo.ListTemplates()
}
