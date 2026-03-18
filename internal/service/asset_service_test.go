package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type fakeStorage struct {
	statKey string
	getKey  string
	meta    ObjectMeta
	rc      io.ReadCloser
	err     error
}

func (f *fakeStorage) Stat(ctx context.Context, key string) (ObjectMeta, error) {
	f.statKey = key
	if f.err != nil {
		return ObjectMeta{}, f.err
	}
	return f.meta, nil
}

func (f *fakeStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	f.getKey = key
	if f.err != nil {
		return nil, f.err
	}
	return f.rc, nil
}

func TestAssetServiceStat(t *testing.T) {
	store := &fakeStorage{meta: ObjectMeta{Size: 9, ETag: "abc", LastModified: time.Now()}}
	svc := NewAssetService(store)

	meta, err := svc.Stat(context.Background(), "assets/app.js")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if meta.ETag != "abc" {
		t.Fatalf("meta.ETag = %q, want abc", meta.ETag)
	}
	if store.statKey != "assets/app.js" {
		t.Fatalf("stat key = %q", store.statKey)
	}
}

func TestAssetServiceGet(t *testing.T) {
	store := &fakeStorage{rc: io.NopCloser(strings.NewReader("hello"))}
	svc := NewAssetService(store)

	rc, err := svc.Get(context.Background(), "assets/app.js")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	defer rc.Close()

	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(b) != "hello" {
		t.Fatalf("body = %q, want hello", string(b))
	}
	if store.getKey != "assets/app.js" {
		t.Fatalf("get key = %q", store.getKey)
	}
}

func TestAssetServiceErrorPassThrough(t *testing.T) {
	store := &fakeStorage{err: errors.New("boom")}
	svc := NewAssetService(store)

	_, err := svc.Stat(context.Background(), "assets/miss.js")
	if err == nil {
		t.Fatalf("expected error")
	}
}
