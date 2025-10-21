package filter

import (
	"net/url"
	"strings"
)

type DomainFilter struct {
	allowedDomain string
}

func NewDomainFilter(baseURL string) (*DomainFilter, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	return &DomainFilter{allowedDomain: parsed.Host}, nil
}

func (f *DomainFilter) Filter(urls []string) []string {
	var filtered []string

	for _, urlStr := range urls {
		if f.IsAllowed(urlStr) {
			filtered = append(filtered, urlStr)
		}
	}

	return filtered
}

func (f *DomainFilter) IsAllowed(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	return f.isDomainAllowed(parsed.Host)
}

func (f *DomainFilter) isDomainAllowed(host string) bool {
	if host == f.allowedDomain {
		return true
	}

	if strings.HasSuffix(host, "."+f.allowedDomain) {
		return true
	}

	return false
}

func (f *DomainFilter) Name() string {
	return "domain"
}

func (f *DomainFilter) GetAllowedDomain() string {
	return f.allowedDomain
}
