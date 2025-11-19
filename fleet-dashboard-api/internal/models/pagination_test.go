package models

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParsePaginationParams_Defaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	params, err := ParsePaginationParams(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if params.Page != DefaultPage {
		t.Errorf("expected page %d, got %d", DefaultPage, params.Page)
	}
	if params.PageSize != DefaultPageSize {
		t.Errorf("expected page_size %d, got %d", DefaultPageSize, params.PageSize)
	}
}

func TestParsePaginationParams_CustomValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page=3&page_size=50", nil)

	params, err := ParsePaginationParams(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if params.Page != 3 {
		t.Errorf("expected page 3, got %d", params.Page)
	}
	if params.PageSize != 50 {
		t.Errorf("expected page_size 50, got %d", params.PageSize)
	}
}

func TestParsePaginationParams_InvalidPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page=0", nil)

	_, err := ParsePaginationParams(req)
	if err == nil {
		t.Fatal("expected error for page=0, got nil")
	}
}

func TestParsePaginationParams_PageSizeTooSmall(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page_size=0", nil)

	_, err := ParsePaginationParams(req)
	if err == nil {
		t.Fatal("expected error for page_size=0, got nil")
	}
}

func TestParsePaginationParams_PageSizeTooLarge(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page_size=101", nil)

	_, err := ParsePaginationParams(req)
	if err == nil {
		t.Fatal("expected error for page_size=101, got nil")
	}
}

func TestCalculatePaginationInfo(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		totalItems int
		wantPages  int
	}{
		{"empty dataset", 1, 20, 0, 0},
		{"single page", 1, 20, 15, 1},
		{"exact multiple", 1, 20, 40, 2},
		{"partial last page", 1, 20, 45, 3},
		{"large dataset", 5, 50, 1000, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := CalculatePaginationInfo(tt.page, tt.pageSize, tt.totalItems)

			if info.Page != tt.page {
				t.Errorf("expected page %d, got %d", tt.page, info.Page)
			}
			if info.PageSize != tt.pageSize {
				t.Errorf("expected page_size %d, got %d", tt.pageSize, info.PageSize)
			}
			if info.TotalItems != tt.totalItems {
				t.Errorf("expected total_items %d, got %d", tt.totalItems, info.TotalItems)
			}
			if info.TotalPages != tt.wantPages {
				t.Errorf("expected total_pages %d, got %d", tt.wantPages, info.TotalPages)
			}
		})
	}
}

func TestCalculateOffset(t *testing.T) {
	tests := []struct {
		page       int
		pageSize   int
		wantOffset int
	}{
		{1, 20, 0},
		{2, 20, 20},
		{3, 50, 100},
		{10, 10, 90},
	}

	for _, tt := range tests {
		offset := CalculateOffset(tt.page, tt.pageSize)
		if offset != tt.wantOffset {
			t.Errorf("CalculateOffset(%d, %d) = %d, want %d",
				tt.page, tt.pageSize, offset, tt.wantOffset)
		}
	}
}

func TestValidatePaginationParams(t *testing.T) {
	tests := []struct {
		name    string
		params  PaginationParams
		wantErr bool
	}{
		{"valid params", PaginationParams{Page: 1, PageSize: 20}, false},
		{"valid max page size", PaginationParams{Page: 1, PageSize: 100}, false},
		{"valid min page size", PaginationParams{Page: 1, PageSize: 1}, false},
		{"invalid page zero", PaginationParams{Page: 0, PageSize: 20}, true},
		{"invalid page negative", PaginationParams{Page: -1, PageSize: 20}, true},
		{"invalid page size zero", PaginationParams{Page: 1, PageSize: 0}, true},
		{"invalid page size too large", PaginationParams{Page: 1, PageSize: 101}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePaginationParams(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePaginationParams() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
