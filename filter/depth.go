package filter

import (
	"net/url"
	"strings"
)

type DepthFilter struct {
	maxDepth int
	basePath string
}

func NewDepthFilter(baseURL string, maxDepth int) (*DepthFilter, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	basePath := strings.TrimSuffix(parsed.Path, "/")

	return &DepthFilter{
		maxDepth: maxDepth,
		basePath: basePath,
	}, nil
}

func (f *DepthFilter) Filter(urls []string) []string {
	var filtered []string

	for _, urlStr := range urls {
		if f.IsAllowed(urlStr) {
			filtered = append(filtered, urlStr)
		}
	}

	return filtered
}

func (f *DepthFilter) IsAllowed(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	return f.calculateDepth(parsed.Path) <= f.maxDepth
}

func (f *DepthFilter) calculateDepth(path string) int {
	cleanPath := strings.TrimSuffix(path, "/")

	if cleanPath == f.basePath {
		return 0
	}

	if !strings.HasPrefix(cleanPath, f.basePath) {
		if cleanPath == "" || cleanPath == "/" {
			return 0
		}
		return strings.Count(cleanPath, "/")
	}

	relativePath := strings.TrimPrefix(cleanPath, f.basePath)
	relativePath = strings.TrimPrefix(relativePath, "/")

	if relativePath == "" {
		return 0
	}

	return strings.Count(relativePath, "/") + 1
}

func (f *DepthFilter) Name() string {
	return "depth"
}

func (f *DepthFilter) GetMaxDepth() int {
	return f.maxDepth
}

func (f *DepthFilter) GetBasePath() string {
	return f.basePath
}
