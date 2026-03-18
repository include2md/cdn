package httpx

import "strings"

func IsFingerprinted(name string) bool {
	parts := strings.Split(name, ".")
	if len(parts) < 3 {
		return false
	}
	hash := parts[len(parts)-2]
	return len(hash) >= 6
}

func MatchETag(headerValue, etag string) bool {
	values := strings.Split(headerValue, ",")
	for _, v := range values {
		v = strings.TrimSpace(v)
		v = strings.TrimPrefix(v, "W/")
		v = strings.Trim(v, "\"")
		if v == etag || v == "*" {
			return true
		}
	}
	return false
}
