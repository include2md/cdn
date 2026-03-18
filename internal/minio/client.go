package minio

import (
	"context"
	"errors"
	"io"

	"cdn/internal/config"
	"cdn/internal/service"
	minioSDK "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Storage struct {
	client *minioSDK.Client
	bucket string
}

func NewClient(cfg config.Config) (*Storage, error) {
	client, err := minioSDK.New(cfg.MinIOEndpoint, &minioSDK.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOSecure,
	})
	if err != nil {
		return nil, err
	}
	return &Storage{client: client, bucket: cfg.MinIOBucket}, nil
}

func (s *Storage) Stat(ctx context.Context, key string) (service.ObjectMeta, error) {
	info, err := s.client.StatObject(ctx, s.bucket, key, minioSDK.StatObjectOptions{})
	if err != nil {
		if isNotFound(err) {
			return service.ObjectMeta{}, service.ErrNotFound
		}
		return service.ObjectMeta{}, err
	}
	return service.ObjectMeta{
		Size:         info.Size,
		ETag:         info.ETag,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
	}, nil
}

func (s *Storage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minioSDK.GetObjectOptions{})
	if err != nil {
		if isNotFound(err) {
			return nil, service.ErrNotFound
		}
		return nil, err
	}
	return obj, nil
}

func isNotFound(err error) bool {
	var resp minioSDK.ErrorResponse
	if errors.As(err, &resp) {
		return resp.Code == "NoSuchKey" || resp.Code == "NoSuchBucket"
	}
	return false
}
