package domain

import "errors"

var (
	// Config errors
	ErrInvalidConfig     = errors.New("invalid configuration")
	ErrInvalidBucketSize = errors.New("bucket size must be positive")
	ErrInvalidRetention  = errors.New("retention period must be positive")
	ErrInvalidShardCount = errors.New("shard count must be positive")

	// Request errors
	ErrInvalidPageID    = errors.New("page ID cannot be empty")
	ErrInvalidTimeRange = errors.New("invalid time range")

	// Storage errors
	ErrPageNotFound   = errors.New("page not found")
	ErrBucketNotFound = errors.New("bucket not found")

	// Operation errors
	ErrCounterClosed = errors.New("counter is closed")

	// Validation errors
	ErrInvalidCounterType     = errors.New("invalid counter type")
	ErrInvalidBucketDuration  = errors.New("bucket duration must be positive")
	ErrInvalidRetentionPeriod = errors.New("retention period must be positive")
	ErrInvalidCleanupInterval = errors.New("cleanup interval must be positive")
	ErrInvalidID              = errors.New("ID cannot be empty")
	ErrInvalidUserID          = errors.New("user ID cannot be empty")
	ErrInvalidTimestamp       = errors.New("timestamp cannot be zero")
	ErrInvalidStart           = errors.New("start time cannot be zero")
	ErrInvalidEnd             = errors.New("end time cannot be zero")
	ErrInvalidTotalHits       = errors.New("total hits must be positive")
	ErrInvalidUniqueVisitors  = errors.New("unique visitors must be positive")
	ErrInvalidHybridHits      = errors.New("hybrid hits must be positive")
	ErrInvalidDuration        = errors.New("duration must be positive")
)
