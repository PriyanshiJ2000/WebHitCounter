package domain

import (
	"time"

	"github.com/google/uuid"
)

type Hit struct {
	ID        string
	PageID    string
	UserID    string
	Timestamp time.Time
	Metadata  map[string]interface{}
}

func NewHit(pageID, userID string, timestamp time.Time, metadata map[string]interface{}) *Hit {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	return &Hit{
		ID:        uuid.New().String(),
		PageID:    pageID,
		UserID:    userID,
		Timestamp: timestamp,
		Metadata:  metadata,
	}
}

func (h Hit) Validate() error {
	if h.ID == "" {
		return ErrInvalidID
	}
	if h.PageID == "" {
		return ErrInvalidPageID
	}
	if h.Timestamp.IsZero() {
		return ErrInvalidTimestamp
	}
	return nil
}

type HitQuery struct {
	PageID string
	UserID string
	Start  time.Time
	End    time.Time
}

func (h HitQuery) Validate() error {
	if h.PageID == "" {
		return ErrInvalidPageID
	}
	if h.Start.IsZero() {
		return ErrInvalidStart
	}
	if h.End.IsZero() {
		return ErrInvalidEnd
	}
	if h.Start.After(h.End) {
		return ErrInvalidStart
	}
	// Optional: reject future queries
	if h.End.After(time.Now()) {
		return ErrInvalidTimeRange
	}
	return nil
}

type HitResult struct {
	PageID         string
	Start          time.Time
	End            time.Time
	TotalHits      int64
	UniqueVisitors int64
}
