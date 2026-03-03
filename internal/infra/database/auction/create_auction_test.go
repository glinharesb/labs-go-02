package auction

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionAutoClose(t *testing.T) {
	ctx := context.Background()

	mongoContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mongo:7",
			ExposedPorts: []string{"27017/tcp"},
			WaitingFor:   wait.ForListeningPort("27017/tcp"),
		},
		Started: true,
	})
	assert.NoError(t, err)
	defer mongoContainer.Terminate(ctx)

	endpoint, err := mongoContainer.Endpoint(ctx, "mongodb")
	assert.NoError(t, err)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(endpoint))
	assert.NoError(t, err)
	defer client.Disconnect(ctx)

	db := client.Database("test_auctions")

	os.Setenv("AUCTION_INTERVAL", "2s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	repo := NewAuctionRepository(db)

	auctionEntity, createErr := auction_entity.CreateAuction(
		"Product Test",
		"Category Test",
		"Description for testing auto close",
		auction_entity.New,
	)
	assert.Nil(t, createErr)

	insertErr := repo.CreateAuction(ctx, auctionEntity)
	assert.Nil(t, insertErr)

	found, findErr := repo.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, findErr)
	assert.Equal(t, auction_entity.Active, found.Status)

	time.Sleep(4 * time.Second)

	closed, findErr := repo.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, findErr)
	assert.Equal(t, auction_entity.Completed, closed.Status)
}
