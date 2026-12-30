// Package rules turns typed, redacted facts into evidence-backed findings.
package rules

type State string

const (
	Pass    State = "PASS"
	Warning State = "WARNING"
	Error   State = "ERROR"
	Skipped State = "SKIPPED"
	Unknown State = "UNKNOWN"
)

type Definition struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Expected    string `json:"expected"`
	Remediation string `json:"remediation"`
	Limitations string `json:"limitations"`
}

type Finding struct {
	Definition
	State        State  `json:"state"`
	Severity     string `json:"severity"`
	Evidence     string `json:"evidence"`
	Source       string `json:"source"`
	Verification string `json:"verification"`
}

type Scope struct {
	Source string   `json:"source"`
	Types  []string `json:"types"`
}

type Report struct {
	Version  string    `json:"version"`
	Projects int       `json:"projects"`
	Scopes   []Scope   `json:"scopes"`
	Findings []Finding `json:"findings"`
}

func (r Report) ExitCode() int {
	for _, f := range r.Findings {
		if f.State == Error {
			return 1
		}
	}
	return 0
}
