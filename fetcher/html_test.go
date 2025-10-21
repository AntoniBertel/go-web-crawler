package fetcher

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchHTML_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html><h1>Test</h1></html>"))
	}))
	defer server.Close()

	html, err := FetchHTML(server.URL, "5s", 1)
	if err != nil {
		t.Fatalf("FetchHTML failed: %v", err)
	}

	if !strings.Contains(html, "Test") {
		t.Error("Expected HTML content not found")
	}
}

func TestFetchHTML_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := FetchHTML(server.URL, "5s", 1)
	if err == nil {
		t.Error("Expected error for HTTP error response")
	}
}

func TestFetchHTML_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	_, err := FetchHTML(server.URL, "10ms", 1)
	if err == nil {
		t.Error("Expected timeout error")
	}
}
