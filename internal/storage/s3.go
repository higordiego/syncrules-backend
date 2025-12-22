package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/syncrules/backend/internal/observability"
	"go.uber.org/zap"
)

// S3Storage implements Storage interface for AWS S3 storage
type S3Storage struct {
	bucket   string
	region   string
	uploader *s3manager.Uploader
	svc      *s3.S3
}

// NewS3Storage creates a new S3 storage instance
func NewS3Storage(region, bucket, accessKeyID, secretAccessKey string) (*S3Storage, error) {
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKeyID,
			secretAccessKey,
			"",
		),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %w", err)
	}

	uploader := s3manager.NewUploader(sess)
	svc := s3.New(sess)

	if observability.Logger != nil {
		observability.Logger.Info("S3 storage initialized",
			zap.String("region", region),
			zap.String("bucket", bucket),
		)
	}

	return &S3Storage{
		bucket:   bucket,
		region:   region,
		uploader: uploader,
		svc:      svc,
	}, nil
}

// Upload uploads a file to S3
func (s *S3Storage) Upload(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	_, err := s.uploader.UploadWithContext(ctx, &s3manager.UploadInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        reader,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Return S3 URL
	url := fmt.Sprintf("s3://%s/%s", s.bucket, key)
	return url, nil
}

// Download downloads a file from S3
func (s *S3Storage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	result, err := s.svc.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to download from S3: %w", err)
	}

	return result.Body, nil
}

// Delete deletes a file from S3
func (s *S3Storage) Delete(ctx context.Context, key string) error {
	_, err := s.svc.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}

// Exists checks if a file exists in S3
func (s *S3Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.svc.HeadObjectWithContext(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// Check if it's a "not found" error (S3 returns 404)
		// AWS SDK v1 doesn't have NoSuchKey type, check status code instead
		if awsErr, ok := err.(interface {
			StatusCode() int
		}); ok && awsErr.StatusCode() == 404 {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file in S3: %w", err)
	}

	return true, nil
}

// GetURL returns the S3 URL for a file
func (s *S3Storage) GetURL(ctx context.Context, key string) (string, error) {
	// Generate presigned URL (valid for 1 hour)
	req, _ := s.svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	url, err := req.Presign(3600) // 1 hour
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return url, nil
}

