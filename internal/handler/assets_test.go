package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cdn/internal/service"
)

type fakeReader struct {
	meta      service.ObjectMeta
	body      string
	statErr   error
	getErr    error
	statCalls int
	getCalls  int
}

func (f *fakeReader) Stat(ctx context.Context, key string) (service.ObjectMeta, error) {
	f.statCalls++
	if f.statErr != nil {
		return service.ObjectMeta{}, f.statErr
	}
	return f.meta, nil
}

func (f *fakeReader) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	f.getCalls++
	if f.getErr != nil {
		return nil, f.getErr
	}
	return io.NopCloser(strings.NewReader(f.body)), nil
}

func TestMethodNotAllowed(t *testing.T) {
	h := NewAssetHandler(&fakeReader{}, "assets/")
	r := httptest.NewRequest(http.MethodPost, "/assets/app.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", w.Code)
	}
}

func TestPathTraversalBlocked(t *testing.T) {
	h := NewAssetHandler(&fakeReader{}, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/../../etc/passwd", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestGetSetsHeadersAndBody(t *testing.T) {
	lm := time.Date(2026, 3, 19, 10, 0, 0, 0, time.UTC)
	f := &fakeReader{meta: service.ObjectMeta{Size: 5, ETag: "abc123", ContentType: "application/javascript", LastModified: lm}, body: "hello"}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/app.8f3c1d.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("cache-control = %q", got)
	}
	if got := w.Header().Get("ETag"); got != "\"abc123\"" {
		t.Fatalf("etag = %q", got)
	}
	if body := w.Body.String(); body != "hello" {
		t.Fatalf("body = %q", body)
	}
}

func TestNonFingerprintCachePolicy(t *testing.T) {
	f := &fakeReader{meta: service.ObjectMeta{Size: 5, ETag: "abc123", LastModified: time.Now()}, body: "hello"}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("cache-control = %q", got)
	}
}

func TestIfNoneMatchReturns304(t *testing.T) {
	f := &fakeReader{meta: service.ObjectMeta{Size: 5, ETag: "abc123", LastModified: time.Now()}, body: "hello"}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/app.8f3c1d.js", nil)
	r.Header.Set("If-None-Match", "\"abc123\"")
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", w.Code)
	}
	if f.getCalls != 0 {
		t.Fatalf("getCalls = %d, want 0", f.getCalls)
	}
}

func TestIfModifiedSinceReturns304(t *testing.T) {
	lm := time.Date(2026, 3, 19, 10, 0, 0, 0, time.UTC)
	f := &fakeReader{meta: service.ObjectMeta{Size: 5, ETag: "abc123", LastModified: lm}, body: "hello"}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/app.8f3c1d.js", nil)
	r.Header.Set("If-Modified-Since", lm.Format(http.TimeFormat))
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", w.Code)
	}
}

func TestNotFoundMaps404(t *testing.T) {
	f := &fakeReader{statErr: service.ErrNotFound}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestStatInternalErrorMaps500(t *testing.T) {
	f := &fakeReader{statErr: errors.New("boom")}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

func TestHeadDoesNotReadBody(t *testing.T) {
	f := &fakeReader{meta: service.ObjectMeta{Size: 5, ETag: "abc123", LastModified: time.Now()}}
	h := NewAssetHandler(f, "assets/")
	r := httptest.NewRequest(http.MethodHead, "/assets/app.js", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if f.getCalls != 0 {
		t.Fatalf("getCalls = %d, want 0", f.getCalls)
	}
}
