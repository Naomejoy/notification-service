package utils

import (
	"math"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PaginationParams holds pagination parameters
type PaginationParams struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
	Pages    int   `json:"pages"`
}

// GetPaginationParams extracts and validates pagination parameters from request
func GetPaginationParams(c *gin.Context) PaginationParams {
	page := 1
	pageSize := 10

	// Parse page from query
	if p := c.Query("page"); p != "" {
		if parsedPage, err := strconv.Atoi(p); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	// Parse page size from query
	if ps := c.Query("page_size"); ps != "" {
		if parsedSize, err := strconv.Atoi(ps); err == nil && parsedSize > 0 && parsedSize <= 100 {
			pageSize = parsedSize
		}
	}

	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
	}
}

// ApplyPagination applies pagination to a GORM query
func ApplyPagination(query *gorm.DB, params PaginationParams) *gorm.DB {
	offset := (params.Page - 1) * params.PageSize
	return query.Offset(offset).Limit(params.PageSize)
}

// CalculatePages calculates total number of pages
func CalculatePages(total int64, pageSize int) int {
	return int(math.Ceil(float64(total) / float64(pageSize)))
}

// PaginatedResponse is a generic paginated response structure
type PaginatedResponse struct {
	Data       interface{}      `json:"data"`
	Pagination PaginationParams `json:"pagination"`
}

// NewPaginatedResponse creates a new paginated response
func NewPaginatedResponse(data interface{}, params PaginationParams) PaginatedResponse {
	return PaginatedResponse{
		Data:       data,
		Pagination: params,
	}
}
func GetCurrentTime() time.Time {
	return time.Now().UTC()
}
