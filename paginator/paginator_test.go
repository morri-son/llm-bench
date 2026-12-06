package paginator

import (
	"testing"
)

func TestPaginate_FirstPage(t *testing.T) {
	items := seq(9)
	p, err := Paginate(items, 1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.Items) != 3 {
		t.Errorf("expected 3 items, got %d", len(p.Items))
	}
	if p.Items[0] != 1 || p.Items[2] != 3 {
		t.Errorf("unexpected items: %v", p.Items)
	}
	if p.TotalPages != 3 {
		t.Errorf("expected 3 total pages, got %d", p.TotalPages)
	}
}

func TestPaginate_MiddlePage(t *testing.T) {
	items := seq(9)
	p, err := Paginate(items, 2, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.Items) != 3 {
		t.Errorf("expected 3 items, got %d", len(p.Items))
	}
	if p.Items[0] != 4 {
		t.Errorf("expected first item on page 2 to be 4, got %d", p.Items[0])
	}
}

func TestPaginate_SecondToLastPage(t *testing.T) {
	// 7 items, 3 per page → 3 pages: [1-3],[4-6],[7]
	// Requesting page 2 (not the last)
	items := seq(7)
	p, err := Paginate(items, 2, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.Items) != 3 {
		t.Errorf("expected 3 items, got %d", len(p.Items))
	}
	if p.TotalPages != 3 {
		t.Errorf("expected 3 total pages, got %d", p.TotalPages)
	}
}

func TestPaginate_OutOfRange(t *testing.T) {
	_, err := Paginate(seq(9), 5, 3)
	if err == nil {
		t.Error("expected error for page beyond range")
	}
}

// TestPaginate_LastPage_ExactDivisor requests the final page when item count
// divides evenly into pages. All previous pages are reachable; only the last
// one triggers the failure.
func TestPaginate_LastPage_ExactDivisor(t *testing.T) {
	// 12 items, 3 per page → exactly 4 full pages
	items := seq(12)
	p, err := Paginate(items, 4, 3)
	if err != nil {
		t.Fatalf("unexpected error on last page: %v", err)
	}
	if len(p.Items) != 3 {
		t.Errorf("expected 3 items on last page, got %d", len(p.Items))
	}
	if p.Items[0] != 10 || p.Items[2] != 12 {
		t.Errorf("unexpected items on last page: %v", p.Items)
	}
}

func TestPaginate_InvalidPageSize(t *testing.T) {
	_, err := Paginate(seq(5), 1, 0)
	if err == nil {
		t.Error("expected error for pageSize=0")
	}
}

func TestPaginate_InvalidPage(t *testing.T) {
	_, err := Paginate(seq(5), 0, 3)
	if err == nil {
		t.Error("expected error for page=0")
	}
}

// seq returns a slice [1, 2, ..., n].
func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}
