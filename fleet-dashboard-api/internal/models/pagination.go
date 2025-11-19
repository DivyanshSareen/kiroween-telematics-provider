package models

import (
	"fmt"
	"net/http"
	"strconv"
)

const (
	// DefaultPage is the default page number when not specified
	DefaultPage = 1
	// DefaultPageSize is the default page size when not specified
	DefaultPageSize = 20
	// MinPageSize is the minimum allowed page size
	MinPageSize = 1
	// MaxPageSize is the maximum allowed page size
	MaxPageSize = 100
)

// ParsePaginationParams extracts and validates pagination parameters from HTTP request
func ParsePaginationParams(r *http.Request) (PaginationParams, error) {
	params := PaginationParams{
		Page:     DefaultPage,
		PageSize: DefaultPageSize,
	}

	// Parse page parameter
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err != nil {
			return params, fmt.Errorf("invalid page parameter: must be a positive integer")
		}
		if page < 1 {
			return params, fmt.Errorf("invalid page parameter: must be at least 1")
		}
		params.Page = page
	}

	// Parse page_size parameter
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		pageSize, err := strconv.Atoi(pageSizeStr)
		if err != nil {
			return params, fmt.Errorf("invalid page_size parameter: must be a positive integer")
		}
		if pageSize < MinPageSize {
			return params, fmt.Errorf("invalid page_size parameter: must be at least %d", MinPageSize)
		}
		if pageSize > MaxPageSize {
			return params, fmt.Errorf("invalid page_size parameter: must not exceed %d", MaxPageSize)
		}
		params.PageSize = pageSize
	}

	return params, nil
}

// CalculatePaginationInfo creates pagination metadata based on current page, page size, and total items
func CalculatePaginationInfo(page, pageSize, totalItems int) PaginationInfo {
	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + pageSize - 1) / pageSize
	}

	return PaginationInfo{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

// CalculateOffset calculates the database offset for pagination queries
func CalculateOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}

// ValidatePaginationParams validates pagination parameters
func ValidatePaginationParams(params PaginationParams) error {
	if params.Page < 1 {
		return fmt.Errorf("page must be at least 1")
	}
	if params.PageSize < MinPageSize {
		return fmt.Errorf("page_size must be at least %d", MinPageSize)
	}
	if params.PageSize > MaxPageSize {
		return fmt.Errorf("page_size must not exceed %d", MaxPageSize)
	}
	return nil
}
