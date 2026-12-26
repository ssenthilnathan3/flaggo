package domain

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"sort"
	"time"
)

var identifierPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

type Flag struct {
	Key         string    `json:"key"`
	Description string    `json:"description,omitempty"`
	Enabled     bool      `json:"enabled"`
	Rollout     int       `json:"rollout"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Environment struct {
	Project     string          `json:"project"`
	Environment string          `json:"environment"`
	Version     int64           `json:"version"`
	Flags       map[string]Flag `json:"flags"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Evaluation struct {
	Project     string `json:"project"`
	Environment string `json:"environment"`
	Flag        string `json:"flag"`
	Subject     string `json:"subject,omitempty"`
	Enabled     bool   `json:"enabled"`
	Reason      string `json:"reason"`
	Version     int64  `json:"version"`
}

func NewEnvironment(project, environment string) Environment {
	return Environment{
		Project: project, Environment: environment, Flags: make(map[string]Flag),
	}
}

func ValidateIdentifier(kind, value string) error {
	if !identifierPattern.MatchString(value) {
		return fmt.Errorf("%s must match %s", kind, identifierPattern.String())
	}
	return nil
}

func (f Flag) Validate() error {
	if err := ValidateIdentifier("flag key", f.Key); err != nil {
		return err
	}
	if f.Rollout < 0 || f.Rollout > 100 {
		return fmt.Errorf("rollout must be between 0 and 100")
	}
	return nil
}

func (e Environment) SortedFlags() []Flag {
	flags := make([]Flag, 0, len(e.Flags))
	for _, flag := range e.Flags {
		flags = append(flags, flag)
	}
	sort.Slice(flags, func(i, j int) bool { return flags[i].Key < flags[j].Key })
	return flags
}

func Evaluate(environment Environment, flag Flag, subject string) Evaluation {
	result := Evaluation{
		Project: environment.Project, Environment: environment.Environment,
		Flag: flag.Key, Subject: subject, Version: environment.Version,
	}
	if !flag.Enabled {
		result.Reason = "flag_disabled"
		return result
	}
	if flag.Rollout >= 100 {
		result.Enabled = true
		result.Reason = "fully_enabled"
		return result
	}
	if flag.Rollout <= 0 {
		result.Reason = "rollout_excluded"
		return result
	}
	if subject == "" {
		result.Reason = "subject_required"
		return result
	}

	hasher := fnv.New64a()
	_, _ = fmt.Fprintf(hasher, "%s:%s:%s:%s", environment.Project, environment.Environment, flag.Key, subject)
	result.Enabled = int(hasher.Sum64()%100) < flag.Rollout
	if result.Enabled {
		result.Reason = "rollout_included"
	} else {
		result.Reason = "rollout_excluded"
	}
	return result
}
