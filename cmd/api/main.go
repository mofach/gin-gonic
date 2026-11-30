package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/mofach/gin-gonic/internal/cache"
	"github.com/mofach/gin-gonic/internal/config"
	"github.com/mofach/gin-gonic/internal/database"
	"github.com/mofach/gin-gonic/internal/mail"
	"github.com/mofach/gin-gonic/internal/server"
	"github.com/mofach/gin-gonic/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	initLogger(cfg.App.Env)

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	if cfg.Database.AutoMigrate {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("migrate: %v", err)
		}
	}

	st, err := storage.New(cfg.Storage)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}

	mailer, err := mail.New(cfg.Mail)
	if err != nil {
		log.Fatalf("mail: %v", err)
	}

	cch, err := cache.New(cfg.Cache)
	if err != nil {
		log.Fatalf("cache: %v", err)
	}
	defer func() {
		if err := cch.Close(); err != nil {
			slog.Error("cache close", slog.Any("error", err))
		}
	}()

	if err := server.New(cfg, db, st, mailer, cch).Run(); err != nil {
		log.Fatalf("server: %v", err)
	}
	slog.Info("server stopped")
}

func initLogger(env string) {
	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	slog.SetDefault(slog.New(handler))
}
