# Gin Backend Boilerplate

Boilerplate backend **Go (1.27.4) + Gin** yang agnostik dan siap di-clone untuk berbagai proyek. Menggunakan arsitektur hybrid **package by layer** (infrastruktur bersama) + **package by feature** (modul bisnis).

## Apa Saja yang Sudah Tersedia?

- **Konfigurasi Modular (`internal/config`)**: Load `.env` & env OS (`godotenv` + `envconfig`) dengan validasi otomatis (`validator/v10`), dipisah per domain (`app`, `server`, `database`, `storage`, `mail`, `cache`).
- **Database Modular (`internal/database`)**: Ala Laravel (`DB_CONNECTION`) dengan pilihan **SQLite** (default, pure Go tanpa CGO), **MySQL**, **PostgreSQL**, dan **SQL Server**; dilengkapi connection pool, auto-migration, dan `database.Model` + `database.SoftDeletes` (tinggal comment satu baris untuk hard delete).
- **File & Object Storage (`internal/storage`)**: Interface tunggal `Storage` (`Put`, `Get`, `Delete`, `Exists`, `URL`, `PresignedURL`) dengan driver **Local Disk** (otomatis di-serve di `/storage/*`) dan **S3-Compatible** (AWS S3, MinIO, Cloudflare R2, DigitalOcean Spaces, dll.).
- **Mail / SMTP (`internal/mail`)**: Interface `Mailer` dengan driver **Log** (default, cetak email ke terminal saat dev) dan **SMTP** (SSL/TLS/STARTTLS, HTML, attachment via `go-mail`).
- **Cache Modular (`internal/cache`)**: Interface `Cache` + helper `GetJSON` / `SetJSON` dengan 5 driver:
  - In-memory: **Otter** (default, S3-FIFO) & **Ristretto** (TinyLFU)
  - Eksternal: **Redis**, **Valkey**, & **Memcached**
- **HTTP Server & Middleware (`internal/server`, `internal/middleware`)**: Graceful shutdown, `RequestID` (`X-Request-ID`), structured logger (`log/slog`), panic `Recovery`, `CORS` (configurable via `.env`), `RateLimit` per-IP, dan pluggable `Auth(validator)`.
- **Standar Response & Paginasi (`pkg/response`, `pkg/pagination`)**: Envelope JSON seragam (`code`, `status`, `message`, `time`, `data`, `pagination`) dan paginasi dual-mode (**per page** `?page=&limit=` dan **per index** `?start=&limit=`).
- **Docker Ready**: `Dockerfile` (multi-stage, non-root) dan `docker-compose.yml` (`api` + `postgres` + `redis`).

---

## Mulai Cepat

```bash
git clone https://github.com/mofach/gin-gonic.git my-project && cd my-project

# 1. Ganti nama module Go sesuai proyek baru:
go mod edit -module github.com/username/my-project
#    Lalu find & replace "github.com/mofach/gin-gonic" menjadi "github.com/username/my-project" di seluruh file .go

# 2. Siapkan environment file:
cp .env.example .env

# 3. Jalankan server (default: SQLite + Local Storage + Mail Log + Otter Cache, tanpa setup eksternal):
go run ./cmd/api

# Atau jalankan dengan Docker (PostgreSQL + Redis):
docker compose up --build
```

> **Memangkas driver yang tidak dipakai:** Setiap driver di `internal/database/`, `internal/storage/`, `internal/mail/`, dan `internal/cache/` berdiri sendiri dalam 1 file. Hapus file driver yang tidak dibutuhkan proyekmu, lalu jalankan `go mod tidy` agar dependensi di `go.mod` ikut bersih.

---

## Struktur Direktori

