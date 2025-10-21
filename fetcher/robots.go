package fetcher

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/temoto/robotstxt"
)

type Robots struct {
	data   *robotstxt.RobotsData
	domain string
}

func NewRobots(targetURL string) (*Robots, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	scheme := u.Scheme
	if scheme == "" {
		scheme = "https"
	}

	r := &Robots{
		domain: u.Host,
	}
	r.load(scheme)
	return r, nil
}

func (r *Robots) load(scheme string) {
	robotsURL := fmt.Sprintf("%s://%s/robots.txt", scheme, r.domain)
	r.data = r.fetchRobots(robotsURL)

	if r.data != nil {
		return
	}

	rootDomain := getRootDomain(r.domain)
	if rootDomain != r.domain {
		slog.Debug("No robots.txt on subdomain, trying root domain", "root_domain", rootDomain)
		robotsURL = fmt.Sprintf("%s://%s/robots.txt", scheme, rootDomain)
		r.data = r.fetchRobots(robotsURL)
	}
}

func (r *Robots) CanCrawl(targetURL string) bool {
	if r.data == nil {
		return true
	}

	u, err := url.Parse(targetURL)
	if err != nil {
		slog.Error("Invalid URL", "error", err)
		return false
	}

	group := r.data.FindGroup("*")

	if group == nil {
		return true
	}

	allowed := group.Test(u.Path)
	if !allowed {
		slog.Debug("Blocked by robots.txt", "url", targetURL)
	}

	return allowed
}

func (r *Robots) fetchRobots(robotsURL string) *robotstxt.RobotsData {
	resp, err := http.Get(robotsURL)
	if err != nil {
		slog.Error("Could not fetch robots.txt", "url", robotsURL, "error", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		slog.Debug("robots.txt not found", "url", robotsURL)
		return nil
	}

	if resp.StatusCode != 200 {
		slog.Warn("robots.txt returned non-200 status", "status", resp.StatusCode, "url", robotsURL)
		return nil
	}

	robots, err := robotstxt.FromResponse(resp)
	if err != nil {
		slog.Error("Could not parse robots.txt", "url", robotsURL, "error", err)
		return nil
	}

	slog.Info("Loaded robots.txt", "url", robotsURL)
	return robots
}

func getRootDomain(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) <= 2 {
		return host
	}
	return strings.Join(parts[len(parts)-2:], ".")
}
