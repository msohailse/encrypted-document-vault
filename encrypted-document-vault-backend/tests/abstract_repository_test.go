package tests

import (
	"context"
	"testing"
	"time"

	"ev/models"
	"ev/repositories"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// setupTestCollection creates a test collection for testing
func setupTestCollection(t *testing.T) *mongo.Collection {
	// Try to connect to MongoDB with authentication first
	ctx := context.Background()

	// Try different connection strings
	connectionStrings := []string{
		"mongodb://adminUser:KjdAkkfjk812312_01@localhost:27017/?authSource=admin",
		"mongodb://localhost:27017",
		"mongodb://mongo:27017",
	}

	var client *mongo.Client
	var err error

	for _, uri := range connectionStrings {
		client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
		if err == nil {
			// Test connection
			err = client.Ping(ctx, nil)
			if err == nil {
				break
			}
			client.Disconnect(ctx)
		}
	}

	if err != nil {
		t.Skipf("Skipping test - MongoDB not available: %v", err)
	}

	db := client.Database("test")
	collection := db.Collection("test_collection")

	// Clean up test data
	collection.Drop(ctx)

	t.Cleanup(func() {
		collection.Drop(ctx)
		client.Disconnect(ctx)
	})

	return collection
}

func TestMongoRepository_Insert(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	// Test data
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Test insert
	ctx := context.Background()
	id, err := repo.Insert(ctx, user)

	assert.NoError(t, err, "Insert should succeed")
	assert.NotNil(t, id, "Should return inserted ID")
}

func TestMongoRepository_GetById(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	// Insert test user
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, user)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test get by ID
	retrievedUser, err := repo.GetById(ctx, user.ID)
	assert.NoError(t, err, "GetById should succeed")
	assert.NotNil(t, retrievedUser, "Should return user")
	assert.Equal(t, user.Email, retrievedUser.Email, "Email should match")
	assert.Equal(t, user.Name, retrievedUser.Name, "Name should match")
}

func TestMongoRepository_UpdateById(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	// Insert test user
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      "Original Name",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, user)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test update
	update := map[string]interface{}{
		"name": "Updated Name",
	}

	err = repo.UpdateById(ctx, user.ID, update)
	assert.NoError(t, err, "Update should succeed")

	// Verify update
	updatedUser, err := repo.GetById(ctx, user.ID)
	assert.NoError(t, err, "GetById should succeed")
	assert.Equal(t, "Updated Name", updatedUser.Name, "Name should be updated")
}

func TestMongoRepository_DeleteById(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	// Insert test user
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err := repo.Insert(ctx, user)
	assert.NoError(t, err, "Setup insert should succeed")

	// Test delete
	err = repo.DeleteById(ctx, user.ID)
	assert.NoError(t, err, "Delete should succeed")

	// Verify deletion
	_, err = repo.GetById(ctx, user.ID)
	assert.Error(t, err, "GetById should fail after deletion")
}

func TestMongoRepository_GetByIdNotFound(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	ctx := context.Background()
	nonExistentID := primitive.NewObjectID()

	// Test get by non-existent ID
	_, err := repo.GetById(ctx, nonExistentID)
	assert.Error(t, err, "GetById should fail for non-existent ID")
	assert.Equal(t, mongo.ErrNoDocuments, err, "Should return ErrNoDocuments")
}

func TestMongoRepository_UpdateByIdNotFound(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	ctx := context.Background()
	nonExistentID := primitive.NewObjectID()

	// Test update non-existent ID
	update := map[string]interface{}{
		"name": "Updated Name",
	}

	err := repo.UpdateById(ctx, nonExistentID, update)
	assert.NoError(t, err, "Update should succeed even for non-existent ID (MongoDB behavior)")
}

func TestMongoRepository_DeleteByIdNotFound(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoRepository[models.User](collection)

	ctx := context.Background()
	nonExistentID := primitive.NewObjectID()

	// Test delete non-existent ID
	err := repo.DeleteById(ctx, nonExistentID)
	assert.NoError(t, err, "Delete should succeed even for non-existent ID (MongoDB behavior)")
}
