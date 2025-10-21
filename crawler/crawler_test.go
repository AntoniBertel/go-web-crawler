package crawler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCrawler_StartCrawling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`<html><body>
				<a href="/page1">Page 1</a>
				<a href="/page2">Page 2</a>
			</body></html>`))
		case "/page1":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`<html><body><h1>Page 1</h1></body></html>`))
		case "/page2":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`<html><body><h1>Page 2</h1></body></html>`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	config := CrawlerConfig{
		StartURL:                     server.URL,
		MaxDepth:                     2,
		MaxPagesToCrawl:              10,
		MaxURLsFetchingConcurrency:   2,
		PauseBetweenFetchingRequests: "1ms",
		RespectRobotsTxt:             false,
		UseSitemapFiles:              false,
		MaxHTTPClientTimeout:         "5s",
		MaxHTTPClientRetries:         1,
	}

	crawler := NewCrawler(config)

	err := crawler.StartCrawling()
	if err != nil {
		t.Fatalf("StartCrawling failed: %v", err)
	}

	seenCount := crawler.tracker.GetSeenCount()
	if seenCount < 1 {
		t.Errorf("Expected crawler to process at least 1 URL, got %d", seenCount)
	}

	if seenCount > config.MaxPagesToCrawl {
		t.Errorf("Crawler processed %d URLs, exceeding MaxLinks of %d", seenCount, config.MaxPagesToCrawl)
	}
}
