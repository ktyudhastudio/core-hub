package responses

import (
	"net/http"
	"strings"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

type envelope struct {
	Status     string      `json:"status"`
	Data       any         `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Pagination has the same keys as peternak-api, which returns Laravel's paginator metadata.
type Pagination struct {
	CurrentPage  int     `json:"current_page"`
	FirstPageURL string  `json:"first_page_url"`
	From         *int    `json:"from"`
	LastPage     int     `json:"last_page"`
	LastPageURL  string  `json:"last_page_url"`
	NextPageURL  *string `json:"next_page_url"`
	Path         string  `json:"path"`
	PerPage      int     `json:"per_page"`
	PrevPageURL  *string `json:"prev_page_url"`
	To           *int    `json:"to"`
	Total        int     `json:"total"`
}

func Success(data any) *web.Response {
	return web.JSON(envelope{Status: "success", Data: data})
}

// Deleted answers a removal with a message, since there is no resource left to return.
func Deleted() *web.Response {
	return web.JSON(struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{Status: "success", Message: "Successfully."})
}

func Created(data any) *web.Response {
	return web.Created(envelope{Status: "success", Data: data})
}

func Collection[T, R any](items []T, resource func(T) R) []R {
	out := make([]R, len(items))
	for i, item := range items {
		out[i] = resource(item)
	}

	return out
}

func Paginated[T, R any](page *pagination.Paginator[T], resource func(T) R) *web.Response {
	page = page.WithQueryString()
	items := page.Items()

	return web.JSON(envelope{
		Status:     "success",
		Data:       Collection(items, resource),
		Pagination: paginationOf(page, len(items)),
	})
}

func paginationOf[T any](page *pagination.Paginator[T], count int) *Pagination {
	var from, to *int
	if count > 0 {
		first := (page.CurrentPage()-1)*page.PerPage() + 1
		last := first + count - 1
		from, to = &first, &last
	}

	return &Pagination{
		CurrentPage:  page.CurrentPage(),
		FirstPageURL: page.URL(1),
		From:         from,
		LastPage:     page.LastPage(),
		LastPageURL:  page.URL(page.LastPage()),
		NextPageURL:  nullable(page.NextPageURL()),
		Path:         pathOf(page.URL(1)),
		PerPage:      page.PerPage(),
		PrevPageURL:  nullable(page.PreviousPageURL()),
		To:           to,
		Total:        page.Total(),
	}
}

func nullable(link string) *string {
	if link == "" {
		return nil
	}

	return &link
}

func pathOf(link string) string {
	path, _, _ := strings.Cut(link, "?")

	return path
}

func Accepted(message string) *web.Response {
	return web.JSON(map[string]string{"status": "success", "message": message}).WithStatus(http.StatusAccepted)
}

// WithNextBefore answers a page of items read newest first; next_before is the cursor for older ones, null at the end.
func WithNextBefore(data any, nextBefore *string) *web.Response {
	return web.JSON(struct {
		Status     string  `json:"status"`
		Data       any     `json:"data"`
		NextBefore *string `json:"next_before"`
	}{Status: "success", Data: data, NextBefore: nextBefore})
}
