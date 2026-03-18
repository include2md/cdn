# Go CDN MinIO Asset Proxy

本專案實作文件中的第一版架構：

```text
Browser -> CDN(Nginx) -> Go asset-server -> MinIO
```

## 功能

- `GET /assets/*`
- `HEAD /assets/*`
- path sanitize（阻擋 path traversal）
- MinIO `StatObject` + `GetObject`
- 回傳 `Content-Type` `Content-Length` `ETag` `Last-Modified` `Cache-Control`
- 支援 `If-None-Match` 與 `If-Modified-Since`（命中回 `304`）

## 專案結構

```text
cmd/asset-server/main.go
internal/config
internal/minio
internal/service
internal/httpx
internal/handler
deploy/
docker-compose.yml
```

## 環境變數

- `HTTP_ADDR`（預設 `:8080`）
- `MINIO_ENDPOINT`（必填，例如 `minio:9000`）
- `MINIO_ACCESS_KEY`（必填）
- `MINIO_SECRET_KEY`（必填）
- `MINIO_SECURE`（預設 `false`）
- `MINIO_BUCKET`（必填，預設 compose 使用 `frontend-assets`）
- `MINIO_KEY_PREFIX`（預設 `assets/`）
- `READ_TIMEOUT`（預設 `5s`）
- `WRITE_TIMEOUT`（預設 `60s`）
- `IDLE_TIMEOUT`（預設 `60s`）

## 本地啟動

```bash
docker compose up --build -d
```

服務：
- CDN: `http://localhost`
- MinIO API: `http://localhost:9000`
- MinIO Console: `http://localhost:9001`（帳號密碼 `minioadmin` / `minioadmin`）

`minio-init` 會自動：
- 建立 bucket `frontend-assets`
- 上傳示例檔到 `assets/`：
  - `app.8f3c1d.js`
  - `style.4c8a10.css`
  - `logo.a91d22.svg`

## 驗證

```bash
bash scripts/smoke.sh
```

## 純本地 HTML+JS 測試頁

測試頁位置：
- `test/index.html`
- `test/app.js`

### 啟動方式

先確保後端鏈路已啟動：

```bash
docker compose up --build -d
```

再用本地靜態伺服器開測試頁（避免 `file://` 的瀏覽器限制）：

```bash
python3 -m http.server 5500 -d test
```

開啟：

```text
http://localhost:5500
```

測試頁可同時驗證：
- 資源載入：`script` / `link` / `img`
- HTTP 行為：`GET`、`HEAD`、`If-None-Match`、`If-Modified-Since`
- CDN 回應標頭：`X-Cache-Status`、`ETag`、`Last-Modified`、`Cache-Control`

手動驗證：

```bash
curl -i http://localhost/assets/app.8f3c1d.js
curl -i -H 'If-None-Match: "abc123"' http://localhost/assets/app.8f3c1d.js
curl -i -H 'If-Modified-Since: Tue, 19 Mar 2026 10:00:00 GMT' http://localhost/assets/app.8f3c1d.js
```

## 開發測試

```bash
go test ./... -v
```

## 關閉環境

```bash
docker compose down -v
```


第 2 步是為了讓你的測試頁走 http://localhost:5500 來源，而不是 file://。
差異重點：
•
file:// 開頁時，瀏覽器對 JS fetch 跨來源限制更多，常無法穩定讀取 status/headers（你要測 ETag/304/X-Cache-Status）
•
用本地靜態伺服器後，頁面有正常 origin（http://localhost:5500），搭配我在 CDN 加的 CORS，fetch 才能完整測 HTTP 行為
簡單說：
•
只看資源有沒有載入：file:// 可能勉強可用
•
要測你要的「兩者都要」：建議一定跑第 2 步
