# Local HTML JS Test Page Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 新增純本地 HTML+JS 測試頁，同時驗證資源載入與 HTTP 行為（GET/HEAD/304）。

**Architecture:** 本地靜態頁由使用者自行啟動，前端以 `fetch` 呼叫 `http://localhost/assets/*`。CDN(Nginx) 補 CORS/OPTIONS 以允許跨來源讀 header。

**Tech Stack:** HTML, Vanilla JS, Nginx config, Docker Compose。

---

### Task 1: 補 CORS/OPTIONS 到 CDN `/assets/*`
### Task 2: 新增本地測試頁 `test/index.html` + `test/app.js`
### Task 3: 更新 README 並驗證（go test + compose + curl + smoke）
