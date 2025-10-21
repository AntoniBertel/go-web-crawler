package fetcher

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/avast/retry-go/v4"
	"golang.org/x/net/html/charset"
)

type HTTPError struct {
	StatusCode int
	Status     string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Status)
}

func shouldRetry(err error) bool {
	if httpErr, ok := err.(*HTTPError); ok {
		statusCode := httpErr.StatusCode
		if statusCode >= 400 && statusCode < 500 {
			return false
		}
		return true
	}

	if strings.Contains(err.Error(), "connection refused") ||
		strings.Contains(err.Error(), "timeout") ||
		strings.Contains(err.Error(), "network") ||
		strings.Contains(err.Error(), "DNS") {
		return true
	}

	return true
}

func FetchHTML(url string, timeout string, maxRetries int) (string, error) {
	slog.Debug("Fetching HTML", "url", url)

	timeoutDuration, err := time.ParseDuration(timeout)
	if err != nil {
		slog.Warn("Invalid timeout format, using default 30s", "timeout", timeout, "error", err)
		timeoutDuration = 30 * time.Second
	}

	client := &http.Client{
		Timeout: timeoutDuration,
	}

	var body string
	err = retry.Do(
		func() error {
			return fetchHTMLOnce(client, url, &body)
		},
		retry.Attempts(uint(maxRetries+1)),
		retry.DelayType(retry.BackOffDelay),
		retry.Delay(timeoutDuration),
		retry.RetryIf(func(err error) bool {
			return shouldRetry(err)
		}),
		retry.OnRetry(func(n uint, err error) {
			slog.Warn("Retry attempt for URL", "attempt", n+1, "max_retries", maxRetries, "url", url, "error", err)
		}),
	)

	if err != nil {
		return "", fmt.Errorf("failed to fetch URL %s after %d attempts: %w", url, maxRetries+1, err)
	}

	slog.Debug("Successfully fetched HTML", "url", url, "bytes", len(body))
	return body, nil
}

func fetchHTMLOnce(client *http.Client, url string, body *string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		slog.Error("Failed to create HTTP request", "url", url, "error", err)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "go-web-crawler/1.0")

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("HTTP request failed", "url", url, "error", err)
		return fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	slog.Debug("HTTP response received", "url", url, "status", resp.StatusCode, "content_type", resp.Header.Get("Content-Type"))

	if resp.StatusCode != http.StatusOK {
		slog.Warn("Non-200 HTTP status", "url", url, "status", resp.StatusCode)
		return &HTTPError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
		}
	}

	contentType := resp.Header.Get("Content-Type")
	bodyReader, err := charset.NewReader(resp.Body, contentType)
	if err != nil {
		slog.Warn("Failed to create charset reader", "url", url, "error", err)
		return fmt.Errorf("failed to create charset reader: %w", err)
	}

	bodyBytes, err := io.ReadAll(bodyReader)
	if err != nil {
		slog.Error("Failed to read response body", "url", url, "error", err)
		return fmt.Errorf("failed to read response body: %w", err)
	}

	*body = string(bodyBytes)
	return nil
}
