package config

// Storage holds configuration for file & object storage.
// Driver options: "local" (harddisk lokal) | "s3" (AWS S3, MinIO, Cloudflare R2, dll.)
type Storage struct {
	Driver string `envconfig:"STORAGE_DISK" default:"local" validate:"oneof=local s3"`

	// Local driver configuration
	LocalRoot string `envconfig:"STORAGE_LOCAL_ROOT" default:"./storage/uploads"`
	BaseURL   string `envconfig:"STORAGE_BASE_URL" default:"http://localhost:8080/storage"`

	// S3-compatible driver configuration (AWS S3, MinIO, Cloudflare R2, Wasabi, etc.)
	S3Endpoint     string `envconfig:"STORAGE_S3_ENDPOINT"` // Kosongkan untuk AWS asli, isi URL untuk MinIO / R2
	S3Region       string `envconfig:"STORAGE_S3_REGION" default:"us-east-1"`
	S3Bucket       string `envconfig:"STORAGE_S3_BUCKET" default:"app"`
	S3AccessKey    string `envconfig:"STORAGE_S3_ACCESS_KEY"`
	S3SecretKey    string `envconfig:"STORAGE_S3_SECRET_KEY"`
	S3UsePathStyle bool   `envconfig:"STORAGE_S3_USE_PATH_STYLE" default:"false"` // true untuk MinIO / LocalStack
	S3PublicURL    string `envconfig:"STORAGE_S3_PUBLIC_URL"`                     // Optional CDN / bucket custom domain
}
