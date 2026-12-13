// Package media stores public images and private medical reports in Cloudflare
// R2, or any storage with an S3-compatible API, and builds the addresses they are
// served from.
package media

import (
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// Config holds the storage settings.
type Config struct {
	Endpoint        string // The S3 API, such as https://<account>.r2.cloudflarestorage.com.
	AccessKeyID     string
	SecretAccessKey string
	ImagesBucket    string
	ImagesURL       string // Where ImagesBucket is served publicly, without a trailing slash.
	ResizeImages    bool   // Serve smaller copies through Cloudflare Images.
	ReportsBucket   string // Private: files are reached only through signed links.
}

// Service manages stored files and their records.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	logger  *slog.Logger
	s3      *s3.Client
	presign *s3.PresignClient
	cfg     Config
}

// NewService returns a Service. It does not connect until it is used.
func NewService(pool *pgxpool.Pool, logger *slog.Logger, cfg Config) *Service {
	client := s3.New(s3.Options{
		Region:       "auto", // R2 ignores it, but the client requires one.
		BaseEndpoint: aws.String(cfg.Endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		UsePathStyle: true,
		// R2 rejects some of the checksums the client would otherwise add.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})

	return &Service{
		pool:    pool,
		queries: db.New(pool),
		logger:  logger,
		s3:      client,
		presign: s3.NewPresignClient(client),
		cfg:     cfg,
	}
}
