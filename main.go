package main

import (
	"context"
	"fmt"
	"log"
	"time"
	"webHitCounter/domain"
	"webHitCounter/repository"
	"webHitCounter/service"
)

func main() {
	ctx := context.Background()
	config := domain.DefaultConfig()
	repo := repository.NewShardedCounterRepository(config.ShardCount, config)
	counterSvc := service.NewCounterService(repo, config)
	defer counterSvc.Close()

	// Record hits using NewHit constructor (generates ID)
	hits := []*domain.Hit{
		domain.NewHit("Page1", "User1", time.Now(), nil),
		domain.NewHit("Page1", "User2", time.Now(), nil),
		domain.NewHit("Page1", "User2", time.Now(), nil), // Same user, different hit
		domain.NewHit("Page1", "User3", time.Now(), nil),
		domain.NewHit("Page2", "User1", time.Now(), nil),
	}

	for _, hit := range hits {
		if err := counterSvc.RecordHit(ctx, hit); err != nil {
			log.Printf("Failed to record hit: %v", err)
		}
	}

	// Query counts
	result, err := counterSvc.GetCountForDuration(ctx, "Page1", 5*time.Minute)
	if err != nil {
		log.Fatalf("Failed to get count: %v", err)
	}

	fmt.Printf("Page: %s\n", result.PageID)
	fmt.Printf("Total Hits: %d\n", result.TotalHits)
	fmt.Printf("Unique Visitors: %d\n", result.UniqueVisitors)
	fmt.Printf("Time Range: %s to %s\n", result.Start.Format(time.RFC3339), result.End.Format(time.RFC3339))
}
