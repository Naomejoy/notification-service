package repository

import (
	"errors"

	"email-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TemplateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository creates a new template repository instance
func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// GetTemplateByID retrieves a template by ID
func (r *TemplateRepository) GetTemplateByID(id uuid.UUID) (*models.Template, error) {
	var template models.Template
	result := r.db.First(&template, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}

	return &template, nil
}

// GetTemplateByName retrieves a template by name
func (r *TemplateRepository) GetTemplateByName(name string) (*models.Template, error) {
	var template models.Template
	result := r.db.First(&template, "name = ?", name)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}

	return &template, nil
}

// CreateTemplate creates a new template
func (r *TemplateRepository) CreateTemplate(template *models.Template) error {
	if template.ID == uuid.Nil {
		template.ID = uuid.New()
	}
	return r.db.Create(template).Error
}

// ListTemplates retrieves all templates
func (r *TemplateRepository) ListTemplates() ([]models.Template, error) {
	var templates []models.Template
	result := r.db.Order("created_at desc").Find(&templates)
	if result.Error != nil {
		return nil, result.Error
	}
	return templates, nil
}
