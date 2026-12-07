package loan

import (
	"context"
	"fmt"

	"github.com/example/loan-service/internal/bureau"
)

// Rule checks a single aspect of an application.
type Rule interface {
	Check(ctx context.Context, app Application, score bureau.Score) *Reason
}

// AgeRule rejects applicants outside the configured age range.
type AgeRule struct {
	Min int
	Max int
}

func (r AgeRule) Check(_ context.Context, app Application, _ bureau.Score) *Reason {
	if app.Age < r.Min || app.Age > r.Max {
		return &Reason{
			Code:    "AGE_OUT_OF_RANGE",
			Message: fmt.Sprintf("age %d is outside the allowed range %d-%d", app.Age, r.Min, r.Max),
		}
	}
	return nil
}

// AmountRule rejects requests outside the configured amount range.
type AmountRule struct {
	Min int
	Max int
}

func (r AmountRule) Check(_ context.Context, app Application, _ bureau.Score) *Reason {
	if app.RequestedAmount < r.Min || app.RequestedAmount > r.Max {
		return &Reason{
			Code:    "AMOUNT_OUT_OF_RANGE",
			Message: fmt.Sprintf("requested amount %d is outside the allowed range %d-%d", app.RequestedAmount, r.Min, r.Max),
		}
	}
	return nil
}

// EmploymentRule rejects applicants with too little employment history.
type EmploymentRule struct {
	MinYears int
}

func (r EmploymentRule) Check(_ context.Context, app Application, _ bureau.Score) *Reason {
	if app.EmploymentYears < r.MinYears {
		return &Reason{
			Code:    "INSUFFICIENT_EMPLOYMENT",
			Message: fmt.Sprintf("employment of %d year(s) is below the required %d", app.EmploymentYears, r.MinYears),
		}
	}
	return nil
}
