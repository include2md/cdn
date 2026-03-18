#!/usr/bin/env bash
set -euo pipefail

base_url="${1:-http://localhost}"
asset_url="$base_url/assets/app.8f3c1d.js"

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

request() {
  local idx="$1"
  local headers="$tmpdir/headers-$idx.out"
  local body="$tmpdir/body-$idx.out"
  local status
  status=$(curl -sS -o "$body" -D "$headers" -w "%{http_code}" "$asset_url" || true)
  echo "$status"
}

status1=$(request 1)
if [[ "$status1" != "200" ]]; then
  echo "expected first request 200 from $asset_url, got $status1"
  exit 1
fi

if ! grep -qi '^cache-control: public, max-age=31536000, immutable' "$tmpdir/headers-1.out"; then
  echo "missing expected cache-control header"
  exit 1
fi

status2=$(request 2)
if [[ "$status2" != "200" ]]; then
  echo "expected second request 200 from $asset_url, got $status2"
  exit 1
fi

if ! grep -qi '^x-cache-status: HIT' "$tmpdir/headers-2.out"; then
  echo "expected second request to be CDN cache HIT"
  cat "$tmpdir/headers-2.out"
  exit 1
fi

echo "smoke pass"
