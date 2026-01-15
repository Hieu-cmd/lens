package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
)

// S3Adapter uploads files to S3-compatible storage
type S3Adapter struct {
	client        *s3.Client
	bucket        string
	region        string
	publicURLBase string
}

// NewS3Adapter creates a new S3Adapter
func NewS3Adapter(cfg config.S3Config) (*S3Adapter, error) {
	if cfg.Bucket == "" || cfg.Region == "" {
		return nil, domain.ErrStorageNotConfigured
	}

	// Build AWS config
	creds := credentials.NewStaticCredentialsProvider(
		cfg.AccessKeyID,
		cfg.SecretAccessKey,
		"",
	)

	client := s3.New(s3.Options{
		Region:      cfg.Region,
		Credentials: creds,
	})

	return &S3Adapter{
		client:        client,
		bucket:        cfg.Bucket,
		region:        cfg.Region,
		publicURLBase: cfg.PublicURLBase,
	}, nil
}

// Upload uploads file to S3
func (a *S3Adapter) Upload(ctx context.Context, filePath, key string) (*domain.UploadResult, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Determine content type
	contentType := "application/octet-stream"
	ext := filepath.Ext(filePath)
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".jpeg", ".jpg":
		contentType = "image/jpeg"
	}

	_, err = a.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(a.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUploadFailed, err)
	}

	// Generate URL
	var url string
	if a.publicURLBase != "" {
		url = fmt.Sprintf("%s/%s", a.publicURLBase, key)
	} else {
		url = fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", a.bucket, a.region, key)
	}

	return &domain.UploadResult{
		URL:    url,
		Key:    key,
		Bucket: a.bucket,
	}, nil
}

// IsConfigured returns true if S3 is properly configured
func (a *S3Adapter) IsConfigured() bool {
	return a.bucket != "" && a.client != nil
}

var _ domain.StorageProvider = (*S3Adapter)(nil)
