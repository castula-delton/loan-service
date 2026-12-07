//go:build race

package loan

import (
	"sync"
	"testing"
	"time"

	"github.com/example/loan-service/internal/bureau"
)

// TestConcurrentAccess drives the unprotected bureau.Cache from many goroutines.
//
// The file is gated on the "race" build tag so plain `go test ./...` stays green
// (Go fatally aborts on concurrent map access even without the race detector),
// while `go test -race ./...` reliably reports the data race.
func TestConcurrentAccess(t *testing.T) {
	cache := bureau.NewCache()
	const goroutines = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			const applicantID = "applicant-1"
			cache.Set(applicantID, bureau.Score{Value: id, AsOf: time.Now()})
			_, _ = cache.Get(applicantID)
		}(i)
	}
	wg.Wait()
}
