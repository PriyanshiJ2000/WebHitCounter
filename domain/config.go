package domain

import "time"

type Config struct {
	ShardCount      int           // number of shards to distribute the data
	BucketDuration  time.Duration // duration of each bucket
	RetentionPeriod time.Duration // duration of data retention
	CounterType     CounterType   // type of counter
	CleanupInterval time.Duration // interval of cleanup
}

type CounterType string

const (
	CounterTypeTotalHits      CounterType = "total_hits"
	CounterTypeUniqueVisitors CounterType = "unique_visitors"
	CounterTypeHybrid         CounterType = "hybrid"
)

func (c CounterType) IsValid() bool {
	return c == CounterTypeTotalHits || c == CounterTypeUniqueVisitors || c == CounterTypeHybrid
}

func (c *Config) Validate() error {
	if c.ShardCount <= 0 {
		return ErrInvalidShardCount
	}
	if c.BucketDuration <= 0 {
		return ErrInvalidBucketDuration
	}
	if c.RetentionPeriod <= 0 {
		return ErrInvalidRetentionPeriod
	}
	if !c.CounterType.IsValid() {
		return ErrInvalidCounterType
	}
	if c.CleanupInterval <= 0 {
		return ErrInvalidCleanupInterval
	}
	return nil
}

func DefaultConfig() *Config {
	return &Config{
		ShardCount:      16,
		BucketDuration:  1 * time.Minute,
		RetentionPeriod: 1 * time.Hour,
		CounterType:     CounterTypeTotalHits,
		CleanupInterval: 1 * time.Minute,
	}
}
