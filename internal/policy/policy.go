package policy

import (
	"context"
	"fmt"
)

// Decision represents the result of a policy evaluation.
type Decision struct {
	Allowed bool
	Query   string // The (possibly rewritten) query
	Rule    string // The matching rule name
}

// Engine evaluates queries against loaded policies.
type Engine struct {
	policies []Rule
}

// Rule represents a single policy rule.
type Rule struct {
	Name    string   `yaml:"name"`
	Agents  []string `yaml:"agents"`
	Actions []string `yaml:"actions"` // select, insert, update, delete
	Tables  []string `yaml:"tables"`
	Filter  string   `yaml:"filter,omitempty"`  // WHERE clause injection
	Strip   []string `yaml:"strip,omitempty"`   // PII columns to strip
	Rewrite string   `yaml:"rewrite,omitempty"` // Query rewrite template
}

// New creates a policy engine from loaded rules.
func New(rules []Rule) *Engine {
	return &Engine{policies: rules}
}

// Evaluate checks a query against all policies.
func (e *Engine) Evaluate(ctx context.Context, agent string, query string) (*Decision, error) {
	for _, rule := range e.policies {
		if rule.Agents != nil && !contains(rule.Agents, agent) {
			continue
		}
		// TODO: parse query, match against rule, apply rewrite/strip
		return &Decision{
			Allowed: true,
			Query:   query,
			Rule:    rule.Name,
		}, nil
	}
	return nil, fmt.Errorf("no matching policy for agent %s", agent)
}

func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
