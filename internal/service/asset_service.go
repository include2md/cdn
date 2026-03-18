package service

import (
	"context"
	"io"
	"time"
)

type ObjectMeta struct {
	Size         int64
	ETag         string
	ContentType  string
	LastModified time.Time
}

type Storage interface {
	Stat(ctx context.Context, key string) (ObjectMeta, error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

type AssetService struct {
	store Storage
}

func NewAssetService(store Storage) *AssetService {
	return &AssetService{store: store}
}

func (s *AssetService) Stat(ctx context.Context, key string) (ObjectMeta, error) {
	return s.store.Stat(ctx, key)
}

func (s *AssetService) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.store.Get(ctx, key)
}
