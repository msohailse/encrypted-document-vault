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

func TestMongoFileRepository_GetFileByUserId(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoFileRepository(collection)

	userId := primitive.NewObjectID()

	// Insert test files
	files := []models.File{
		{
			ID:        primitive.NewObjectID(),
			Name:      "file1.pdf",
			Path:      "/path/to/file1",
			UserId:    userId,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        primitive.NewObjectID(),
			Name:      "file2.jpg",
			Path:      "/path/to/file2",
			UserId:    userId,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	ctx := context.Background()
	for _, file := range files {
		_, err := repo.Insert(ctx, file)
		assert.NoError(t, err, "Setup insert should succeed")
	}

	// Test GetFileByUserId
	retrievedFiles, err := repo.GetFileByUserId(ctx, userId)
	assert.NoError(t, err, "GetFileByUserId should succeed")
	assert.Len(t, retrievedFiles, 2, "Should return 2 files")

	// Verify file names
	fileNames := make([]string, len(retrievedFiles))
	for i, file := range retrievedFiles {
		fileNames[i] = file.Name
	}
	assert.Contains(t, fileNames, "file1.pdf", "Should contain file1.pdf")
	assert.Contains(t, fileNames, "file2.jpg", "Should contain file2.jpg")
}

func TestMongoFileRepository_GetFilesByIds(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoFileRepository(collection)

	// Insert test files
	fileIds := []primitive.ObjectID{
		primitive.NewObjectID(),
		primitive.NewObjectID(),
	}

	files := []models.File{
		{
			ID:        fileIds[0],
			Name:      "file1.pdf",
			Path:      "/path/to/file1",
			UserId:    primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        fileIds[1],
			Name:      "file2.jpg",
			Path:      "/path/to/file2",
			UserId:    primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	ctx := context.Background()
	for _, file := range files {
		_, err := repo.Insert(ctx, file)
		assert.NoError(t, err, "Setup insert should succeed")
	}

	// Test GetFilesByIds
	retrievedFiles, err := repo.GetFilesByIds(ctx, fileIds)
	assert.NoError(t, err, "GetFilesByIds should succeed")
	assert.Len(t, retrievedFiles, 2, "Should return 2 files")

	// Verify IDs match
	retrievedIds := make([]primitive.ObjectID, len(retrievedFiles))
	for i, file := range retrievedFiles {
		retrievedIds[i] = file.ID
	}
	assert.ElementsMatch(t, fileIds, retrievedIds, "Should return files with matching IDs")
}

func TestMongoFileRepository_GetFileByUserIdEmpty(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoFileRepository(collection)

	userId := primitive.NewObjectID()
	ctx := context.Background()

	// Test GetFileByUserId with no files
	retrievedFiles, err := repo.GetFileByUserId(ctx, userId)
	assert.NoError(t, err, "GetFileByUserId should succeed")
	assert.Len(t, retrievedFiles, 0, "Should return empty slice")
}

func TestMongoFileRepository_GetFilesByIdsEmpty(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoFileRepository(collection)

	ctx := context.Background()

	// Test GetFilesByIds with empty slice
	retrievedFiles, err := repo.GetFilesByIds(ctx, []primitive.ObjectID{})
	assert.NoError(t, err, "GetFilesByIds should succeed")
	assert.Len(t, retrievedFiles, 0, "Should return empty slice")
}

func TestMongoFileRepository_GetFilesByIdsPartial(t *testing.T) {
	collection := setupTestCollection(t)
	repo := repositories.NewMongoFileRepository(collection)

	// Insert test files
	fileIds := []primitive.ObjectID{
		primitive.NewObjectID(),
		primitive.NewObjectID(),
		primitive.NewObjectID(), // This one won't exist
	}

	files := []models.File{
		{
			ID:        fileIds[0],
			Name:      "file1.pdf",
			Path:      "/path/to/file1",
			UserId:    primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        fileIds[1],
			Name:      "file2.jpg",
			Path:      "/path/to/file2",
			UserId:    primitive.NewObjectID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	ctx := context.Background()
	for _, file := range files {
		_, err := repo.Insert(ctx, file)
		assert.NoError(t, err, "Setup insert should succeed")
	}

	// Test GetFilesByIds with some non-existent IDs
	retrievedFiles, err := repo.GetFilesByIds(ctx, fileIds)
	assert.NoError(t, err, "GetFilesByIds should succeed")
	assert.Len(t, retrievedFiles, 2, "Should return only existing files")

	// Verify only existing IDs are returned
	retrievedIds := make([]primitive.ObjectID, len(retrievedFiles))
	for i, file := range retrievedFiles {
		retrievedIds[i] = file.ID
	}
	assert.Contains(t, retrievedIds, fileIds[0], "Should contain first file ID")
	assert.Contains(t, retrievedIds, fileIds[1], "Should contain second file ID")
	assert.NotContains(t, retrievedIds, fileIds[2], "Should not contain non-existent file ID")
}
