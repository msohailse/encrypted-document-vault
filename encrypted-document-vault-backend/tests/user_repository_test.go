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
)

func TestMongoUserRepository_FindByEmail(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoUserRepository(collection)

	// Create test user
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

	// Test FindByEmail with correct email
	foundUser, err := repo.FindByEmail(ctx, "test@example.com")
	assert.NoError(t, err, "FindByEmail should succeed")
	assert.NotNil(t, foundUser, "Should return user")
	assert.Equal(t, user.Email, foundUser.Email, "Email should match")
	assert.Equal(t, user.Password, foundUser.Password, "Password should match")
}

func TestMongoUserRepository_FindByEmailNonExistent(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoUserRepository(collection)

	ctx := context.Background()

	// Test FindByEmail with non-existent email
	foundUser, err := repo.FindByEmail(ctx, "nonexistent@example.com")
	assert.NoError(t, err, "FindByEmail should succeed")
	assert.Nil(t, foundUser, "Should return nil for non-existent email")
}

func TestMongoUserRepository_FindByEmailEmpty(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoUserRepository(collection)

	ctx := context.Background()

	// Test FindByEmail with empty email
	foundUser, err := repo.FindByEmail(ctx, "")
	assert.NoError(t, err, "FindByEmail should succeed")
	assert.Nil(t, foundUser, "Should return nil for empty email")
}

func TestMongoUserRepository_CRUDOperations(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoUserRepository(collection)

	ctx := context.Background()

	// Test Create
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	id, err := repo.Insert(ctx, user)
	assert.NoError(t, err, "Insert should succeed")
	assert.NotNil(t, id, "Should return inserted ID")

	// Test Read
	retrievedUser, err := repo.GetById(ctx, user.ID)
	assert.NoError(t, err, "GetById should succeed")
	assert.NotNil(t, retrievedUser, "Should return user")
	assert.Equal(t, user.Email, retrievedUser.Email, "Email should match")
	assert.Equal(t, user.Name, retrievedUser.Name, "Name should match")

	// Test Update
	update := map[string]interface{}{
		"name": "Updated Name",
	}

	err = repo.UpdateById(ctx, user.ID, update)
	assert.NoError(t, err, "Update should succeed")

	// Verify update
	updatedUser, err := repo.GetById(ctx, user.ID)
	assert.NoError(t, err, "GetById should succeed")
	assert.Equal(t, "Updated Name", updatedUser.Name, "Name should be updated")

	// Test Delete
	err = repo.DeleteById(ctx, user.ID)
	assert.NoError(t, err, "Delete should succeed")

	// Verify deletion
	_, err = repo.GetById(ctx, user.ID)
	assert.Error(t, err, "GetById should fail after deletion")
	assert.Equal(t, mongo.ErrNoDocuments, err, "Should return ErrNoDocuments")
}

func TestMongoUserRepository_MultipleUsers(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoUserRepository(collection)

	ctx := context.Background()

	// Create multiple users
	users := []models.User{
		{
			ID:        primitive.NewObjectID(),
			Name:      "User 1",
			Email:     "user1@example.com",
			Password:  "password1",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        primitive.NewObjectID(),
			Name:      "User 2",
			Email:     "user2@example.com",
			Password:  "password2",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	// Insert users
	for _, user := range users {
		_, err := repo.Insert(ctx, user)
		assert.NoError(t, err, "Insert should succeed")
	}

	// Test finding each user by email
	for _, user := range users {
		foundUser, err := repo.FindByEmail(ctx, user.Email)
		assert.NoError(t, err, "FindByEmail should succeed")
		assert.NotNil(t, foundUser, "Should return user")
		assert.Equal(t, user.ID, foundUser.ID, "User ID should match")
		assert.Equal(t, user.Email, foundUser.Email, "Email should match")
	}
}
