// Package server owns the HTTP server: gin engine setup, global middleware,
// static file serving, and graceful shutdown.
package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/cache"
	"github.com/mofach/gin-gonic/internal/config"
	"github.com/mofach/gin-gonic/internal/mail"
	"github.com/mofach/gin-gonic/internal/middleware"
	"github.com/mofach/gin-gonic/internal/routes"
	"github.com/mofach/gin-gonic/internal/storage"
	"github.com/mofach/gin-gonic/pkg/response"
)

type Server struct {
	cfg  *config.Config
	http *http.Server
}

func New(cfg *config.Config, db *gorm.DB, st storage.Storage, mailer mail.Mailer, cch cache.Cache) *Server {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	// global middleware
	engine.Use(
		middleware.RequestID(),
		middleware.Logger(),
		middleware.Recovery(),
		middleware.CORS(cfg.Server.CORSAllowedOrigins),
		// middleware.RateLimit(20, 40), // uncomment to enable global per-IP rate limiting
	)

	// Serve local uploads statically if local storage driver is used
	if cfg.Storage.Driver == "local" && cfg.Storage.LocalRoot != "" {
		engine.Static("/storage", cfg.Storage.LocalRoot)
	}

	engine.HandleMethodNotAllowed = true
	engine.NoRoute(func(c *gin.Context) { response.Send(c, http.StatusNotFound, "route not found", nil) })
	engine.NoMethod(func(c *gin.Context) { response.Send(c, http.StatusMethodNotAllowed, "method not allowed", nil) })

	// Register all routes from internal/routes/
	routes.Register(engine, db, st, mailer, cch, cfg)

	return &Server{
		cfg: cfg,
		http: &http.Server{
			Addr:         ":" + cfg.Server.Port,
			Handler:      engine,
			ReadTimeout:  cfg.Server.ReadTimeout,
			WriteTimeout: cfg.Server.WriteTimeout,
		},
	}
}

// Handler exposes the engine (useful for tests with httptest).
func (s *Server) Handler() http.Handler { return s.http.Handler }

// Run starts the server and blocks until SIGINT/SIGTERM, then shuts down gracefully.
func (s *Server) Run() error {
	errCh := make(chan error, 1)
	go func() {
		log.Printf("server listening on %s (env=%s, db=%s, storage=%s, mailer=%s, cache=%s)",
			s.http.Addr, s.cfg.App.Env, s.cfg.Database.Connection, s.cfg.Storage.Driver, s.cfg.Mail.Driver, s.cfg.Cache.Driver)
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-quit:
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Server.ShutdownTimeout)
	defer cancel()
	log.Println("shutting down...")
	return s.http.Shutdown(ctx)
}
