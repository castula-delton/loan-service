package loan

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/loan-service/internal/bureau"
	"github.com/example/loan-service/internal/clock"
)

func testPolicy() Policy {
	return Policy{
		BureauTimeoutMS:     50,
		StaleScoreAfterDays: 90,
		Rules: PolicyRule{
			Age:        AgeThreshold{Min: 18, Max: 75},
			Amount:     AmountThreshold{Min: 1000, Max: 50000},
			Employment: EmploymentThreshold{MinYears: 1},
		},
	}
}

func validApp() Application {
	return Application{
		ApplicantID:     "app-1",
		Age:             30,
		RequestedAmount: 10000,
		EmploymentYears: 3,
	}
}

func TestRules(t *testing.T) {
	now := time.Now()
	score := bureau.Score{Value: 700, AsOf: now}

	tests := []struct {
		name string
		rule Rule
		app  Application
		want bool // true when a decline reason is expected
	}{
		{"age below minimum", AgeRule{Min: 18, Max: 75}, Application{Age: 17}, true},
		{"age above maximum", AgeRule{Min: 18, Max: 75}, Application{Age: 76}, true},
		{"age in range", AgeRule{Min: 18, Max: 75}, Application{Age: 30}, false},
		{"amount below minimum", AmountRule{Min: 1000, Max: 50000}, Application{RequestedAmount: 500}, true},
		{"amount above maximum", AmountRule{Min: 1000, Max: 50000}, Application{RequestedAmount: 60000}, true},
		{"amount in range", AmountRule{Min: 1000, Max: 50000}, Application{RequestedAmount: 10000}, false},
		{"employment too short", EmploymentRule{MinYears: 1}, Application{EmploymentYears: 0}, true},
		{"employment sufficient", EmploymentRule{MinYears: 1}, Application{EmploymentYears: 3}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rule.Check(context.Background(), tt.app, score)
			if (got != nil) != tt.want {
				t.Fatalf("declined = %v, want %v", got != nil, tt.want)
			}
		})
	}
}

func TestEvaluateHappyPath(t *testing.T) {
	now := time.Now()
	policy := testPolicy()
	cb := &bureau.FakeBureau{Score: bureau.Score{Value: 720, AsOf: now}}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, bureau.NewCache(), policy)

	got, err := engine.Evaluate(context.Background(), validApp())
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if got.Status != Approved {
		t.Fatalf("status = %s, want %s", got.Status, Approved)
	}
	if got.Score != 720 {
		t.Fatalf("score = %d, want 720", got.Score)
	}
	if got.ScoreSource != "live" {
		t.Fatalf("score source = %q, want live", got.ScoreSource)
	}
}

func TestEvaluateUsesCache(t *testing.T) {
	now := time.Now()
	policy := testPolicy()
	cache := bureau.NewCache()
	cache.Set("app-1", bureau.Score{Value: 680, AsOf: now})
	cb := &bureau.FakeBureau{Err: errors.New("bureau should not be called")}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, cache, policy)

	got, err := engine.Evaluate(context.Background(), validApp())
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if got.ScoreSource != "cache" {
		t.Fatalf("score source = %q, want cache", got.ScoreSource)
	}
	if got.Score != 680 {
		t.Fatalf("score = %d, want 680", got.Score)
	}
}

func TestEvaluateTimeoutReturnsPending(t *testing.T) {
	now := time.Now()
	policy := testPolicy()
	policy.BureauTimeoutMS = 10
	cb := &bureau.FakeBureau{Delay: 100 * time.Millisecond}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, bureau.NewCache(), policy)

	got, err := engine.Evaluate(context.Background(), validApp())
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if got.Status != Pending {
		t.Fatalf("status = %s, want %s", got.Status, Pending)
	}
}

func TestEvaluateDeclines(t *testing.T) {
	now := time.Now()
	policy := testPolicy()
	cb := &bureau.FakeBureau{Score: bureau.Score{Value: 700, AsOf: now}}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, bureau.NewCache(), policy)

	app := validApp()
	app.Age = 17

	got, err := engine.Evaluate(context.Background(), app)
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if got.Status != Declined {
		t.Fatalf("status = %s, want %s", got.Status, Declined)
	}
	if len(got.Reasons) != 1 || got.Reasons[0].Code != "AGE_OUT_OF_RANGE" {
		t.Fatalf("reasons = %+v, want AGE_OUT_OF_RANGE", got.Reasons)
	}
}

func BenchmarkEvaluate(b *testing.B) {
	now := time.Now()
	policy := testPolicy()
	cb := &bureau.FakeBureau{Score: bureau.Score{Value: 720, AsOf: now}}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, bureau.NewCache(), policy)
	app := validApp()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := engine.Evaluate(context.Background(), app); err != nil {
			b.Fatalf("Evaluate returned error: %v", err)
		}
	}
}

// BenchmarkEvaluateSlowBureau is the Phase 1 latency evidence: a bureau with a
// 2s delay against the 800ms budget. PENDING results are never cached, so every
// operation re-hits the bureau and burns the full budget.
func BenchmarkEvaluateSlowBureau(b *testing.B) {
	now := time.Now()
	policy := testPolicy()
	policy.BureauTimeoutMS = 800

	cb := &bureau.FakeBureau{Delay: 2 * time.Second}
	engine := NewEngine(BuildRules(policy), clock.FakeClock{T: now}, cb, bureau.NewCache(), policy)
	app := validApp()

	pending := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := engine.Evaluate(context.Background(), app)
		if err != nil {
			b.Fatalf("Evaluate returned error: %v", err)
		}
		if res.Status == Pending {
			pending++
		}
	}
	b.StopTimer()
	b.Logf("PENDING %d/%d ops at %dms budget (bureau delay 2s)", pending, b.N, policy.BureauTimeoutMS)
}
