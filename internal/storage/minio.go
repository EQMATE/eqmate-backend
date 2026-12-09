
package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/EQMATE/eqmate-backend/internal/config"
)

type MinIOStorage struct {
	client *minio.Client
	bucket string
}

func NewMinIOStorage(cfg config.MinIOConfig) (*MinIOStorage, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(
			cfg.AccessKey,
			cfg.SecretKey,
			"",
		),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}

	exists, err := client.BucketExists(context.Background(), cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check MinIO bucket %q: %w", cfg.Bucket, err)
	}

	if !exists {
		return nil, fmt.Errorf("MinIO bucket %q does not exist", cfg.Bucket)
	}

	return &MinIOStorage{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

// Upload uploads a file to the configured MinIO bucket.
func (s *MinIOStorage) Upload(
	ctx context.Context,
	objectKey string,
	file io.Reader,
	size int64,
	contentType string,
) (minio.UploadInfo, error) {
	if objectKey == "" {
		return minio.UploadInfo{}, fmt.Errorf("object key is required")
	}

	if file == nil {
		return minio.UploadInfo{}, fmt.Errorf("file is required")
	}

	if size < 0 {
		return minio.UploadInfo{}, fmt.Errorf("file size cannot be negative")
	}

	info, err := s.client.PutObject(
		ctx,
		s.bucket,
		objectKey,
		file,
		size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)
	if err != nil {
		return minio.UploadInfo{}, fmt.Errorf("upload object %q: %w", objectKey, err)
	}

	return info, nil
}
