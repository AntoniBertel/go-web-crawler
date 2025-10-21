package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetSitemapURLs_Success(t *testing.T) {
	sitemapXML := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://example.com/page1</loc></url>
  <url><loc>https://example.com/page2</loc></url>
</urlset>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sitemap.xml" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(sitemapXML))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	urls, err := GetSitemapURLs(server.URL)
	if err != nil {
		t.Fatalf("GetSitemapURLs failed: %v", err)
	}

	if len(urls) != 2 {
		t.Errorf("Expected 2 URLs, got %d", len(urls))
	}
}

func TestGetSitemapURLs_NoSitemap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	urls, err := GetSitemapURLs(server.URL)
	if err != nil {
		t.Errorf("Should not error when no sitemap found: %v", err)
	}

	if len(urls) != 0 {
		t.Errorf("Expected 0 URLs when no sitemap, got %d", len(urls))
	}
}
