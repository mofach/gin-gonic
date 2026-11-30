// Package routes manages all HTTP route registrations.
//
// Organization:
//   - routes.go: Global setup (/health, base /api/v1 group, and central registry).
//   - <module>_routes.go: One dedicated route file per module in this folder,
//     which wires repository -> service -> handler and registers endpoints.
package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/cache"
	"github.com/mofach/gin-gonic/internal/config"
	"github.com/mofach/gin-gonic/internal/mail"
	"github.com/mofach/gin-gonic/internal/storage"
	"github.com/mofach/gin-gonic/pkg/response"
)

// Register initializes all application routes.
// Add a new file in this folder for each module (e.g. item_routes.go)
// and call its route registration function here.
func Register(r *gin.Engine, db *gorm.DB, st storage.Storage, mailer mail.Mailer, cch cache.Cache, cfg *config.Config) {
	r.GET("/health", func(c *gin.Context) {
		response.Send(c, http.StatusOK, "ok", nil)
	})

	api := r.Group("/api/v1")
	_ = api
	_ = db
	_ = st
	_ = mailer
	_ = cch
	_ = cfg

	// --- Register module routes here ---
	// Example:
	// registerItemRoutes(api, db, st, mailer, cch, cfg)
}
