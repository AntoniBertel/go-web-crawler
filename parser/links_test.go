package parser

import (
	"strings"
	"testing"
)

func TestExtractLinks_Success(t *testing.T) {
	html := `<html><body>
		<a href="https://go-web-crawler.dev/products">Products</a>
		<a href="/help">Help</a>
		<a href="mailto:test@example.com">Email</a>
		<a href="javascript:void(0)">JS Link</a>
	</body></html>`

	links, err := ExtractLinks(html, "https://go-web-crawler.dev")
	if err != nil {
		t.Fatalf("ExtractLinks failed: %v", err)
	}

	if len(links) != 2 {
		t.Errorf("expected 2 valid links, got %d", len(links))
	}

	for _, link := range links {
		if !strings.HasPrefix(link, "https://") {
			t.Errorf("expected absolute URL, got %q", link)
		}
	}
}

func TestExtractLinks_InvalidBaseURL(t *testing.T) {
	html := `<html><body><a href="/test">Test</a></body></html>`

	_, err := ExtractLinks(html, "ht!tp://invalid")
	if err == nil {
		t.Error("ExtractLinks should fail with invalid base URL")
	}
}
