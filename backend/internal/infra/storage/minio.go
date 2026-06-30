package storage

import (
	"bytes"
	"context"
	"fmt"

	"github.com/job-match/backend/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOClient struct {
	client *minio.Client
	cfg    config.MinIOConfig
}

func NewMinIO(cfg config.MinIOConfig) (*MinIOClient, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio init: %w", err)
	}

	client := &MinIOClient{client: mc, cfg: cfg}
	if err := client.ensureBuckets(context.Background()); err != nil {
		return nil, err
	}

	return client, nil
}

func (m *MinIOClient) ensureBuckets(ctx context.Context) error {
	buckets := []string{m.cfg.BucketAvatars}
	for _, bucket := range buckets {
		exists, err := m.client.BucketExists(ctx, bucket)
		if err != nil {
			return fmt.Errorf("check bucket %s: %w", bucket, err)
		}
		if !exists {
			if err := m.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
				return fmt.Errorf("create bucket %s: %w", bucket, err)
			}
		}
	}
	return nil
}

func (m *MinIOClient) UploadAvatar(ctx context.Context, objectName string, data []byte, contentType string) (string, error) {
	_, err := m.client.PutObject(ctx, m.cfg.BucketAvatars, objectName,
		bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return "", fmt.Errorf("upload avatar: %w", err)
	}

	return fmt.Sprintf("/%s/%s", m.cfg.BucketAvatars, objectName), nil
}