```
cmd/api/main.go            Entrypoint (init logger -> load config -> connect db, storage, mail, cache -> migrate -> run server)
internal/
  config/                  Pure konfigurasi (1 file per domain)
    config.go              Root struct Config, Load(), & cross-field validation
    app.go                 APP_ENV
    server.go              PORT, timeouts, CORS_ALLOWED_ORIGINS
    database.go            DB_CONNECTION, host, port, credentials, flags
    storage.go             STORAGE_DISK, local & S3 settings
    mail.go                MAIL_MAILER, host, port, credentials, encryption
    cache.go               CACHE_DRIVER, prefix, TTL, memory limits, external addr
  database/                Pure koneksi database, pool, migrasi, & base model
    database.go            Connect(), Models(), Migrate()
    base.go                Model & SoftDeletes
    sqlite.go mysql.go postgres.go sqlserver.go   (1 file = 1 driver)
    util.go
  storage/                 Pure abstraksi file & object storage
    storage.go             Interface Storage & New(cfg)
    local.go               Driver local disk
    s3.go                  Driver S3-compatible (AWS S3, MinIO, R2)
  mail/                    Pure abstraksi pengiriman email
    mail.go                Interface Mailer, Message, & New(cfg)
    log.go                 Driver log (dev lokal)
    smtp.go                Driver SMTP (TLS/SSL/STARTTLS)
  cache/                   Pure abstraksi cache (1 file = 1 driver)
    cache.go               Interface Cache, GetJSON/SetJSON, & New(cfg)
    otter.go               Driver otter (in-memory S3-FIFO, default)
    ristretto.go           Driver ristretto (in-memory TinyLFU)
    redis.go               Driver redis (go-redis/v9)
    valkey.go              Driver valkey (valkey-go)
    memcached.go           Driver memcached (gomemcache)
    util.go
  middleware/              Middleware agnostik
    requestid.go           Generate/forward X-Request-ID
    logger.go              Structured HTTP logger (log/slog)
    recovery.go            Panic recovery -> JSON 500 standar
    cors.go                CORS configurable via CORS_ALLOWED_ORIGINS
    ratelimit.go           Per-IP token-bucket rate limiter
    auth.go                Pluggable Bearer auth: Auth(validator)
  server/
    server.go              Setup Gin engine, global middleware, static /storage, graceful shutdown
  routes/                  Pure registrasi routing
    routes.go              Registry pusat (/health, grup /api/v1)
    <fitur>_routes.go      Satu file route untuk satu module
  modules/                 Package by feature (domain bisnis)
    <fitur>/
      dto.go               Request/response payload & Gin binding tags
      handler.go           HTTP handler (validasi input, panggil service, kirim response)
      model.go             Entity GORM (+ database.Model & database.SoftDeletes)
      repository.go        Akses data (atau folder repositories/ jika kodenya besar)
      service.go           Business logic (atau folder services/ jika kodenya besar)
pkg/
  pagination/              Helper paginasi (per page / per index)
  response/                Standar JSON response envelope
Dockerfile                 Multi-stage production image (non-root)
docker-compose.yml         Stack API + PostgreSQL + Redis
Makefile                   Shortcut command (run, build, test, tidy, up)
.env.example               Template environment variables
```

---

## Cara Menambah Module Baru

Misalkan Anda ingin membuat fitur **`product`** (berisi CRUD produk):

### 1. Buat folder module di `internal/modules/product/`

Pilih struktur sesuai ukuran module:
- **Module standar (ringkas):**
  ```
  internal/modules/product/
    dto.go
    handler.go
    model.go
    repository.go
    service.go
  ```
- **Module besar/kompleks:** Jika `repository.go` atau `service.go` mulai terlalu panjang, pecah menjadi sub-folder `repositories/` dan/atau `services/`:
  ```
  internal/modules/product/
    dto.go
    handler.go
    model.go
    repositories/
      product_repository.go
      variant_repository.go
    services/
      product_service.go
      pricing_service.go
  ```

#### a. `model.go`
```go
package product

import "github.com/mofach/gin-gonic/internal/database"

type Product struct {
	database.Model
	database.SoftDeletes // comment baris ini jika ingin hard delete
	Name  string `gorm:"size:255;not null"`
	Price int64  `gorm:"not null"`
}
```

#### b. `dto.go`
```go
package product

type CreateRequest struct {
	Name  string `json:"name" binding:"required,max=255"`
	Price int64  `json:"price" binding:"required,gt=0"`
}

type ProductResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}
```

#### c. `repository.go` (atau di dalam `repositories/`)
```go
package product // atau package repositories jika dipisah ke folder repositories/

import "gorm.io/gorm"

type Repository interface {
	Create(p *Product) error
	List(offset, limit int) ([]Product, int64, error)
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db} }

func (r *repository) Create(p *Product) error { return r.db.Create(p).Error }

func (r *repository) List(offset, limit int) ([]Product, int64, error) {
	var total int64
	if err := r.db.Model(&Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []Product
	err := r.db.Order("id DESC").Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}
```

#### d. `service.go` (atau di dalam `services/`)
Inject hanya infrastruktur yang dibutuhkan (`Repository`, `cache.Cache`, `storage.Storage`, `mail.Mailer`):
```go
package product // atau package services jika dipisah ke folder services/

import "github.com/mofach/gin-gonic/pkg/pagination"

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }

func (s *Service) Create(req CreateRequest) (*Product, error) {
	p := &Product{Name: req.Name, Price: req.Price}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) List(p pagination.Params) ([]Product, int64, error) {
	return s.repo.List(p.Offset, p.Limit)
}
```

