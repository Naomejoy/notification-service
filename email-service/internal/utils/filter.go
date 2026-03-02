package utils

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// FilterParams holds filter parameters
type FilterParams struct {
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Search   string `json:"search"`
}

// GetFilterParams extracts filter parameters from request
func GetFilterParams(c *gin.Context) FilterParams {
	return FilterParams{
		Status:   c.Query("status"),
		Priority: c.Query("priority"),
		Search:   c.Query("search"),
	}
}

// ApplyEmailFilters applies filters to email query
func ApplyEmailFilters(query *gorm.DB, filters FilterParams) *gorm.DB {
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}

	if filters.Priority != "" {
		query = query.Where("priority = ?", filters.Priority)
	}

	if filters.Search != "" {
		// Search in subject, body, and custom_text
		searchPattern := fmt.Sprintf("%%%s%%", filters.Search)
		query = query.Where(
			"subject ILIKE ? OR body ILIKE ? OR custom_text ILIKE ?",
			searchPattern, searchPattern, searchPattern,
		)
	}

	return query
}

// ApplyTemplateFilters applies filters to template query
func ApplyTemplateFilters(query *gorm.DB, filters FilterParams) *gorm.DB {
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}

	if filters.Search != "" {
		// Search in name and title
		searchPattern := fmt.Sprintf("%%%s%%", filters.Search)
		query = query.Where(
			"name ILIKE ? OR title ILIKE ?",
			searchPattern, searchPattern,
		)
	}

	return query
}

// SortParams holds sort parameters
type SortParams struct {
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// GetSortParams extracts sort parameters from request
func GetSortParams(c *gin.Context) SortParams {
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

	// Validate sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	return SortParams{
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}
}

// ApplySort applies sorting to a query
func ApplySort(query *gorm.DB, params SortParams) *gorm.DB {
	return query.Order(fmt.Sprintf("%s %s", params.SortBy, params.SortOrder))
}
