# Go + CDN + MinIO 靜態資源代理實作說明

## 1. 目標

本文件描述以下架構的實作方式：

```text
前端 → CDN → Go → MinIO
```

適用情境：
- 公司 CDN 無法直接連線到 MinIO
- JS / CSS / 圖片 / 字型等公開靜態資源，仍需透過 Go 作為 origin proxy
- 希望讓 CDN 快取 Go 回傳的靜態資源
- 後端使用 Go 實作

本方案的核心原則：
- Go 只做靜態資源代理，不混入業務邏輯
- 檔名使用 content hash，讓 CDN 能長時間快取
- MinIO 作為實際物件儲存
- CDN 把 Go 視為 origin server

---

## 2. 架構說明

```text
Browser
  ↓
CDN
  ↓
Go Asset Service
  ↓
MinIO
```

### 各層責任

#### Browser
- 請求 HTML、JS、CSS、圖片等靜態資源
- 優先命中瀏覽器快取

#### CDN
- 快取 `/assets/*` 路徑資源
- cache miss 時回源到 Go Asset Service
- 依 `Cache-Control`, `ETag`, `Last-Modified` 決定快取與 revalidate 行為

#### Go Asset Service
- 提供 `/assets/*` endpoint
- 依路徑對應 MinIO object key
- 從 MinIO 讀取檔案 metadata 與內容
- 回傳正確的 response headers
- 不做 auth / session / DB 查詢

#### MinIO
- 儲存 build 後的靜態資源
- 作為最終 origin source

---

## 3. URL 設計

建議使用固定 prefix：

```text
/assets/
```

範例：

```text
https://cdn.example.com/assets/app.8f3c1d.js
https://cdn.example.com/assets/style.4c8a10.css
https://cdn.example.com/assets/logo.a91d22.svg
```

### 設計原則
- URL 必須穩定
- 靜態資源檔名必須帶 hash
- 不要用隨機 query string 當版本控制

### 建議

好：

```text
/assets/app.8f3c1d.js
/assets/style.4c8a10.css
```

避免：

```text
/assets/app.js
/assets/style.css
/assets/app.js?ts=171234567
```

---

## 4. Bucket 與 Object Key 規劃

### 建議 bucket

```text
frontend-assets
```

### 建議 object key

方式 A：bucket root 直接放檔案

```text
app.8f3c1d.js
style.4c8a10.css
logo.a91d22.svg
```

方式 B：保留 assets prefix

```text
assets/app.8f3c1d.js
assets/style.4c8a10.css
assets/logo.a91d22.svg
```

### 建議選擇
若 Go 的 route 是 `/assets/*`，MinIO key 也用 `assets/` prefix，會比較直觀。

例如：

```text
request path: /assets/app.8f3c1d.js
minio key   : assets/app.8f3c1d.js
```

---

## 5. Cache 策略

### 5.1 Hash 檔名資源
對帶 hash 的 JS/CSS/字型/圖片：

```http
Cache-Control: public, max-age=31536000, immutable
```

說明：
- `public`：允許 CDN 與瀏覽器快取
- `max-age=31536000`：快取一年
- `immutable`：同一 URL 內容不會變

### 5.2 非 hash 檔名資源
若少數資源未帶 hash：

```http
Cache-Control: public, max-age=300
```

或更保守：

```http
Cache-Control: public, max-age=60
```

### 5.3 HTML
HTML 不建議長快取：

```http
Cache-Control: no-cache
```

或：

```http
Cache-Control: public, max-age=60
```

原因：HTML 會引用新的 hash 檔名，應讓它更快更新。

---

## 6. 必要 Response Headers

Go asset proxy 至少應回傳以下 headers：

```http
Content-Type: application/javascript
Content-Length: 12345
Cache-Control: public, max-age=31536000, immutable
ETag: "abc123"
Last-Modified: Tue, 19 Mar 2026 10:00:00 GMT
```

### Header 說明
- `Content-Type`：必須正確，避免瀏覽器解析錯誤
- `Content-Length`：讓 client/CDN 知道檔案大小
- `Cache-Control`：控制 CDN 與瀏覽器快取策略
- `ETag`：供 conditional request 使用
- `Last-Modified`：搭配 `If-Modified-Since` 使用

---

## 7. MIME Type 建議

常見對應：

