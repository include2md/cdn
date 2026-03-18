# Go CDN MinIO Asset Proxy Design

## Goal
在本地提供可運行的 `CDN -> Go -> MinIO` 鏈路，Go 只負責 `/assets/*` 靜態資源代理，並具備正確快取與 conditional request 行為。

## Architecture
- Browser 請求 `http://localhost/assets/...`
- Nginx 作為 CDN 模擬層，快取 `/assets/*` 並回源到 Go asset-server
- Go asset-server 將 `/assets/<file>` 映射到 MinIO `assets/<file>`
- MinIO 儲存實際靜態資源檔案

## Scope
- 實作 `GET/HEAD /assets/*`
- Path sanitize 防 traversal
- MinIO `StatObject` + `GetObject`
- 回應 headers：`Content-Type`, `Content-Length`, `Cache-Control`, `ETag`, `Last-Modified`
- 支援 `If-None-Match`, `If-Modified-Since`
- docker-compose 一次啟動 `minio`, `minio-init`, `asset-server`, `cdn`

## Non-goals
- 預壓縮 `.br/.gz`
- Range request
- 觀測系統深度整合

## Project Structure
- `cmd/asset-server/main.go`
- `internal/config/config.go`
- `internal/minio/client.go`
- `internal/service/asset_service.go`
- `internal/handler/assets.go`
- `internal/httpx/cache.go`
- `deploy/Dockerfile`
- `deploy/nginx/cdn.conf`
- `docker-compose.yml`
- `README.md`

## API Behavior
- 允許方法：`GET`, `HEAD`
- 路徑：`/assets/*`
- 指紋檔名快取：`public, max-age=31536000, immutable`
- 非指紋檔名快取：`public, max-age=300`
- 錯誤碼：`404`, `405`, `500`

## Testing Strategy
- handler 單元測試覆蓋 method、sanitization、cache policy、conditional request、404/500
- 本地手動驗證 CDN MISS/HIT 與 304

## Local Deployment
- `docker compose up --build`
- `minio-init` 自動建立 bucket 並上傳示例檔案到 `assets/`
