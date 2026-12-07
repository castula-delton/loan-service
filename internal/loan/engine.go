go package loan

import (
	"context"
	"errors"
	"time"

	"github.com/example/loan-service/internal/bureau"
	"github.com/example/loan-service/internal/clock"
)

// Engine evaluates loan applications against some policy.
type Engine struct {
	Rules  []Rule
	Clock  clock.Clock
	Bureau bureau.CreditBureau
	Cache  *bureau.Cache
	Policy Policy
}

// NewEngine wires an engine from its dependencies.
func NewEngine(rules []Rule, clk clock.Clock, cb bureau.CreditBureau, cache *bureau.Cache, policy Policy) *Engine {
	return &Engine{Rules: rules, Clock: clk, Bureau: cb, Cache: cache, Policy: policy}
}

// BuildRules constructs the rule set described by a policy.
func BuildRules(p Policy) []Rule {
	return []Rule{
		AgeRule{Min: p.Rules.Age.Min, Max: p.Rules.Age.Max},
		AmountRule{Min: p.Rules.Amount.Min, Max: p.Rules.Amount.Max},
		EmploymentRule{MinYears: p.Rules.Employment.MinYears},
	}
}

// Evaluate resolves a credit score (cache or bureau) and applies the rules.
func (e *Engine) Evaluate(ctx context.Context, app Application) (Result, error) {
	score, source, err := e.resolveScore(ctx, app.ApplicantID)
	if err != nil {
		return Result{}, err
	}
	if source == "" {
		// The bureau did not respond before the timeout: the naive failure path.
		return Result{Status: Pending}, nil
	}

	for _, rule := range e.Rules {
		if reason := rule.Check(ctx, app, score); reason != nil {
			return Result{
				Status:      Declined,
				Reasons:     []Reason{*reason},
				Score:       score.Value,
				ScoreSource: source,
			}, nil
		}
	}

	return Result{
		Status:      Approved,
		Score:       score.Value,
		ScoreSource: source,
	}, nil
}

// resolveScore returns the score, its source ("cache" or "live"), and an error.
// An empty source with a nil error means the bureau timed out.
func (e *Engine) resolveScore(ctx context.Context, applicantID string) (bureau.Score, string, error) {
	if cached, ok := e.Cache.Get(applicantID); ok && !e.isStale(cached) {
		return cached, "cache", nil
	}

	timeout := time.Duration(e.Policy.BureauTimeoutMS) * time.Millisecond
	fetchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel() // 800ms budget

	score, err := e.Bureau.Fetch(fetchCtx, applicantID) // Fetch call
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(fetchCtx.Err(), context.DeadlineExceeded) {
			return bureau.Score{}, "", nil
		}
		return bureau.Score{}, "", err
	}

	e.Cache.Set(applicantID, score)
	return score, "live", nil
}

func (e *Engine) isStale(score bureau.Score) bool {
	if e.Policy.StaleScoreAfterDays <= 0 {
		return false
	}
	maxAge := time.Duration(e.Policy.StaleScoreAfterDays) * 24 * time.Hour
	return e.Clock.Now().Sub(score.AsOf) > maxAge
}
