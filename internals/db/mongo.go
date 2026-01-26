package db

import (
	"log"
	"context"
	"time"
	
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetCollection (collectionName string) (*mongo.Collection, context.Context, context.CancelFunc) {
	
	uri := viper.GetString("database.uri");
	if uri == "" {
		log.Fatal("GOTH_DATABASE_URI is not present in config")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		cancel()
		log.Fatalf("Error connecting to the db: ", err)
	}

	collection := client.Database("goth_db").Collection(collectionName)
	return collection, ctx, cancel
}