package fetcher

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
)

type SitemapIndex struct {
	XMLName  xml.Name  `xml:"sitemapindex"`
	Sitemaps []Sitemap `xml:"sitemap"`
}

type Sitemap struct {
	Loc string `xml:"loc"`
}

type URLSet struct {
	XMLName xml.Name `xml:"urlset"`
	URLs    []URL    `xml:"url"`
}

type URL struct {
	Loc string `xml:"loc"`
}

func GetSitemapURLs(targetURL string) ([]string, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	scheme := u.Scheme
	if scheme == "" {
		scheme = "https"
	}

	var allURLs []string

	sitemapURL := fmt.Sprintf("%s://%s/sitemap.xml", scheme, u.Host)
	urls, err := fetchSitemap(sitemapURL)
	if err == nil && len(urls) > 0 {
		return urls, nil
	}

	slog.Debug("Trying sitemap_index.xml")
	sitemapURL = fmt.Sprintf("%s://%s/sitemap_index.xml", scheme, u.Host)
	urls, err = fetchSitemapIndex(sitemapURL)
	if err == nil && len(urls) > 0 {
		return urls, nil
	}

	slog.Info("No sitemap found", "host", u.Host)
	return allURLs, nil
}

func fetchSitemap(sitemapURL string) ([]string, error) {
	slog.Debug("Fetching sitemap", "url", sitemapURL)

	resp, err := http.Get(sitemapURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var urlset URLSet
	if err := xml.NewDecoder(resp.Body).Decode(&urlset); err != nil {
		return nil, err
	}

	urls := make([]string, len(urlset.URLs))
	for i, u := range urlset.URLs {
		urls[i] = u.Loc
	}

	slog.Info("Loaded URLs from sitemap", "count", len(urls))
	return urls, nil
}

func fetchSitemapIndex(indexURL string) ([]string, error) {
	slog.Debug("Fetching sitemap index", "url", indexURL)

	resp, err := http.Get(indexURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var sitemapIndex SitemapIndex
	if err := xml.NewDecoder(resp.Body).Decode(&sitemapIndex); err != nil {
		return nil, err
	}

	var allURLs []string

	for _, sitemap := range sitemapIndex.Sitemaps {
		slog.Debug("Fetching nested sitemap", "url", sitemap.Loc)

		urls, err := fetchSitemap(sitemap.Loc)
		if err != nil {
			slog.Warn("Failed to fetch nested sitemap", "url", sitemap.Loc, "error", err)
			continue
		}

		allURLs = append(allURLs, urls...)
	}

	slog.Info("Loaded URLs from nested sitemaps", "total_urls", len(allURLs), "sitemap_count", len(sitemapIndex.Sitemaps))
	return allURLs, nil
}
