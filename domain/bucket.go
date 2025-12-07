package domain

import (
	"time"

	"github.com/google/uuid"
)

type PageBucket struct {
	PageID  string
	Buckets map[time.Time]*Bucket
}

func (p *PageBucket) GetOrCreateBucket(t time.Time, duration time.Duration) *Bucket {
	key := BucketKey(t, duration)
	bucket, ok := p.Buckets[key]
	if !ok {
		bucket = NewBucket(key)
		p.Buckets[key] = bucket
	}
	return bucket
}

type Bucket struct {
	ID               string
	Start            time.Time
	TotalHits        int64
	UniqueVisitorIDs map[string]struct{}
}

func NewBucket(start time.Time) *Bucket {
	return &Bucket{
		ID:               uuid.New().String(),
		UniqueVisitorIDs: make(map[string]struct{}),
		Start:            start,
		TotalHits:        0,
	}
}

func (b Bucket) Validate() error {
	if b.ID == "" {
		return ErrInvalidID
	}
	if b.Start.IsZero() {
		return ErrInvalidStart
	}
	return nil
}

func (b *Bucket) AddHit(hit *Hit) {
	if hit.UserID != "" {
		_, exists := b.UniqueVisitorIDs[hit.UserID]
		if !exists {
			b.UniqueVisitorIDs[hit.UserID] = struct{}{}
		}
	}
	b.TotalHits++
}

func (b *Bucket) GetTotalHits() int64 {
	return b.TotalHits
}

func (b *Bucket) GetUniqueCount() int64 {
	return int64(len(b.UniqueVisitorIDs))
}

// BucketKey normalizes a timestamp to its bucket's start time
func BucketKey(t time.Time, duration time.Duration) time.Time {
	return t.Truncate(duration)
}
