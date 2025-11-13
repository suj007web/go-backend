package mongodb

import (
	"context"

	"github.com/suj007web/crud/internal/storage"
	"github.com/suj007web/crud/internal/types"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)
 
type AuthMongo struct {
	coll *mongo.Collection
}

func NewAuthMongo(db *mongo.Database) storage.AuthStorage {
	return &AuthMongo{
		coll: db.Collection("auth"),
	}
}


func (m *AuthMongo) Create(ctx context.Context, a *types.Auth) error {
	_, err := m.coll.InsertOne(ctx, a)
	return err
}


func (m *AuthMongo) GetByUsername(ctx context.Context, username string) (*types.Auth, error) {
	var auth types.Auth
	err := m.coll.FindOne(ctx, bson.M{"username": username}).Decode(&auth)
	if err != nil {
		return nil, err
	}
	return &auth, nil
}
