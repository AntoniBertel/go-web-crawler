package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRobots_CanCrawl(t *testing.T) {
	robotsTxt := `User-agent: *
Disallow: /admin/
Allow: /`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(robotsTxt))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	robots, err := NewRobots(server.URL)
	if err != nil {
		t.Fatalf("NewRobots failed: %v", err)
	}

	tests := []struct {
		url  string
		want bool
	}{
		{server.URL + "/", true},
		{server.URL + "/page", true},
		{server.URL + "/admin/", false},
		{server.URL + "/admin/users", false},
	}

	for _, tt := range tests {
		if got := robots.CanCrawl(tt.url); got != tt.want {
			t.Errorf("CanCrawl(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestRobots_NoRobotsTxt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	robots, err := NewRobots(server.URL)
	if err != nil {
		t.Fatalf("NewRobots should not fail when robots.txt missing: %v", err)
	}

	if !robots.CanCrawl(server.URL + "/anything") {
		t.Error("Should allow crawling when no robots.txt exists")
	}
}
