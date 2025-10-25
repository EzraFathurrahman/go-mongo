package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	ID        primitive.ObjectID
	Name      string
	Age       int
	Email     string
	IsMarried bool
}
