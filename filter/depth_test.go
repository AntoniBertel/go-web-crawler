package filter

import "testing"

func TestDepthFilter_IsAllowed(t *testing.T) {
	filter, err := NewDepthFilter("https://go-web-crawler.dev", 2)
	if err != nil {
		t.Fatalf("NewDepthFilter failed: %v", err)
	}

	tests := []struct {
		url  string
		want bool
	}{
		{"https://go-web-crawler.dev", true},
		{"https://go-web-crawler.dev/products", true},
		{"https://go-web-crawler.dev/products/current", true},
		{"https://go-web-crawler.dev/products/current/features", false},
	}

	for _, tt := range tests {
		if got := filter.IsAllowed(tt.url); got != tt.want {
			t.Errorf("IsAllowed(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestDepthFilter_InvalidURL(t *testing.T) {
	_, err := NewDepthFilter("ht!tp://invalid", 3)
	if err == nil {
		t.Error("expected error for invalid URL")
	}
}
