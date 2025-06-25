package repositories

import (
	"context"
	"ev/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type FileRepository interface {
	AbstractRepository[models.File]
	GetFileByUserId(ctx context.Context, userId primitive.ObjectID) ([]models.File, error)
	GetFilesByIds(ctx context.Context, ids []primitive.ObjectID) ([]models.File, error)
}

type MongoFileRepository struct {
	*MongoRepository[models.File]
	Collection *mongo.Collection
}

func NewMongoFileRepository(collection *mongo.Collection) *MongoFileRepository {
	return &MongoFileRepository{
		MongoRepository: NewMongoRepository[models.File](collection),
		Collection:      collection,
	}
}

func (r *MongoFileRepository) GetFileByUserId(ctx context.Context, userId primitive.ObjectID) ([]models.File, error) {
	var files []models.File
	cursor, err := r.Collection.Find(ctx, map[string]interface{}{"userId": userId})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &files); err != nil {
		return nil, err
	}
	return files, nil
}

func (r *MongoFileRepository) GetFilesByIds(ctx context.Context, ids []primitive.ObjectID) ([]models.File, error) {
	var files []models.File
	cursor, err := r.Collection.Find(ctx, map[string]interface{}{"_id": map[string]interface{}{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &files); err != nil {
		return nil, err
	}
	return files, nil
}
