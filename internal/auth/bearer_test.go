package auth

import (
	"testing"
	"net/http"
)

func TestGetBearer(t *testing.T) {
	headers := http.Header{
		"Content-Type":   {"application/json"},
		"Authorization":  {"Bearer abc123"},
		"Cache-Control":  {"no-cache", "no-store"},
	}

	bearer, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("failed to get bearer: %v", err)
	}

	if bearer != "abc123" {
		t.Fatalf("'%s' is the incorrect bearer", bearer)
	}
}