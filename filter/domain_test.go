package filter

import "testing"

func TestDomainFilter_IsAllowed(t *testing.T) {
	filter, err := NewDomainFilter("https://go-web-crawler.dev")
	if err != nil {
		t.Fatalf("NewDomainFilter failed: %v", err)
	}

	tests := []struct {
		url  string
		want bool
	}{
		{"https://go-web-crawler.dev", true},
		{"https://api.go-web-crawler.dev", true},
		{"https://example.com", false},
		{"https://fake-go-web-crawler.dev", false},
	}

	for _, tt := range tests {
		if got := filter.IsAllowed(tt.url); got != tt.want {
			t.Errorf("IsAllowed(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestDomainFilter_InvalidURL(t *testing.T) {
	_, err := NewDomainFilter("ht!tp://invalid")
	if err == nil {
		t.Error("expected error for invalid URL")
	}
}
