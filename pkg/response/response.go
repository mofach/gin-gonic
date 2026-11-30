// Package response defines the standard API envelope:
//
//	{ "code": 200, "status": "OK", "message": "...", "time": "2026-11-23T11:09:52+07:00", "data": ..., "pagination": {...} }
//
// `status` is populated automatically from `code` via http.StatusText(code).
// `time` is populated automatically with the current request timestamp (time.Now()).
// `pagination` is only present on paginated responses.
package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mofach/gin-gonic/pkg/pagination"
)

type Body struct {
	Code       int              `json:"code"`
	Status     string           `json:"status"` // auto-derived from Code via http.StatusText
	Message    string           `json:"message"`
	Data       any              `json:"data"`
	Pagination *pagination.Meta `json:"pagination,omitempty"`
	Time       time.Time        `json:"time"` // auto-filled with current request time
}

// Send writes a standard JSON response and fills Status and Time automatically.
func Send(c *gin.Context, code int, message string, data any) {
	c.JSON(code, Body{
		Code:    code,
		Status:  http.StatusText(code),
		Message: message,
		Time:    time.Now(),
		Data:    data,
	})
}

// Paginated sends a list with its pagination meta (code 200).
func Paginated(c *gin.Context, message string, data any, meta pagination.Meta) {
	code := http.StatusOK
	c.JSON(code, Body{
		Code:       code,
		Status:     http.StatusText(code),
		Message:    message,
		Time:       time.Now(),
		Data:       data,
		Pagination: &meta,
	})
}
