package bureau

import (
	"context"
	"time"
)

// FakeBureau is a configurable CreditBureau for tests.
type FakeBureau struct {
	Delay time.Duration
	Score Score
	Err   error
}

func (f *FakeBureau) Fetch(ctx context.Context, applicantID string) (Score, error) {
	if f.Delay > 0 {
		timer := time.NewTimer(f.Delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return Score{}, ctx.Err()
		}
	}
	if f.Err != nil {
		return Score{}, f.Err
	}
	return f.Score, nil
}
