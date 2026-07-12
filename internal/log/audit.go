package audit

import (
	"log/slog"
	"os"

	"github.com/khwezimnyandu/patchward/internal/config"
)

// Logger handles audit logging of all proxy decisions.
type Logger struct {
	enabled bool
}

// Entry represents a single audit log entry.
type Entry struct {
	Query      string `json:"query"`
	Decision   string `json:"decision"` // allow, block, rewrite
	User       string `json:"user"`
	LatencyMs  int64  `json:"latency_ms"`
	Timestamp  string `json:"timestamp"`
	PolicyRule string `json:"policy_rule,omitempty"`
}

// New creates an audit logger.
func New(cfg *config.Config) (*Logger, error) {
	return &Logger{
		enabled: true,
	}, nil
}

// Log records an audit entry.
func (l *Logger) Log(entry any) error {
	slog.Info("audit", "entry", entry)
	return nil
}

// Close cleans up audit logger resources.
func (l *Logger) Close() error {
	return nil
}

var _ interface {
	Log(any) error
	Close() error
} = (*Logger)(nil)

func init() {
	// Ensure slog is set up early
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}
