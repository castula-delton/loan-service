package bureau

import (
	"context"
	"time"
)

// Score is a credit score together with the time it was produced.
type Score struct {
	Value int
	AsOf  time.Time
}

// CreditBureau fetches a credit score for an applicant.
type CreditBureau interface {
	Fetch(ctx context.Context, applicantID string) (Score, error)
}
