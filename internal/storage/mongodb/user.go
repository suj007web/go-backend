package mongodb

import (
    "context"
    "github.com/suj007web/crud/internal/storage"
    "github.com/suj007web/crud/internal/types"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

type UserMongo struct {
    coll *mongo.Collection
}

func NewUserMongo(db *mongo.Database) storage.UserStorage {
    return &UserMongo{
        coll: db.Collection("users"),
    }
}

func (m *UserMongo) Create(ctx context.Context, u *types.User) error {
    _, err := m.coll.InsertOne(ctx, u)
    return err
}

func (m *UserMongo) GetByID(ctx context.Context, id string) (*types.User, error) {
    var user types.User
    err := m.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
    return &user, err
}

func (m *UserMongo) GetAll(ctx context.Context) ([]*types.User, error) {
    cursor, err := m.coll.Find(ctx, bson.M{})
    if err != nil {
        return nil, err
    }
    var users []*types.User
    err = cursor.All(ctx, &users)
    return users, err
}

func (m *UserMongo) Update(ctx context.Context, u *types.User) error {
    _, err := m.coll.UpdateOne(ctx, bson.M{"_id": u.ID}, bson.M{"$set": u})
    return err
}

func (m *UserMongo) Delete(ctx context.Context, id string) error {
    _, err := m.coll.DeleteOne(ctx, bson.M{"_id": id})
    return err
}
