package infrastructure

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyendpoints "github.com/aws/smithy-go/endpoints"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// S3Config configures S3-compatible storage
type S3Config struct {
	Endpoint        string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
	PublicURLBase   string // For direct public URLs (e.g., R2 public subdomain)
}

// S3Adapter implements StorageProvider for S3-compatible storage
type S3Adapter struct {
	client        *s3.Client
	publicURLBase string
	region        string // For auto-generating AWS S3 URLs
}

type customResolver struct {
	endpoint string
}

func (r *customResolver) ResolveEndpoint(ctx context.Context, params s3.EndpointParameters) (smithyendpoints.Endpoint, error) {
	uri, err := url.Parse(r.endpoint)
	if err != nil {
		return smithyendpoints.Endpoint{}, err
	}
	return smithyendpoints.Endpoint{URI: *uri}, nil
}

// NewS3Adapter creates a new S3Adapter
func NewS3Adapter(cfg S3Config) (*S3Adapter, error) {
	region := cfg.Region
	// For AWS S3 (no custom endpoint), region must be valid
	if cfg.Endpoint == "" && (region == "" || region == "auto") {
		region = "us-east-1" // Default to us-east-1 for AWS S3
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
		config.WithCredentialsProvider(
			aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
				return aws.Credentials{
					AccessKeyID:     cfg.AccessKeyID,
					SecretAccessKey: cfg.SecretAccessKey,
				}, nil
			}),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			// Use custom endpoint resolver for S3-compatible storage (R2, MinIO, etc.)
			o.EndpointResolverV2 = &customResolver{endpoint: cfg.Endpoint}
		} else {
			// For native AWS S3, explicitly set the base endpoint
			baseEndpoint := fmt.Sprintf("https://s3.%s.amazonaws.com", region)
			o.BaseEndpoint = aws.String(baseEndpoint)
		}
		if cfg.UsePathStyle {
			o.UsePathStyle = true
		}
	})

	return &S3Adapter{
		client:        client,
		publicURLBase: cfg.PublicURLBase,
		region:        region, // Use resolved region, not original config value
	}, nil
}

// Upload uploads data to S3 and returns public URL if configured
func (s *S3Adapter) Upload(ctx context.Context, bucket, key string, data []byte) (*domain.UploadResult, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(data),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUploadFailed, err)
	}

	// Construct public URL
	var publicURL string
	if s.publicURLBase != "" {
		publicURL = strings.TrimSuffix(s.publicURLBase, "/") + "/" + key
	} else if s.region != "" {
		// Auto-generate AWS S3 public URL: https://<bucket>.s3.<region>.amazonaws.com/<key>
		publicURL = fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucket, s.region, key)
	}

	return &domain.UploadResult{
		Bucket: bucket,
		Key:    key,
		URL:    publicURL,
	}, nil
}

// GeneratePresignedURL generates a temporary access URL
func (s *S3Adapter) GeneratePresignedURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) {
	presigner := s3.NewPresignClient(s.client)
	req, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expiry
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return req.URL, nil
}

// Delete removes an object from S3
func (s *S3Adapter) Delete(ctx context.Context, bucket, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}
