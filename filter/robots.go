package filter

import "go-web-crawler/fetcher"

type RobotsFilter struct {
	robots *fetcher.Robots
}

func NewRobotsFilter(baseURL string) (*RobotsFilter, error) {
	robots, err := fetcher.NewRobots(baseURL)
	if err != nil {
		return nil, err
	}

	return &RobotsFilter{robots: robots}, nil
}

func (f *RobotsFilter) Filter(urls []string) []string {
	var filtered []string

	for _, url := range urls {
		if f.robots.CanCrawl(url) {
			filtered = append(filtered, url)
		}
	}

	return filtered
}

func (f *RobotsFilter) IsAllowed(url string) bool {
	return f.robots.CanCrawl(url)
}

func (f *RobotsFilter) Name() string {
	return "robots"
}
