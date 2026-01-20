package perplexity

import "time"

const (
	RawResponseHeader     = "X-Stainless-Raw-Response"
	OverrideCastToHeader  = "____stainless_override_cast_to"
	DefaultTimeout        = 900 * time.Second
	DefaultConnectTimeout = 5 * time.Second
	DefaultMaxRetries     = 2
	InitialRetryDelay     = 500 * time.Millisecond
	MaxRetryDelay         = 8 * time.Second
	MaxConnections        = 100
	MaxIdleConnections    = 20
	Version               = "0.1.0"
)
