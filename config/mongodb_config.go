package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("loading env failed : ", err.Error())
	}

	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	if uri == "" || dbName == "" {
		log.Fatal("uri or db name isnt set in the env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal("Error creating mongo client :", err.Error())
	}

	// Ping check

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Mongo ping error : ", err.Error())
	}
	DB = client.Database(dbName)
	log.Println("Connected to Mongo DB")

}
