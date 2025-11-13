package types

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
    ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Name  string             `bson:"name" json:"name"`
    Email string             `bson:"email" json:"email"`
    Age   int                `bson:"age" json:"age"`
}

type Auth struct {
    Username       string             `bson:"username" json:"username"`
    HashedPassword string             `bson:"hashed_password" json:"-"`
    UserID         primitive.ObjectID `bson:"user_id" json:"user_id"`
}
