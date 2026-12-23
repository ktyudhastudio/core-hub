// Package paging reads the page a client asks for: ?page=2&page_limit=25.
package paging

import (
	"strconv"

	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

const (
	DefaultLimit = 10
	MaxLimit     = 100
)

func Page(r *web.Request) pagination.Page {
	return r.Page(Limit(r.URL.Query().Get("page_limit")))
}

// Limit turns page_limit into a page size: missing or invalid is the default, and anything above the maximum is capped.
func Limit(raw string) int {
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 {
		return DefaultLimit
	}

	return min(limit, MaxLimit)
}
