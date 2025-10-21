// Might work faster if rewritten to use a sync.Map
// bucket 8 elements maximum each
// read map / write map

/*
transactional database (sql-native) aka mySQL, postgresql, sqlite, etc.
columnal database (noSQL) aka dynamoDB, cassandra, etc. - analytics
time series database (noSQL) aka influxDB, prometheus, etc. - metrics
graph database (noSQL) aka neo4j, arangoDB, etc. - social networks
key-value database (noSQL) aka redis, memcached, etc. - caching
databases optimized for writes such as mongoDB
=> state management
=> move list of links to crawl to the queue [watch queue is empty with some timeout]
=> move settings into shared state such as etcd/firebase
=> control over concurrency
=> implement proxy servers or rotate IP addresses [AWS ec2 ip => already rate might be limited]
=> traces/understand the progress/corrdinate between different URLs
*/

package state

import (
	"log/slog"
	"sync"
)

type URLTracker struct {
	seen map[string]bool
	mu   sync.RWMutex
}

func NewURLTracker() *URLTracker {
	slog.Info("Creating new URL tracker")
	return &URLTracker{
		seen: make(map[string]bool),
	}
}

func (t *URLTracker) IsSeen(url string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.seen[url]
}

func (t *URLTracker) MarkAsSeen(url string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seen[url] = true
}

func (t *URLTracker) MarkSeenIfNew(url string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.seen[url] {
		return false
	}
	t.seen[url] = true
	return true
}

func (t *URLTracker) MarkAndFilterNewURLs(urls []string) []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	var newURLs []string
	for _, url := range urls {
		if !t.seen[url] {
			t.seen[url] = true
			newURLs = append(newURLs, url)
		}
	}
	return newURLs
}

func (t *URLTracker) GetSeenCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.seen)
}

func (t *URLTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	slog.Info("Resetting URL tracker", "cleared_urls", len(t.seen))
	t.seen = make(map[string]bool)
}

/*
"sync"
"sync/atomic"
*/
