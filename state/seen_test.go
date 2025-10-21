package state

import (
	"sync"
	"testing"
)

func TestURLTracker_MarkAndFilterNewURLs(t *testing.T) {
	tracker := NewURLTracker()
	tracker.MarkAsSeen("https://go-web-crawler.dev")

	urls := []string{
		"https://go-web-crawler.dev",      // already seen
		"https://go-web-crawler.dev/help", // new
		"https://go-web-crawler.dev/blog", // new
	}

	newURLs := tracker.MarkAndFilterNewURLs(urls)

	if len(newURLs) != 2 {
		t.Errorf("expected 2 new URLs, got %d", len(newURLs))
	}
	if tracker.GetSeenCount() != 3 {
		t.Errorf("expected 3 total URLs, got %d", tracker.GetSeenCount())
	}
}

func TestURLTracker_Concurrent(t *testing.T) {
	tracker := NewURLTracker()
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			url := "https://go-web-crawler.dev/page" + string(rune('0'+id))
			tracker.MarkAsSeen(url)
			tracker.IsSeen(url)
		}(i)
	}

	wg.Wait()

	if tracker.GetSeenCount() != 10 {
		t.Errorf("expected 10 URLs after concurrent operations, got %d", tracker.GetSeenCount())
	}
}
