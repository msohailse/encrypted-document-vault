package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// AbstractRepository defines the contract (interface) for generic CRUD operations.
type AbstractRepository[T any] interface {
	Insert(ctx context.Context, record T) (interface{}, error)
	GetById(ctx context.Context, id primitive.ObjectID) (*T, error)
	UpdateById(ctx context.Context, id primitive.ObjectID, update interface{}) error
	DeleteById(ctx context.Context, id primitive.ObjectID) error
}

// MongoRepository is the concrete implementation of AbstractRepository for MongoDB.
// It provides actual logic for CRUD operations using a MongoDB collection.
type MongoRepository[T any] struct {
	Collection *mongo.Collection
}

func NewMongoRepository[T any](collection *mongo.Collection) *MongoRepository[T] {
	return &MongoRepository[T]{Collection: collection}
}

func (r *MongoRepository[T]) Insert(ctx context.Context, record T) (interface{}, error) {
	inserted, err := r.Collection.InsertOne(ctx, record)
	if err != nil {
		return nil, err
	}
	return inserted.InsertedID, nil
}

func (r *MongoRepository[T]) GetById(ctx context.Context, id primitive.ObjectID) (*T, error) {
	var result T
	err := r.Collection.FindOne(ctx, bson.M{"_id": id}).Decode(&result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *MongoRepository[T]) UpdateById(ctx context.Context, id primitive.ObjectID, update interface{}) error {
	_, err := r.Collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": update},
	)
	return err
}

func (r *MongoRepository[T]) DeleteById(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.Collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
