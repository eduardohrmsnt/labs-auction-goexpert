package auction

import (
	"context"
	"os"
	"time"

	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}

type AuctionRepository struct {
	Collection      *mongo.Collection
	auctionDuration time.Duration
	closeAuctionFn  func(ctx context.Context, auctionID string) error
}

const (
	defaultAuctionDuration = time.Minute * 5
	auctionCloseTimeout    = time.Second * 5
)

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	repository := &AuctionRepository{
		Collection:      database.Collection("auctions"),
		auctionDuration: getAuctionDuration(),
	}
	repository.closeAuctionFn = repository.updateAuctionStatusToCompleted
	return repository
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	ar.startAuctionExpirationWatcher(auctionEntity.Id, auctionEntity.Timestamp)

	return nil
}

func (ar *AuctionRepository) startAuctionExpirationWatcher(auctionID string, createdAt time.Time) {
	go ar.monitorAuctionExpiration(auctionID, createdAt)
}

func (ar *AuctionRepository) monitorAuctionExpiration(auctionID string, createdAt time.Time) {
	expirationTime := createdAt.Add(ar.effectiveAuctionDuration())
	waitDuration := time.Until(expirationTime)

	if waitDuration > 0 {
		timer := time.NewTimer(waitDuration)
		defer timer.Stop()
		<-timer.C
	}

	ar.closeAuctionIfExpired(auctionID, expirationTime)
}

func (ar *AuctionRepository) closeAuctionIfExpired(auctionID string, expirationTime time.Time) {
	if time.Now().Before(expirationTime) {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), auctionCloseTimeout)
	defer cancel()

	if ar.closeAuctionFn == nil {
		ar.closeAuctionFn = ar.updateAuctionStatusToCompleted
	}

	if err := ar.closeAuctionFn(ctx, auctionID); err != nil {
		logger.Error("Error trying to close expired auction "+auctionID, err)
	}
}

func (ar *AuctionRepository) updateAuctionStatusToCompleted(ctx context.Context, auctionID string) error {
	filter := bson.M{
		"_id":    auctionID,
		"status": auction_entity.Active,
	}
	update := bson.M{
		"$set": bson.M{"status": auction_entity.Completed},
	}

	_, err := ar.Collection.UpdateOne(ctx, filter, update)
	return err
}

func (ar *AuctionRepository) effectiveAuctionDuration() time.Duration {
	if ar.auctionDuration <= 0 {
		ar.auctionDuration = getAuctionDuration()
	}

	if ar.auctionDuration <= 0 {
		return defaultAuctionDuration
	}

	return ar.auctionDuration
}

func getAuctionDuration() time.Duration {
	interval := os.Getenv("AUCTION_INTERVAL")
	duration, err := time.ParseDuration(interval)
	if err != nil {
		return defaultAuctionDuration
	}

	return duration
}
