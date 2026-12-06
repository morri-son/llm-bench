package paginator

import (
	"errors"
	"fmt"
)

// Page holds a single page of results.
type Page[T any] struct {
	Items      []T
	PageNumber int
	TotalPages int
	TotalItems int
}

// Paginate returns the requested page of items.
// page is 1-indexed. pageSize must be positive.
func Paginate[T any](items []T, page, pageSize int) (*Page[T], error) {
	if pageSize <= 0 {
		return nil, errors.New("pageSize must be positive")
	}
	if page < 1 {
		return nil, errors.New("page must be at least 1")
	}

	total := len(items)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}

	if page >= totalPages {
		return nil, fmt.Errorf("page %d out of range: only %d pages available", page, totalPages)
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if end > total {
		end = total
	}

	return &Page[T]{
		Items:      items[start:end],
		PageNumber: page,
		TotalPages: totalPages,
		TotalItems: total,
	}, nil
}
