package crawler

import (
	"log/slog"
	"sync/atomic"
	"time"

	"go-web-crawler/fetcher"
	"go-web-crawler/filter"
	"go-web-crawler/parser"
	"go-web-crawler/state"
)

type CrawlerConfig struct {
	StartURL                     string
	MaxDepth                     int
	MaxPagesToCrawl              int
	MaxURLsFetchingConcurrency   int
	PauseBetweenFetchingRequests string
	RespectRobotsTxt             bool
	UseSitemapFiles              bool
	MaxHTTPClientTimeout         string
	MaxHTTPClientRetries         int
}

type Crawler struct {
	config  CrawlerConfig
	tracker *state.URLTracker
}

func NewCrawler(config CrawlerConfig) *Crawler {
	slog.Debug("Creating new crawler", "config", config)
	return &Crawler{
		config:  config,
		tracker: state.NewURLTracker(),
	}
}

func (c *Crawler) StartCrawling() error {
	slog.Info("Starting production crawl", "start_url", c.config.StartURL)
	slog.Info("Crawl parameters", "max_depth", c.config.MaxDepth, "max_pages_to_crawl", c.config.MaxPagesToCrawl, "concurrency", c.config.MaxURLsFetchingConcurrency)

	var pagesStartedToCrawl int64
	urlQueue := make(chan string, c.config.MaxPagesToCrawl)
	urlQueue <- c.config.StartURL
	c.tracker.MarkSeenIfNew(c.config.StartURL)

	if c.config.UseSitemapFiles {
		if sitemapURLs, err := fetcher.GetSitemapURLs(c.config.StartURL); err == nil && len(sitemapURLs) > 0 {
			slog.Info("Found URLs from sitemap", "count", len(sitemapURLs))
			for _, url := range sitemapURLs {
				if !c.tracker.MarkSeenIfNew(url) {
					continue
				}
				select {
				case urlQueue <- url:
				default:
					// might happen, but the queue size is equal to max_pages_to_crawl
					slog.Warn("Queue full, skipping sitemap URL", "url", url)
				}
			}
		} else {
			slog.Info("Sitemap fetching enabled but no URLs found or error occurred")
		}
	}

	concurrencyControl := make(chan struct{}, c.config.MaxURLsFetchingConcurrency)

	// Using a single channel, drop links if the queue (`max_pages_to_crawl`) is full.
	// And keep a synchronized set of seen URLs with shared state (see `state/seen.go`).
loop:
	for atomic.LoadInt64(&pagesStartedToCrawl) < int64(c.config.MaxPagesToCrawl) {
		select {
		case url := <-urlQueue:
			concurrencyControl <- struct{}{}
			atomic.AddInt64(&pagesStartedToCrawl, 1)
			go func(url string) {
				defer func() {
					if pauseDuration, err := time.ParseDuration(c.config.PauseBetweenFetchingRequests); err == nil {
						time.Sleep(pauseDuration)
					}
					<-concurrencyControl
				}()
				newURLs := c.processURL(url)
				for _, newURL := range newURLs {
					select {
					case urlQueue <- newURL:
					default:
						// it's not ideal because we could lose some URLs, marked as seen but never in the queue
						// but alternative is to wait there; and queue size is more than max_pages_to_crawl;
						// we can generally tradeoff it by increasing buffer size of queue or rewriting it all to two channels and working pools which is more complex
						slog.Warn("Queue is full, skipping URL", "queue_length", len(urlQueue), "url", newURL)
					}
				}
			}(url)
		default:
			// no race condition here, as concurrencyControl might decrement in goroutine, but not increment concurrently
			if len(concurrencyControl) == 0 && len(urlQueue) == 0 {
				slog.Info("No more URLs and no active workers, crawl complete")
				close(urlQueue)
				break loop
			}
		}
	}

	for len(concurrencyControl) > 0 {
		time.Sleep(10 * time.Millisecond)
	}

	slog.Info("Crawling completed", "Total pages crawled", atomic.LoadInt64(&pagesStartedToCrawl), "Total unique URLs discovered", c.tracker.GetSeenCount())
	return nil
}

func (c *Crawler) processURL(url string) []string {
	html, err := fetcher.FetchHTML(url, c.config.MaxHTTPClientTimeout, c.config.MaxHTTPClientRetries)
	if err != nil {
		slog.Error("Failed to fetch URL", "url", url, "error", err)
		return []string{}
	}

	links, err := parser.ExtractLinks(html, url)
	if err != nil {
		slog.Error("Failed to extract links from URL", "url", url, "error", err)
		return []string{}
	}

	filteredLinks := c.applyFilters(links)
	newURLs := c.tracker.MarkAndFilterNewURLs(filteredLinks)

	slog.Debug("Crawling page", "url", url)
	slog.Debug("Found", "total_links", len(links), "filtered_links", len(filteredLinks), "new_urls", len(newURLs))
	if len(newURLs) > 0 {
		for i, newURL := range newURLs {
			slog.Debug("New URL", "index", i+1, "url", newURL)
		}
	}
	return newURLs
}

func (c *Crawler) applyFilters(urls []string) []string {
	domainFilter, err := filter.NewDomainFilter(c.config.StartURL)
	if err != nil {
		slog.Error("Failed to create domain filter", "error", err)
		return urls
	}

	var robotsFilter *filter.RobotsFilter
	if c.config.RespectRobotsTxt {
		robotsFilter, err = filter.NewRobotsFilter(c.config.StartURL)
		if err != nil {
			slog.Error("Failed to create robots.txt filter", "error", err)
			return urls
		}
	}

	depthFilter, err := filter.NewDepthFilter(c.config.StartURL, c.config.MaxDepth)
	if err != nil {
		slog.Error("Failed to create depth filter", "error", err)
		return urls
	}

	result := urls
	originalCount := len(result)

	result = domainFilter.Filter(result)
	slog.Debug("Domain filter applied", "before", originalCount, "after", len(result))

	if robotsFilter != nil {
		originalCount = len(result)
		result = robotsFilter.Filter(result)
		slog.Debug("Robots.txt filter applied", "before", originalCount, "after", len(result))
	}

	originalCount = len(result)
	result = depthFilter.Filter(result)
	slog.Debug("Depth filter applied", "before", originalCount, "after", len(result))

	return result
}
