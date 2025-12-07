package repository

import (
	"context"
	"hash/fnv"
	"log"
	"sync"
	"time"
	"webHitCounter/domain"
)

type counterShard struct {
	pageBuckets map[string]*domain.PageBucket // pageID -> pageBucket
	mu          sync.RWMutex
}

func newCounterShard() *counterShard {
	return &counterShard{
		pageBuckets: make(map[string]*domain.PageBucket),
		mu:          sync.RWMutex{},
	}
}

type shardedCounterRepository struct {
	config     *domain.Config
	shardCount uint32
	shardMask  uint32          // For fast modulo when shardCount is power of 2
	shards     []*counterShard // Using slice for O(1) access (faster than map)
}

func NewShardedCounterRepository(shardCount int, config *domain.Config) *shardedCounterRepository {
	if shardCount <= 0 {
		shardCount = 16
	}

	count := nextPowerOf2(uint32(shardCount))
	shards := make([]*counterShard, count)
	for i := uint32(0); i < count; i++ {
		shards[i] = newCounterShard()
	}
	return &shardedCounterRepository{
		config:     config,
		shardCount: count,
		shardMask:  count - 1, // For fast modulo: hash & mask
		shards:     shards,
	}
}

func nextPowerOf2(n uint32) uint32 {
	if n == 0 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	return n + 1
}

func (r *shardedCounterRepository) getShard(pageID string) *counterShard {
	h := fnv.New32a()
	h.Write([]byte(pageID))
	return r.shards[h.Sum32()&r.shardMask]
}

func (r *shardedCounterRepository) RecordHit(ctx context.Context, hit *domain.Hit) error {
	log.Printf("Recording hit for pageID: %s, userID: %s, timestamp: %s", hit.PageID, hit.UserID, hit.Timestamp)
	shard := r.getShard(hit.PageID)
	shard.mu.Lock()
	defer shard.mu.Unlock()
	pageBucket, exists := shard.pageBuckets[hit.PageID]
	if !exists {
		pageBucket = &domain.PageBucket{
			PageID:  hit.PageID,
			Buckets: make(map[time.Time]*domain.Bucket),
		}
		shard.pageBuckets[hit.PageID] = pageBucket
		log.Printf("Created new page bucket for pageID: %s", hit.PageID)
	}
	pageBucket.GetOrCreateBucket(hit.Timestamp, r.config.BucketDuration).AddHit(hit)
	return nil
}

func (r *shardedCounterRepository) GetCount(ctx context.Context, query *domain.HitQuery) (*domain.HitResult, error) {
	shard := r.getShard(query.PageID)
	shard.mu.RLock()
	defer shard.mu.RUnlock()
	// there can be number of buckets between start and end, so we need to sum up the hits
	totalHits := int64(0)
	uniqueVisitors := int64(0)
	pageBucket, exists := shard.pageBuckets[query.PageID]
	if !exists {
		return nil, domain.ErrPageNotFound
	}
	usersSeen := make(map[string]struct{})
	for _, bucket := range pageBucket.Buckets {
		if !bucket.Start.Before(query.Start) && bucket.Start.Before(query.End) {
			totalHits += bucket.GetTotalHits()
			for userID := range bucket.UniqueVisitorIDs {
				if _, exists := usersSeen[userID]; !exists {
					usersSeen[userID] = struct{}{}
					uniqueVisitors++
				}
			}
		}
	}
	return &domain.HitResult{
		TotalHits:      totalHits,
		UniqueVisitors: uniqueVisitors,
		Start:          query.Start,
		End:            query.End,
		PageID:         query.PageID,
	}, nil
}

func (r *shardedCounterRepository) GetPageBuckets(ctx context.Context, pageID string) ([]domain.Bucket, error) {
	shard := r.getShard(pageID)
	shard.mu.RLock()
	defer shard.mu.RUnlock()
	pageBucket, exists := shard.pageBuckets[pageID]
	if !exists {
		return nil, domain.ErrPageNotFound
	}
	buckets := make([]domain.Bucket, 0)
	for _, bucket := range pageBucket.Buckets {
		buckets = append(buckets, *bucket)
	}
	return buckets, nil
}

func (r *shardedCounterRepository) DeleteExpiredBuckets(ctx context.Context, before time.Time) error {
	for _, shard := range r.shards {
		shard.mu.Lock()
		for _, pageBucket := range shard.pageBuckets {
			for _, bucket := range pageBucket.Buckets {
				if bucket.Start.Before(before) {
					delete(pageBucket.Buckets, bucket.Start)
				}
			}
		}
		shard.mu.Unlock()
	}
	return nil
}

func (r *shardedCounterRepository) Close() error {
	for _, shard := range r.shards {
		shard.mu.Lock()
		shard.pageBuckets = make(map[string]*domain.PageBucket)
		shard.mu.Unlock()
	}
	return nil
}