| 副檔名 | Content-Type |
|---|---|
| `.js` | `application/javascript` |
| `.css` | `text/css; charset=utf-8` |
| `.svg` | `image/svg+xml` |
| `.png` | `image/png` |
| `.jpg` / `.jpeg` | `image/jpeg` |
| `.webp` | `image/webp` |
| `.woff` | `font/woff` |
| `.woff2` | `font/woff2` |
| `.map` | `application/json` |

實作上可優先使用 MinIO metadata 的 `Content-Type`，若缺失再由 Go 依副檔名推導。

---

## 8. Go 服務需求

### 8.1 職責範圍
Go 服務應只做：
- 接收 `/assets/*` 請求
- 轉換 path → MinIO key
- 呼叫 MinIO `StatObject`
- 呼叫 MinIO `GetObject`
- 設定 headers
- 支援 `GET` / `HEAD`
- 支援 `If-None-Match` / `If-Modified-Since`

### 8.2 不應做的事
不要在 `/assets/*`：
- 查資料庫
- 驗證登入
- 讀 session
- 產生使用者個人化內容
- 動態修改檔案內容
- 混用一般業務 API 邏輯

---

## 9. 建議專案結構

```text
.
├── cmd/
│   └── asset-server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   └── assets.go
│   ├── minio/
│   │   └── client.go
│   ├── service/
│   │   └── asset_service.go
│   └── httpx/
│       └── cache.go
├── deploy/
│   ├── Dockerfile
│   └── k8s/
├── Makefile
├── go.mod
└── README.md
```

### 模組說明
- `config`：讀取環境變數
- `handler`：HTTP handler
- `minio`：建立 MinIO client
- `service`：封裝查詢 object metadata / 讀取 object
- `httpx`：ETag、cache header、MIME 工具函式

---

## 10. 環境變數建議

```env
HTTP_ADDR=:8080
MINIO_ENDPOINT=minio.internal.example
MINIO_ACCESS_KEY=xxx
MINIO_SECRET_KEY=yyy
MINIO_SECURE=true
MINIO_BUCKET=frontend-assets
MINIO_KEY_PREFIX=assets/
```

可選：

```env
READ_TIMEOUT=5s
WRITE_TIMEOUT=60s
IDLE_TIMEOUT=60s
```

---

## 11. Handler 行為規格

### 路由

```text
GET  /assets/*
HEAD /assets/*
```

### 流程
1. 驗證 method，只允許 `GET` / `HEAD`
2. 從 URL path 取出檔案 key
3. 做 path sanitization，避免 path traversal
4. 查詢 MinIO object metadata
5. 組 response headers
6. 處理 `If-None-Match`
7. 處理 `If-Modified-Since`
8. 若為 `HEAD`，只回 headers
9. 若為 `GET`，stream object 回 client

### 狀態碼
- `200 OK`：成功回傳資源
- `304 Not Modified`：條件請求命中
- `404 Not Found`：檔案不存在
- `405 Method Not Allowed`：不支援的方法
- `500 Internal Server Error`：MinIO 或串流失敗

---

## 12. 範例實作骨架

```go
package handler

import (
    "fmt"
    "io"
    "mime"
    "net/http"
    "path"
    "strconv"
    "strings"
    "time"
)

type AssetReader interface {
    Stat(key string) (ObjectMeta, error)
    Get(key string) (io.ReadCloser, error)
}

type ObjectMeta struct {
    Size         int64
    ETag         string
    ContentType  string
    LastModified time.Time
}

type AssetHandler struct {
    Reader    AssetReader
    KeyPrefix string
}

func (h *AssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet && r.Method != http.MethodHead {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    key := strings.TrimPrefix(r.URL.Path, "/assets/")
    key = path.Clean("/" + key)
    key = strings.TrimPrefix(key, "/")
    if key == "" || strings.HasPrefix(key, "..") {
        http.NotFound(w, r)
        return
    }

    if h.KeyPrefix != "" {
        key = strings.TrimSuffix(h.KeyPrefix, "/") + "/" + key
    }

    meta, err := h.Reader.Stat(key)
    if err != nil {
        http.NotFound(w, r)
        return
    }

    etag := strings.Trim(meta.ETag, `"`)
    lastModified := meta.LastModified.UTC()

    if inm := r.Header.Get("If-None-Match"); inm != "" && matchETag(inm, etag) {
        w.WriteHeader(http.StatusNotModified)
        return
    }

    if ims := r.Header.Get("If-Modified-Since"); ims != "" {
        if t, err := http.ParseTime(ims); err == nil && !lastModified.After(t) {
            w.WriteHeader(http.StatusNotModified)
            return
        }
    }

    contentType := meta.ContentType
    if contentType == "" || contentType == "application/octet-stream" {
        if ext := path.Ext(key); ext != "" {
            if guessed := mime.TypeByExtension(ext); guessed != "" {
                contentType = guessed
            }
        }
        if contentType == "" {
            contentType = "application/octet-stream"
        }
    }

    w.Header().Set("Content-Type", contentType)
    w.Header().Set("Content-Length", strconv.FormatInt(meta.Size, 10))
    w.Header().Set("ETag", fmt.Sprintf(`"%s"`, etag))
    w.Header().Set("Last-Modified", lastModified.Format(http.TimeFormat))

    if isFingerprinted(path.Base(key)) {
        w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
    } else {
        w.Header().Set("Cache-Control", "public, max-age=300")
    }

    if r.Method == http.MethodHead {
        w.WriteHeader(http.StatusOK)
        return
    }

    rc, err := h.Reader.Get(key)
    if err != nil {
        http.NotFound(w, r)
        return
    }
    defer rc.Close()

    if _, err := io.Copy(w, rc); err != nil {
        return
    }
}

