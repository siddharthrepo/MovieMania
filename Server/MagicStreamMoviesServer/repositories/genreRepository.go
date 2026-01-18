package repositories

import (
	"context"

	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type GenreRepository struct {
	collection *mongo.Collection
}

func NewGenreRepository(collection *mongo.Collection) *GenreRepository {
	return &GenreRepository{collection: collection}
}

func (r *GenreRepository) FindAll(ctx context.Context) ([]models.Genre, error) {
	var genres []models.Genre

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &genres)
	if err != nil {
		return nil, err
	}

	return genres, nil
}
