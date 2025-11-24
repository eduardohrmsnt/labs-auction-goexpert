package auction

import (
	"context"
	"testing"
	"time"
)

func TestMonitorAuctionExpirationClosesAuctionAutomatically(t *testing.T) {
	repo := &AuctionRepository{
		auctionDuration: time.Millisecond * 50,
	}

	closeCh := make(chan string, 1)
	repo.closeAuctionFn = func(ctx context.Context, auctionID string) error {
		closeCh <- auctionID
		return nil
	}

	go repo.monitorAuctionExpiration("auction-123", time.Now())

	select {
	case auctionID := <-closeCh:
		if auctionID != "auction-123" {
			t.Fatalf("expected auction id auction-123, got %s", auctionID)
		}
	case <-time.After(time.Second):
		t.Fatal("expected auction to be closed automatically")
	}
}
