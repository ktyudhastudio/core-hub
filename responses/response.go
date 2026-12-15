package responses

import (
	"net/http"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

type envelope struct {
	Status     string      `json:"status"`
	Data       any         `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

type Pagination struct {
	CurrentPage     int    `json:"current_page"`
	LastPage        int    `json:"last_page"`
	PerPage         int    `json:"per_page"`
	Total           int    `json:"total"`
	NextPageURL     string `json:"next_page_url"`
	PreviousPageURL string `json:"prev_page_url"`
}

func Success(data any) *web.Response {
	return web.JSON(envelope{Status: "success", Data: data})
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
	return web.JSON(envelope{
		Status: "success",
		Data:   Collection(page.Items(), resource),
		Pagination: &Pagination{
			CurrentPage:     page.CurrentPage(),
			LastPage:        page.LastPage(),
			PerPage:         page.PerPage(),
			Total:           page.Total(),
			NextPageURL:     page.NextPageURL(),
			PreviousPageURL: page.PreviousPageURL(),
		},
	})
}

func Accepted(message string) *web.Response {
	return web.JSON(map[string]string{"status": "success", "message": message}).WithStatus(http.StatusAccepted)
}
