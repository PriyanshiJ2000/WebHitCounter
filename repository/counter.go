package repository

import (
	"context"
	"time"
	"webHitCounter/domain"
)

type CounterRepository interface {
	RecordHit(ctx context.Context, hit *domain.Hit) error
	GetCount(ctx context.Context, query *domain.HitQuery) (*domain.HitResult, error)
	GetPageBuckets(ctx context.Context, pageID string) ([]domain.Bucket, error)
	DeleteExpiredBuckets(ctx context.Context, before time.Time) error
	Close() error
}
