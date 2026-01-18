package database

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

func Connect() *mongo.Client {
	err := godotenv.Load(".env")

	if err != nil {
		logger.Logger.Error("Could not load .env", zap.Error(err))
	}
	MongoDb := os.Getenv("MONGODB_URI")

	if MongoDb == "" {
		logger.Logger.Warn("MONGODB_URI not set")
	}

	clientOptions := options.Client().ApplyURI(MongoDb)
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil
	}
	return client

}

func OpenCollection(collectionName string , client *mongo.Client) *mongo.Collection {
	err := godotenv.Load(".env")
	if err != nil {
		logger.Logger.Error("Could not load .env", zap.Error(err))
	}
	databaseName := os.Getenv("DATABASE_NAME")

	collection := client.Database(databaseName).Collection(collectionName)

	if collection == nil {
		return nil
	}
	return collection
}
