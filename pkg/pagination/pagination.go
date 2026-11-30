// Package pagination parses pagination query params and builds the response meta.
//
// Two modes, chosen by which query params are present:
//   - page mode  (default): ?page=2&limit=10
//   - index mode (when `start` is present): ?start=20&limit=10
package pagination

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultLimit = 10
	MaxLimit     = 100
)

var ErrInvalid = errors.New("invalid pagination parameters")

// Params is the parsed request. Use Offset/Limit for the query.
type Params struct {
	Offset  int
	Limit   int
	Page    int  // page mode only
	Start   int  // index mode only
	ByIndex bool // true = start/limit, false = page/limit
}

// Parse reads page/limit or start/limit from the query string.
// limit defaults to DefaultLimit and is clamped to MaxLimit.
func Parse(c *gin.Context) (Params, error) {
	limit, err := intQuery(c, "limit", DefaultLimit, 1)
	if err != nil {
		return Params{}, err
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	if _, ok := c.GetQuery("start"); ok {
		start, err := intQuery(c, "start", 0, 0)
		if err != nil {
			return Params{}, err
		}
		return Params{Offset: start, Limit: limit, Start: start, ByIndex: true}, nil
	}

	page, err := intQuery(c, "page", 1, 1)
	if err != nil {
		return Params{}, err
	}
	return Params{Offset: (page - 1) * limit, Limit: limit, Page: page}, nil
}

func intQuery(c *gin.Context, key string, def, min int) (int, error) {
	raw, ok := c.GetQuery(key)
	if !ok || raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min {
		return 0, ErrInvalid
	}
	return n, nil
}

// Meta is the `pagination` object in the response.
// `page` is set in page mode, `start` in index mode.
type Meta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	Page        *int  `json:"page,omitempty"`
	Start       *int  `json:"start,omitempty"`
	Limit       int   `json:"limit"`
}

// Meta builds the response meta for the given total item count.
func (p Params) Meta(total int64) Meta {
	m := Meta{
		PerPage:    p.Limit,
		TotalItems: total,
		TotalPages: int((total + int64(p.Limit) - 1) / int64(p.Limit)),
		Limit:      p.Limit,
	}
	if p.ByIndex {
		start := p.Start
		m.Start = &start
		m.CurrentPage = p.Start/p.Limit + 1
	} else {
		page := p.Page
		m.Page = &page
		m.CurrentPage = p.Page
	}
	return m
}
