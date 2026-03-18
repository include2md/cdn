package httpx

import "testing"

func TestIsFingerprinted(t *testing.T) {
	if !IsFingerprinted("app.8f3c1d.js") {
		t.Fatalf("expected fingerprinted")
	}
	if IsFingerprinted("app.js") {
		t.Fatalf("did not expect fingerprinted")
	}
}

func TestMatchETag(t *testing.T) {
	if !MatchETag("\"abc123\"", "abc123") {
		t.Fatalf("expected exact etag match")
	}
	if !MatchETag("W/\"abc123\"", "abc123") {
		t.Fatalf("expected weak etag match")
	}
	if !MatchETag("\"x\", \"abc123\"", "abc123") {
		t.Fatalf("expected list etag match")
	}
	if MatchETag("\"zzz\"", "abc123") {
		t.Fatalf("unexpected etag match")
	}
}
