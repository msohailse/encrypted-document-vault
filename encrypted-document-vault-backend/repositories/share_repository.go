package repositories

import (
	"context"
	"ev/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ShareRepository interface {
	AbstractRepository[models.Share]
	GetShareById(ctx context.Context, idString string) (*models.Share, error)
	AddVisit(ctx context.Context, shareId string, ip string, fingerprint string) error
	HasVisited(ctx context.Context, shareId string, ip string, fingerprint string) (bool, error)
	GetAllSharesByUserId(ctx context.Context, userId primitive.ObjectID) ([]models.Share, error)
	GetAllSharesByUserIdWithFiles(ctx context.Context, userId primitive.ObjectID) ([]bson.M, error)
}

type MongoShareRepository struct {
	*MongoRepository[models.Share]
	Collection *mongo.Collection
}

func NewMongoShareRepository(collection *mongo.Collection) *MongoShareRepository {
	return &MongoShareRepository{
		MongoRepository: NewMongoRepository[models.Share](collection),
		Collection:      collection,
	}
}

func (r *MongoShareRepository) GetShareById(ctx context.Context, idString string) (*models.Share, error) {
	objID, err := primitive.ObjectIDFromHex(idString)
	if err != nil {
		return nil, err
	}
	return r.GetById(ctx, objID)
}

func (r *MongoShareRepository) AddVisit(ctx context.Context, shareId string, ip string, fingerprint string) error {
	objID, err := primitive.ObjectIDFromHex(shareId)
	if err != nil {
		return err
	}

	visit := models.Visit{
		IP:          ip,
		Fingerprint: fingerprint,
		VisitedAt:   time.Now(),
	}

	update := map[string]interface{}{"$push": map[string]interface{}{"visited": visit}}
	_, err = r.Collection.UpdateOne(ctx, map[string]interface{}{"_id": objID}, update)
	return err
}

func (r *MongoShareRepository) HasVisited(ctx context.Context, shareId string, ip string, fingerprint string) (bool, error) {
	objID, err := primitive.ObjectIDFromHex(shareId)
	if err != nil {
		return false, err
	}

	share, err := r.GetById(ctx, objID)
	if err != nil {
		return false, err
	}

	for _, visit := range share.Visited {
		if visit.IP == ip || visit.Fingerprint == fingerprint {
			return true, nil // already visited
		}
	}
	return false, nil // not visited
}

func (r *MongoShareRepository) GetAllSharesByUserId(ctx context.Context, userId primitive.ObjectID) ([]models.Share, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"userId": userId}},
		{"$lookup": bson.M{
			"from":         "file",
			"localField":   "fileIds",
			"foreignField": "_id",
			"as":           "files",
		}},
	}

	cursor, err := r.Collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// Convert back to Share structs
	var shares []models.Share
	for _, result := range results {
		// Remove the files field for now since Share struct doesn't have it
		delete(result, "files")

		// Marshal back to JSON then to Share struct
		jsonBytes, _ := bson.MarshalExtJSON(result, false, false)
		var share models.Share
		bson.UnmarshalExtJSON(jsonBytes, false, &share)
		shares = append(shares, share)
	}

	return shares, nil
}

func (r *MongoShareRepository) GetAllSharesByUserIdWithFiles(ctx context.Context, userId primitive.ObjectID) ([]bson.M, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"userId": userId}},
		{"$lookup": bson.M{
			"from":         "file",
			"localField":   "fileIds",
			"foreignField": "_id",
			"as":           "files",
		}},
	}

	cursor, err := r.Collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
