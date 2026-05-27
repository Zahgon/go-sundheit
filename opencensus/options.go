package opencensus

type Option func(*MetricsListener)

// WithClassification set custom classification for metrics
func WithClassification(classification string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithLivenessClassification sets the classification to "liveness"
func WithLivenessClassification() Option { _ = "STUB: not implemented"; return *new(Option) }

// WithReadinessClassification sets the classification to "readiness"
func WithReadinessClassification() Option { _ = "STUB: not implemented"; return *new(Option) }

// WithStartupClassification sets the classification to "startup"
func WithStartupClassification() Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDefaults() Option { _ = "STUB: not implemented"; return *new(Option) }
