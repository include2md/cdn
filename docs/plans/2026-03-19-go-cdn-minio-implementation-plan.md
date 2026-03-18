# Go CDN MinIO Asset Proxy Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 建立可本地啟動的 Go 靜態資源代理服務，提供 `/assets/*`，由 CDN 模擬層回源 MinIO 並具備快取與 conditional request 行為。

**Architecture:** 使用 `net/http` 實作單一 asset-server，經 service 層存取 MinIO。Nginx 扮演 CDN，快取 `/assets/*` 並代理到 asset-server。MinIO-init 容器自動準備 bucket 與測試資源。

**Tech Stack:** Go 1.23、`github.com/minio/minio-go/v7`、Docker Compose、Nginx、MinIO。

---

### Task 1: 初始化 Go 專案與設定模組

**Files:**
- Create: `go.mod`
- Create: `cmd/asset-server/main.go`
- Create: `internal/config/config.go`

**Step 1: Write the failing test**
- Create: `internal/config/config_test.go`
- 測試 `Load()` 在關鍵環境變數缺失時回傳錯誤。

**Step 2: Run test to verify it fails**
Run: `go test ./internal/config -v`
Expected: FAIL（`Load` 尚未實作）

**Step 3: Write minimal implementation**
- 實作 `Load()` 讀取 `HTTP_ADDR`, `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, `MINIO_KEY_PREFIX`, `MINIO_SECURE`。
- 在 `main.go` 先完成 config 載入與 HTTP server scaffold。

**Step 4: Run test to verify it passes**
Run: `go test ./internal/config -v`
Expected: PASS

**Step 5: Commit**
```bash
git add go.mod cmd/asset-server/main.go internal/config/config.go internal/config/config_test.go
git commit -m "feat: bootstrap asset server config loading"
```

### Task 2: 建立 MinIO client 與 service 抽象

**Files:**
- Create: `internal/minio/client.go`
- Create: `internal/service/asset_service.go`
- Create: `internal/service/asset_service_test.go`

**Step 1: Write the failing test**
- 在 `asset_service_test.go` 驗證 `Stat` / `Get` 會把 key 與 context 傳給底層 storage 介面。

**Step 2: Run test to verify it fails**
Run: `go test ./internal/service -v`
Expected: FAIL（service 未實作）

**Step 3: Write minimal implementation**
- 定義 `ObjectMeta`、`Storage` 介面與 `AssetService`。
- 實作 `Stat(ctx, key)`、`Get(ctx, key)`。
- `internal/minio/client.go` 提供 production storage adapter（包 `StatObject`/`GetObject`）。

**Step 4: Run test to verify it passes**
Run: `go test ./internal/service -v`
Expected: PASS

**Step 5: Commit**
```bash
git add internal/minio/client.go internal/service/asset_service.go internal/service/asset_service_test.go
git commit -m "feat: add minio-backed asset service"
```

### Task 3: 實作 cache 與 ETag 工具函式

**Files:**
- Create: `internal/httpx/cache.go`
- Create: `internal/httpx/cache_test.go`

**Step 1: Write the failing test**
- 測試 `IsFingerprinted` 對 `app.8f3c1d.js` 為 true、`app.js` 為 false。
- 測試 `MatchETag` 對一般與 weak etag 比對結果。

**Step 2: Run test to verify it fails**
Run: `go test ./internal/httpx -v`
Expected: FAIL

**Step 3: Write minimal implementation**
- 實作 `IsFingerprinted(name string) bool`
- 實作 `MatchETag(headerValue, etag string) bool`

**Step 4: Run test to verify it passes**
Run: `go test ./internal/httpx -v`
Expected: PASS

**Step 5: Commit**
```bash
git add internal/httpx/cache.go internal/httpx/cache_test.go
git commit -m "feat: add cache utility helpers"
```

### Task 4: 實作 `/assets/*` handler

**Files:**
- Create: `internal/handler/assets.go`
- Create: `internal/handler/assets_test.go`
- Modify: `cmd/asset-server/main.go`

**Step 1: Write the failing test**
- 測試只允許 `GET/HEAD`，其他回 `405`。
- 測試 path sanitize 與 traversal。
- 測試 `If-None-Match` / `If-Modified-Since` 回 `304`。
- 測試 headers 與 cache policy。
- 測試 not found / internal error mapping。

**Step 2: Run test to verify it fails**
Run: `go test ./internal/handler -v`
Expected: FAIL

**Step 3: Write minimal implementation**
- 實作 handler 與 key 映射。
- 實作 mime fallback 與 headers 設定。
- `main.go` 綁定 route `"/assets/"`。

**Step 4: Run test to verify it passes**
Run: `go test ./internal/handler -v`
Expected: PASS

**Step 5: Commit**
```bash
git add internal/handler/assets.go internal/handler/assets_test.go cmd/asset-server/main.go
git commit -m "feat: implement assets proxy handler"
```

### Task 5: Docker 化與本地部署

**Files:**
- Create: `deploy/Dockerfile`
- Create: `deploy/nginx/cdn.conf`
- Create: `docker-compose.yml`
- Create: `deploy/minio/init.sh`
- Create: `deploy/minio/sample-assets/app.8f3c1d.js`
- Create: `deploy/minio/sample-assets/style.4c8a10.css`
- Create: `deploy/minio/sample-assets/logo.a91d22.svg`

**Step 1: Write the failing test**
- 建立整合檢查腳本 `scripts/smoke.sh`，先驗證在未啟動 compose 時請求失敗。

**Step 2: Run test to verify it fails**
Run: `bash scripts/smoke.sh`
Expected: FAIL（服務尚未啟動）

**Step 3: Write minimal implementation**
- 建置 Go image。
- Nginx 設定 proxy cache。
- MinIO init 腳本建立 bucket 並上傳 sample assets。

**Step 4: Run test to verify it passes**
Run: `docker compose up --build -d && bash scripts/smoke.sh`
Expected: PASS（可透過 CDN 取到資源，含快取相關 header）

**Step 5: Commit**
```bash
git add deploy/Dockerfile deploy/nginx/cdn.conf docker-compose.yml deploy/minio/init.sh deploy/minio/sample-assets scripts/smoke.sh
git commit -m "feat: add docker compose stack for local testing"
```

### Task 6: README 與收尾驗證

**Files:**
- Create: `README.md`

**Step 1: Write the failing test**
- 列出 README 必要段落清單（環境變數、啟動、測試、驗證 URL），逐項檢查缺失。

**Step 2: Run test to verify it fails**
Run: `rg -n "HTTP_ADDR|docker compose up|/assets/|If-None-Match|MINIO_BUCKET" README.md`
Expected: FAIL（README 尚未完整）

**Step 3: Write minimal implementation**
- 撰寫快速啟動、API 說明、環境變數、compose 拓樸、驗證範例。

**Step 4: Run test to verify it passes**
Run: `go test ./... && docker compose ps`
Expected: PASS（單元測試綠燈，容器健康）

**Step 5: Commit**
```bash
git add README.md
git commit -m "docs: add usage and local deployment guide"
```
