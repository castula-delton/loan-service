package loan

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Application is an incoming loan application.
type Application struct {
	ApplicantID     string `json:"applicant_id"`
	Age             int    `json:"age"`
	RequestedAmount int    `json:"requested_amount"`
	EmploymentYears int    `json:"employment_years"`
}

// Decision is the outcome of evaluating an application.
type Decision string

const (
	Approved Decision = "APPROVED"
	Declined Decision = "DECLINED"
	Pending  Decision = "PENDING"
)

// Reason explains why an application was declined.
type Reason struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Result is the API response for an evaluation.
type Result struct {
	Status      Decision `json:"status"`
	Reasons     []Reason `json:"reasons,omitempty"`
	Score       int      `json:"score,omitempty"`
	ScoreSource string   `json:"score_source,omitempty"`
}

// Policy holds the configurable thresholds and timeouts.
type Policy struct {
	BureauTimeoutMS     int        `yaml:"bureau_timeout_ms"`
	StaleScoreAfterDays int        `yaml:"stale_score_after_days"`
	Rules               PolicyRule `yaml:"rules"`
}

// PolicyRule groups the per-rule thresholds.
type PolicyRule struct {
	Age        AgeThreshold        `yaml:"age"`
	Amount     AmountThreshold     `yaml:"amount"`
	Employment EmploymentThreshold `yaml:"employment"`
}

// AgeThreshold bounds the acceptable applicant age.
type AgeThreshold struct {
	Min int `yaml:"min"`
	Max int `yaml:"max"`
}

// AmountThreshold bounds the acceptable requested amount.
type AmountThreshold struct {
	Min int `yaml:"min"`
	Max int `yaml:"max"`
}

// EmploymentThreshold requires a minimum number of employment years.
type EmploymentThreshold struct {
	MinYears int `yaml:"min_years"`
}

// LoadPolicy reads and parses a policy YAML file.
func LoadPolicy(path string) (Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, err
	}
	var p Policy
	if err := yaml.Unmarshal(data, &p); err != nil {
		return Policy{}, err
	}
	return p, nil
}