func isFingerprinted(name string) bool {
    parts := strings.Split(name, ".")
    return len(parts) >= 3 && len(parts[len(parts)-2]) >= 6
}

func matchETag(headerValue, etag string) bool {
    values := strings.Split(headerValue, ",")
    for _, v := range values {
        v = strings.TrimSpace(v)
        v = strings.TrimPrefix(v, "W/")
        v = strings.Trim(v, `"`)
        if v == etag || v == "*" {
            return true
        }
    }
    return false
}
```

---

## 13. MinIO 整合要點

### 13.1 使用 MinIO Go SDK
建議使用：

```go
github.com/minio/minio-go/v7
```

### 13.2 常用 API
- `StatObject`：讀 metadata
- `GetObject`：讀檔內容

### 13.3 注意事項
- `StatObject` 失敗要區分 not found 與其他錯誤
- `GetObject` 後要正確關閉 stream
- 要使用 request context 控制 timeout / cancel

---

## 14. CDN 設定建議

CDN 端需針對 `/assets/*` 做以下設定：

### 建議項目
- Cache path: `/assets/*`
- 尊重 origin 的 `Cache-Control`
- 支援 `ETag` / `Last-Modified`
- 避免將無關 query string 納入 cache key
- 不要把 cookie 納入 cache key
- 不要對此路徑附加 auth header

### 重點
這條路徑應被視為公開靜態內容路徑，而不是一般 API。

---

## 15. Build 與發版流程

### 建議流程
1. 前端 build
2. 產出帶 hash 的靜態資源
3. 上傳到 MinIO
4. 部署 Go asset service
5. CDN 依新 HTML / manifest 載入新檔名

### 前端 build 輸出範例

```text
dist/
├── app.8f3c1d.js
├── app.8f3c1d.js.gz
├── app.8f3c1d.js.br
├── style.4c8a10.css
├── style.4c8a10.css.gz
└── logo.a91d22.svg
```

### 上傳規則
MinIO key 建議如下：

```text
assets/app.8f3c1d.js
assets/style.4c8a10.css
assets/logo.a91d22.svg
```

---

## 16. 是否支援 gzip / brotli

### 建議
建議支援預壓縮檔：
- `.gz`
- `.br`

原因：
- JS/CSS 文字資源壓縮效益高
- 可以減少 Go 即時壓縮 CPU 成本
- 讓 CDN 快取壓縮後版本

### 基本策略
若 client header：

```http
Accept-Encoding: br, gzip
```

優先順序：
1. `.br`
2. `.gz`
3. 原始檔

### 對應 response headers

```http
Content-Encoding: br
Vary: Accept-Encoding
```

### 注意
若導入預壓縮，cache key 與 response headers 要一致處理。

---

## 17. 可延後實作項目

第一版可以先不做：
- Range request
- 預壓縮支援
- Go 本地記憶體快取
- 熱門資源預熱
- 觀測指標細分

建議第一版先完成：
- `/assets/*`
- MinIO metadata + stream
- `Cache-Control`
- `ETag`
- `Last-Modified`
- `GET` / `HEAD`
- 良好錯誤處理

---

## 18. 監控與日誌建議

建議至少記錄：
- request path
- status code
- response size
- latency
- MinIO error
- cache-related headers

若有 metrics，建議觀察：
- request count
- 2xx / 4xx / 5xx 比例
- P50 / P95 latency
- MinIO read latency
- asset path hot spot

---

## 19. 風險與注意事項

### 19.1 Go 變成瓶頸
若 CDN hit rate 不高，Go 會承受大量靜態檔流量。

### 19.2 Cache-Control 設錯
公開靜態資源可設長快取；若未帶 hash 卻設一年快取，更新會困難。

### 19.3 Path traversal
必須正確清理 path，避免讀到非預期 object key。

### 19.4 MIME type 錯誤
錯誤的 `Content-Type` 會影響瀏覽器載入。

### 19.5 資源與 API 混用
`/assets/*` 應獨立於 `/api/*`，避免誤套用 API middleware。

---

## 20. Codex 實作任務拆解

可直接交給 Codex 的工作項目：

### Task 1: 建立專案骨架
- 建立 Go module
- 建立 `cmd/asset-server` 與 `internal/*` 結構
- 加入基本 HTTP server

### Task 2: 建立 MinIO client 模組
- 讀取環境變數
- 初始化 MinIO client
- 提供 `StatObject` / `GetObject` 封裝

### Task 3: 建立 `/assets/*` handler
- 支援 `GET` / `HEAD`
- path sanitize
- 對應 MinIO key
- 回傳 `Content-Type`, `Content-Length`, `Cache-Control`, `ETag`, `Last-Modified`

### Task 4: 支援 conditional request
- `If-None-Match`
- `If-Modified-Since`
- 正確回 `304`

### Task 5: 補測試
- handler unit tests
- fingerprinted file cache policy tests
- ETag match tests
- not found / method not allowed tests

### Task 6: 補 README
- 啟動方式
- 環境變數
- Docker build
- 本地測試方式

---

## 21. 可直接給 Codex 的 Prompt

```text
請幫我建立一個 Go 專案，提供 /assets/* 靜態資源代理服務，架構是 CDN -> Go -> MinIO。

需求如下：
1. 使用 Go 標準 net/http。
2. 使用 github.com/minio/minio-go/v7 連接 MinIO。
3. 只允許 GET 與 HEAD。
4. /assets/<file> 需對應到 MinIO bucket 中的 assets/<file> object key。
5. 需支援 path sanitize，避免 path traversal。
6. 先用 StatObject 取得 metadata，再用 GetObject 串流回傳檔案。
7. 回傳正確的 Content-Type、Content-Length、ETag、Last-Modified。
8. 若檔名帶 hash（例如 app.8f3c1d.js），則 Cache-Control 使用 public, max-age=31536000, immutable。
9. 若不是 hash 檔名，則 Cache-Control 使用 public, max-age=300。
10. 支援 If-None-Match 與 If-Modified-Since，符合條件時回 304。
11. 專案結構拆成 cmd、internal/config、internal/minio、internal/handler、internal/service。
12. 請補上單元測試與 README。
13. 請使用環境變數配置 MinIO endpoint、access key、secret key、bucket、key prefix、http addr。
```

---

## 22. 第一版完成條件

第一版完成後，應滿足：
- CDN 可把 Go 當 origin
- `/assets/*` 可成功從 MinIO 讀出檔案
- JS/CSS 可正確回傳 `Content-Type`
- hash 檔名可長快取
- conditional request 可回 `304`
- 專案具備可維護的目錄結構與測試

---

## 23. 後續優化方向

第二版可考慮：
- 預壓縮 `.br` / `.gz`
- 熱門檔本地記憶體快取
- metrics / tracing
- graceful shutdown
- health check / readiness check
- Docker / Kubernetes 部署檔
- 壓測與 CDN 命中率驗證

---

## 24. 總結

在「CDN 無法直接存取 MinIO」的公司限制下，採用：

```text
前端 → CDN → Go → MinIO
```

是合理且可行的折衷方案。

對公開靜態資源來說，成功關鍵在於：
- Go 僅扮演 asset proxy
- 靜態資源檔名帶 hash
- 正確設定 `Cache-Control`
- 正確回傳 `ETag` / `Last-Modified`
- 將 `/assets/*` 與一般 API 完全分離

這樣即使 CDN 不能直接碰 MinIO，仍能維持不錯的效能與可維護性。