#### e. `handler.go`
```go
package product

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mofach/gin-gonic/pkg/pagination"
	"github.com/mofach/gin-gonic/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc} }

func (h *Handler) List(c *gin.Context) {
	p, err := pagination.Parse(c)
	if err != nil {
		response.Send(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	items, total, err := h.svc.List(p)
	if err != nil {
		response.Send(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	response.Paginated(c, "products retrieved", items, p.Meta(total))
}
```

### 2. Buat 1 file route di `internal/routes/product_routes.go`

Setiap folder module punya **1 file route** di `internal/routes/` untuk merakit dependensi (`repository` → `service` → `handler`) dan mendaftarkan endpoint-nya:

```go
package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/cache"
	"github.com/mofach/gin-gonic/internal/config"
	"github.com/mofach/gin-gonic/internal/mail"
	"github.com/mofach/gin-gonic/internal/modules/product"
	"github.com/mofach/gin-gonic/internal/storage"
)

func registerProductRoutes(api *gin.RouterGroup, db *gorm.DB, _ storage.Storage, _ mail.Mailer, _ cache.Cache, _ *config.Config) {
	repo := product.NewRepository(db)
	svc := product.NewService(repo)
	h := product.NewHandler(svc)

	g := api.Group("/products")
	g.GET("", h.List)
	// contoh pakai middleware auth:
	// g.POST("", middleware.Auth(myValidator), h.Create)
}
```

### 3. Daftarkan Module di `routes.go` dan `database.go`

1. Panggil di [internal/routes/routes.go](file:///d:/gin-gonic/internal/routes/routes.go):
   ```go
   registerProductRoutes(api, db, st, mailer, cch, cfg)
   ```
2. Tambahkan model di `Models()` pada [internal/database/database.go](file:///d:/gin-gonic/internal/database/database.go):
   ```go
   m = append(m, &product.Product{})
   ```

---

## Panduan Singkat Fitur Infrastruktur

### Database (`DB_CONNECTION`)
Opsi: `sqlite` (default) | `mysql` | `postgres` | `sqlserver`.
Atur `DB_AUTO_MIGRATE=true` untuk auto-migrate saat startup, dan `DB_DEBUG=true` untuk mencetak query SQL.

### Storage (`STORAGE_DISK`)
Opsi: `local` (default) | `s3` (AWS S3, MinIO, Cloudflare R2, dll.).
```go
_ = st.Put(ctx, "avatars/a.png", fileReader, size, "image/png")
publicURL := st.URL("avatars/a.png")
signedURL, _ := st.PresignedURL(ctx, "private/doc.pdf", 15*time.Minute)
```

### Mail / SMTP (`MAIL_MAILER`)
Opsi: `log` (default, cetak ke terminal) | `smtp` (`none` | `tls` | `ssl` | `starttls`).
```go
_ = mailer.Send(ctx, mail.Message{
    To:      []string{"user@example.com"},
    Subject: "Halo",
    Body:    "<h1>Selamat datang</h1>",
    IsHTML:  true,
})
```

### Cache (`CACHE_DRIVER`)
Opsi: `otter` (default) | `ristretto` | `redis` | `valkey` | `memcached`.
```go
_ = cache.SetJSON(ctx, cch, "product:1", prod, 5*time.Minute)
prod, err := cache.GetJSON[product.Product](ctx, cch, "product:1")
if errors.Is(err, cache.ErrNotFound) { /* cache miss */ }
```

### Middleware (`internal/middleware`)
- Global aktif di [internal/server/server.go](file:///d:/gin-gonic/internal/server/server.go): `RequestID()`, `Logger()`, `Recovery()`, `CORS(cfg.Server.CORSAllowedOrigins)`.
- Opsional per-route / global: `RateLimit(rps, burst)` dan `Auth(validator)`.

### Standar Response & Paginasi
Format JSON seragam untuk semua endpoint:
```json
{
  "code": 200,
  "status": "OK",
  "message": "products retrieved",
  "time": "2026-11-30T14:49:54+07:00",
  "data": [],
  "pagination": {
    "current_page": 1,
    "per_page": 10,
    "total_items": 25,
    "total_pages": 3,
    "page": 1,
    "limit": 10
  }
}
```
- **Per page:** `?page=2&limit=10` → mengembalikan field `"page": 2`.
- **Per index:** `?start=10&limit=10` → mengembalikan field `"start": 10` (`current_page = start/limit + 1`).
- **Health check:** `GET /health`.
