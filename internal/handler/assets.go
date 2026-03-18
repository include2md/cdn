package handler

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"cdn/internal/httpx"
	"cdn/internal/service"
)

type AssetReader interface {
	Stat(ctx context.Context, key string) (service.ObjectMeta, error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

type AssetHandler struct {
	reader    AssetReader
	keyPrefix string
}

func NewAssetHandler(reader AssetReader, keyPrefix string) *AssetHandler {
	return &AssetHandler{reader: reader, keyPrefix: normalizePrefix(keyPrefix)}
}

func (h *AssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key, ok := h.assetKeyFromPath(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	meta, err := h.reader.Stat(r.Context(), key)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	etag := strings.Trim(meta.ETag, "\"")
	lastModified := meta.LastModified.UTC().Truncate(time.Second)
	w.Header().Set("ETag", "\""+etag+"\"")
	w.Header().Set("Last-Modified", lastModified.Format(http.TimeFormat))

	if inm := r.Header.Get("If-None-Match"); inm != "" && httpx.MatchETag(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if ims := r.Header.Get("If-Modified-Since"); ims != "" {
		if t, perr := http.ParseTime(ims); perr == nil && !lastModified.After(t) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	w.Header().Set("Content-Type", contentType(meta.ContentType, key))
	w.Header().Set("Content-Length", strconv.FormatInt(meta.Size, 10))
	if httpx.IsFingerprinted(path.Base(key)) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}

	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}

	rc, err := h.reader.Get(r.Context(), key)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	defer rc.Close()

	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (h *AssetHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, service.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (h *AssetHandler) assetKeyFromPath(p string) (string, bool) {
	if !strings.HasPrefix(p, "/assets/") {
		return "", false
	}
	rel := strings.TrimPrefix(p, "/assets/")
	for _, seg := range strings.Split(rel, "/") {
		if seg == ".." {
			return "", false
		}
	}
	cleaned := path.Clean("/" + rel)
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "" || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return h.keyPrefix + cleaned, true
}

func normalizePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return ""
	}
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		return ""
	}
	return prefix + "/"
}

func contentType(src, key string) string {
	if src != "" && src != "application/octet-stream" {
		return src
	}
	ext := strings.ToLower(path.Ext(key))
	switch ext {
	case ".js":
		return "application/javascript"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	case ".map":
		return "application/json"
	}
	if ext != "" {
		if guessed := mime.TypeByExtension(ext); guessed != "" {
			return guessed
		}
	}
	return "application/octet-stream"
}
