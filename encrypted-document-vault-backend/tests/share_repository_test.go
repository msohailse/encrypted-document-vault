package tests

import (
	"context"
	"testing"
	"time"

	"ev/models"
	"ev/repositories"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestMongoShareRepository_AddVisit(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	// Create test share
	share := models.Share{
		ID:        primitive.NewObjectID(),
		UserId:    primitive.NewObjectID(),
		FileIDs:   []primitive.ObjectID{primitive.NewObjectID()},
		Link:      "http://example.com/share/123",
		Visited:   []models.Visit{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, share)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test AddVisit
	ip := "192.168.1.1"
	fingerprint := "test-fingerprint-123"

	err = repo.AddVisit(ctx, share.ID.Hex(), ip, fingerprint)
	assert.NoError(t, err, "AddVisit should succeed")

	// Verify visit was added
	updatedShare, err := repo.GetById(ctx, share.ID)
	assert.NoError(t, err, "GetById should succeed")
	assert.Len(t, updatedShare.Visited, 1, "Should have one visit")
	assert.Equal(t, ip, updatedShare.Visited[0].IP, "IP should match")
	assert.Equal(t, fingerprint, updatedShare.Visited[0].Fingerprint, "Fingerprint should match")
}

func TestMongoShareRepository_HasVisited(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	// Create test share with existing visit
	share := models.Share{
		ID:      primitive.NewObjectID(),
		UserId:  primitive.NewObjectID(),
		FileIDs: []primitive.ObjectID{primitive.NewObjectID()},
		Link:    "http://example.com/share/123",
		Visited: []models.Visit{
			{
				IP:          "192.168.1.1",
				Fingerprint: "test-fingerprint-123",
				VisitedAt:   time.Now(),
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, share)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test HasVisited with matching IP
	hasVisited, err := repo.HasVisited(ctx, share.ID.Hex(), "192.168.1.1", "different-fingerprint")
	assert.NoError(t, err, "HasVisited should succeed")
	assert.True(t, hasVisited, "Should return true for matching IP")

	// Test HasVisited with matching fingerprint
	hasVisited, err = repo.HasVisited(ctx, share.ID.Hex(), "different-ip", "test-fingerprint-123")
	assert.NoError(t, err, "HasVisited should succeed")
	assert.True(t, hasVisited, "Should return true for matching fingerprint")

	// Test HasVisited with no match
	hasVisited, err = repo.HasVisited(ctx, share.ID.Hex(), "different-ip", "different-fingerprint")
	assert.NoError(t, err, "HasVisited should succeed")
	assert.False(t, hasVisited, "Should return false for no match")
}

func TestMongoShareRepository_GetShareById(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	// Create test share
	share := models.Share{
		ID:        primitive.NewObjectID(),
		UserId:    primitive.NewObjectID(),
		FileIDs:   []primitive.ObjectID{primitive.NewObjectID()},
		Link:      "http://example.com/share/123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, share)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test GetShareById with string ID
	retrievedShare, err := repo.GetShareById(ctx, share.ID.Hex())
	assert.NoError(t, err, "GetShareById should succeed")
	assert.NotNil(t, retrievedShare, "Should return share")
	assert.Equal(t, share.ID, retrievedShare.ID, "Share ID should match")
	assert.Equal(t, share.Link, retrievedShare.Link, "Share link should match")
}

func TestMongoShareRepository_GetShareByIdInvalidHex(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	ctx := context.Background()

	// Test GetShareById with invalid hex string
	_, err := repo.GetShareById(ctx, "invalid-hex-string")
	assert.Error(t, err, "GetShareById should fail with invalid hex")
}

func TestMongoShareRepository_GetAllSharesByUserId(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	userId := primitive.NewObjectID()

	// Create test shares
	shares := []models.Share{
		{
			ID:        primitive.NewObjectID(),
			UserId:    userId,
			FileIDs:   []primitive.ObjectID{primitive.NewObjectID()},
			Link:      "http://example.com/share/1",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        primitive.NewObjectID(),
			UserId:    userId,
			FileIDs:   []primitive.ObjectID{primitive.NewObjectID()},
			Link:      "http://example.com/share/2",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	ctx := context.Background()
	for _, share := range shares {
		_, err := repo.Insert(ctx, share)
		assert.NoError(t, err, "Setup insert should succeed")
	}

	// Test GetAllSharesByUserId
	retrievedShares, err := repo.GetAllSharesByUserId(ctx, userId)
	assert.NoError(t, err, "GetAllSharesByUserId should succeed")
	assert.Len(t, retrievedShares, 2, "Should return 2 shares")

	// Verify all shares belong to the user
	for _, share := range retrievedShares {
		assert.Equal(t, userId, share.UserId, "Share should belong to the user")
	}
}

func TestMongoShareRepository_GetAllSharesByUserIdEmpty(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	userId := primitive.NewObjectID()
	ctx := context.Background()

	// Test GetAllSharesByUserId with no shares
	retrievedShares, err := repo.GetAllSharesByUserId(ctx, userId)
	assert.NoError(t, err, "GetAllSharesByUserId should succeed")
	assert.Len(t, retrievedShares, 0, "Should return empty slice")
}

func TestMongoShareRepository_AddVisitInvalidShareId(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	ctx := context.Background()

	// Test AddVisit with invalid share ID
	err := repo.AddVisit(ctx, "invalid-share-id", "192.168.1.1", "fingerprint")
	assert.Error(t, err, "AddVisit should fail with invalid share ID")
}

func TestMongoShareRepository_HasVisitedInvalidShareId(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoShareRepository(collection)

	ctx := context.Background()

	// Test HasVisited with invalid share ID
	_, err := repo.HasVisited(ctx, "invalid-share-id", "192.168.1.1", "fingerprint")
	assert.Error(t, err, "HasVisited should fail with invalid share ID")
}
