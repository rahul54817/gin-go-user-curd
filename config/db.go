package config

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectDb() {
	mongoURI := os.Getenv("MONGO_URI")
	client, err := mongo.NewClient(
		options.Client().ApplyURI(mongoURI),
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()
	err = client.Connect(ctx)

	if err != nil {
		panic(err)
	}

	fmt.Println("MongoDB Connected")

	DB = client.Database("go_user_crud")
}
