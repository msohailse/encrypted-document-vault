package repositories

import (
	"context"
	"ev/models"

	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	AbstractRepository[models.User]
	FindByEmail(ctx context.Context, email string) (*models.User, error)
}

type MongoUserRepository struct {
	*MongoRepository[models.User]
	Collection *mongo.Collection
}

func NewMongoUserRepository(collection *mongo.Collection) *MongoUserRepository {
	return &MongoUserRepository{
		MongoRepository: NewMongoRepository[models.User](collection),
		Collection:      collection,
	}
}

func (r *MongoUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.Collection.FindOne(ctx, map[string]interface{}{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Utility: Find user by email (not part of interface, for internal use)
func FindUserByEmail(ctx context.Context, collection *mongo.Collection, email string) (*models.User, error) {
	var user models.User
	err := collection.FindOne(ctx, map[string]interface{}{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
