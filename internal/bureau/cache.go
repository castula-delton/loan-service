go package bureau
import "sync"

// Cache stores credit scores by applicant ID.
//
// NOTE: This implementation deliberately uses a plain map with no
// synchronization. It is the starting point for the concurrency exercise and
// is NOT safe for concurrent use. See mutexes.txt at the repository root.
type Cache struct {
	data map[string]Score
	mu   sync.Mutex
}

// NewCache returns an empty score cache.
func NewCache() *Cache {
	return &Cache{data: make(map[string]Score)}
}


// Get returns the cached score for applicantID and whether it was found.
func (c *Cache) Get(applicantID string) (Score, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	score, ok := c.data[applicantID]
	return score, ok
}

// Set stores the score for applicantID.
func (c *Cache) Set(applicantID string, score Score) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[applicantID] = score
}
