package parser

import (
	"log/slog"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func ExtractLinks(html string, baseURL string) ([]string, error) {
	slog.Debug("Extracting links from HTML content", "base_url", baseURL, "html_length", len(html))

	base, err := url.Parse(baseURL)
	if err != nil {
		slog.Error("Failed to parse base URL", "base_url", baseURL, "error", err)
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		slog.Error("Failed to parse HTML with goquery", "error", err)
		return nil, err
	}

	var links []string
	seen := make(map[string]bool)

	allLinks := doc.Find("a")
	slog.Debug("Found anchor tags", "total_count", allLinks.Length())

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		href = strings.TrimSpace(href)
		if decodedHref, err := url.QueryUnescape(href); err == nil {
			href = decodedHref
		}

		if href == "" || href == "#" ||
			strings.HasPrefix(href, "javascript:") ||
			strings.HasPrefix(href, "mailto:") ||
			strings.HasPrefix(href, "tel:") {
			return
		}

		resolved, err := base.Parse(href)
		if err != nil {
			return
		}

		absoluteURL := resolved.String()

		if !seen[absoluteURL] {
			seen[absoluteURL] = true
			links = append(links, absoluteURL)
		}
	})

	slog.Debug("Extracted unique links from HTML", "count", len(links))
	return links, nil
}
