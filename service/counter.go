package service

import (
	"context"
	"sync"
	"time"
	"webHitCounter/domain"
	"webHitCounter/repository"
)

type CounterService interface {
	RecordHit(ctx context.Context, hit *domain.Hit) error
	GetCount(ctx context.Context, query *domain.HitQuery) (*domain.HitResult, error)
	GetCountForDuration(ctx context.Context, pageID string, duration time.Duration) (*domain.HitResult, error)
	GetPageBuckets(ctx context.Context, pageID string) ([]domain.Bucket, error)
	DeleteExpiredBuckets(ctx context.Context, before time.Time) error
	Close() error
}

type counterService struct {
	repository repository.CounterRepository
	config     *domain.Config
	stopCh     chan struct{}
	wg         sync.WaitGroup
}

func NewCounterService(repository repository.CounterRepository, config *domain.Config) CounterService {
	cs := &counterService{
		repository: repository,
		config:     config,
		stopCh:     make(chan struct{}),
		wg:         sync.WaitGroup{},
	}
	cs.startCleanupRoutine()
	return cs
}

func (cs *counterService) RecordHit(ctx context.Context, hit *domain.Hit) error {
	if err := hit.Validate(); err != nil {
		return err
	}
	if hit.Timestamp.After(time.Now()) {
		return domain.ErrInvalidTimestamp
	}
	if hit.Timestamp.Before(time.Now().Add(-cs.config.RetentionPeriod)) {
		return domain.ErrInvalidTimestamp
	}
	return cs.repository.RecordHit(ctx, hit)
}

func (cs *counterService) GetCount(ctx context.Context, query *domain.HitQuery) (*domain.HitResult, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return cs.repository.GetCount(ctx, query)
}

func (cs *counterService) GetPageBuckets(ctx context.Context, pageID string) ([]domain.Bucket, error) {
	if pageID == "" {
		return nil, domain.ErrInvalidPageID
	}
	return cs.repository.GetPageBuckets(ctx, pageID)
}

func (cs *counterService) DeleteExpiredBuckets(ctx context.Context, before time.Time) error {
	if before.IsZero() {
		return domain.ErrInvalidTimestamp
	}
	if before.After(time.Now()) {
		return domain.ErrInvalidTimestamp
	}
	return cs.repository.DeleteExpiredBuckets(ctx, before)
}

func (cs *counterService) GetCountForDuration(ctx context.Context, pageID string, duration time.Duration) (*domain.HitResult, error) {
	if pageID == "" {
		return nil, domain.ErrInvalidPageID
	}
	if duration <= 0 {
		return nil, domain.ErrInvalidDuration
	}

	now := time.Now()
	query := &domain.HitQuery{
		PageID: pageID,
		Start:  now.Add(-duration),
		End:    now,
	}
	return cs.GetCount(ctx, query)
}

func (cs *counterService) startCleanupRoutine() {
	ticker := time.NewTicker(cs.config.CleanupInterval)
	cs.wg.Add(1)
	go func() {
		defer ticker.Stop()
		defer cs.wg.Done()
		for {
			select {
			case <-ticker.C:
				cs.DeleteExpiredBuckets(context.Background(), time.Now().Add(-cs.config.RetentionPeriod))
			case <-cs.stopCh:
				return
			}
		}
	}()
}

func (cs *counterService) Close() error {
	close(cs.stopCh)
	cs.wg.Wait()
	return cs.repository.Close()
}
