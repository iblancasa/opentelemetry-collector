// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package memorylimiter // import "go.opentelemetry.io/collector/internal/memorylimiter"

import (
	"errors"

	"go.opentelemetry.io/collector/component"
)

var (
	errCheckIntervalOutOfRange        = errors.New("'check_interval' must be greater than zero")
	errInconsistentGCMinInterval      = errors.New("'min_gc_interval_when_soft_limited' should be larger than 'min_gc_interval_when_hard_limited'")
	errInconsistentGCMaxInterval      = errors.New("'max_gc_interval_when_soft_limited' should be larger than or equal to 'max_gc_interval_when_hard_limited' (when both are set)")
	errInconsistentGCMaxSoftInterval  = errors.New("'max_gc_interval_when_soft_limited' must be greater than or equal to 'min_gc_interval_when_soft_limited' (or 0 to disable)")
	errInconsistentGCMaxHardInterval  = errors.New("'max_gc_interval_when_hard_limited' must be greater than or equal to 'min_gc_interval_when_hard_limited' (or 0 to disable)")
	errNegativeGCMaxSoftInterval      = errors.New("'max_gc_interval_when_soft_limited' must be non-negative")
	errNegativeGCMaxHardInterval      = errors.New("'max_gc_interval_when_hard_limited' must be non-negative")
	errLimitOutOfRange                = errors.New("'limit_mib' or 'limit_percentage' must be greater than zero")
	errSpikeLimitOutOfRange           = errors.New("'spike_limit_mib' must be smaller than 'limit_mib'")
	errSpikeLimitPercentageOutOfRange = errors.New("'spike_limit_percentage' must be smaller than 'limit_percentage'")
	errLimitPercentageOutOfRange      = errors.New(
		"'limit_percentage' and 'spike_limit_percentage' must be greater than zero and less than or equal to hundred",
	)
)

var _ component.Config = (*Config)(nil)

// validateConfig checks if the memory limiter configuration is valid.
func validateConfig(cfg *Config) error {
	if cfg.CheckInterval <= 0 {
		return errCheckIntervalOutOfRange
	}
	if cfg.MinGCIntervalWhenSoftLimited < cfg.MinGCIntervalWhenHardLimited {
		return errInconsistentGCMinInterval
	}
	if cfg.MaxGCIntervalWhenSoftLimited < 0 {
		return errNegativeGCMaxSoftInterval
	}
	if cfg.MaxGCIntervalWhenHardLimited < 0 {
		return errNegativeGCMaxHardInterval
	}
	if cfg.MaxGCIntervalWhenSoftLimited > 0 && cfg.MaxGCIntervalWhenSoftLimited < cfg.MinGCIntervalWhenSoftLimited {
		return errInconsistentGCMaxSoftInterval
	}
	if cfg.MaxGCIntervalWhenHardLimited > 0 && cfg.MaxGCIntervalWhenHardLimited < cfg.MinGCIntervalWhenHardLimited {
		return errInconsistentGCMaxHardInterval
	}
	// Mirror the MinSoft >= MinHard invariant for the max pair: when both
	// caps are enabled, the soft cap should not be tighter than the hard cap
	// (it would mean a smaller backoff ceiling for the less-urgent path,
	// which is almost always a typo).
	if cfg.MaxGCIntervalWhenSoftLimited > 0 && cfg.MaxGCIntervalWhenHardLimited > 0 &&
		cfg.MaxGCIntervalWhenSoftLimited < cfg.MaxGCIntervalWhenHardLimited {
		return errInconsistentGCMaxInterval
	}
	if cfg.MemoryLimitMiB == 0 && cfg.MemoryLimitPercentage == 0 {
		return errLimitOutOfRange
	}
	if cfg.MemoryLimitPercentage > 100 || cfg.MemorySpikePercentage > 100 {
		return errLimitPercentageOutOfRange
	}
	if cfg.MemoryLimitMiB > 0 && cfg.MemoryLimitMiB <= cfg.MemorySpikeLimitMiB {
		return errSpikeLimitOutOfRange
	}
	if cfg.MemoryLimitPercentage > 0 && cfg.MemoryLimitPercentage <= cfg.MemorySpikePercentage {
		return errSpikeLimitPercentageOutOfRange
	}
	return nil
}

// GarbageCollectorConfig defines configuration for garbage collection.
type GarbageCollectorConfig struct{}

// getDefaultGarbageCollector returns the default garbage collector configuration.
func getDefaultGarbageCollector() GarbageCollectorConfig {
	return GarbageCollectorConfig{}
}
