package repositories

import (
	"context"

	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

type MovieRepository struct {
	collection *mongo.Collection
}

func NewMovieRepository(collection *mongo.Collection) *MovieRepository {
	return &MovieRepository{collection: collection}
}

func (r *MovieRepository) FindAll(ctx context.Context) ([]models.Movie, error) {
	var movies []models.Movie

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &movies)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

func (r *MovieRepository) FindByID(ctx context.Context, imdbID string) (*models.Movie, error) {
	var movie models.Movie

	err := r.collection.FindOne(ctx, bson.M{"imdb_id": imdbID}).Decode(&movie)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &movie, nil
}

func (r *MovieRepository) Create(ctx context.Context, movie models.Movie) (*mongo.InsertOneResult, error) {
	result, err := r.collection.InsertOne(ctx, movie)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *MovieRepository) UpdateReview(ctx context.Context, imdbID string, adminReview string, rankingName string, rankingValue int) (bool, error) {
	update := bson.M{
		"$set": bson.M{
			"admin_review": adminReview,
			"ranking": bson.M{
				"ranking_name":  rankingName,
				"ranking_value": rankingValue,
			},
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"imdb_id": imdbID}, update)
	if err != nil {
		return false, err
	}

	return result.ModifiedCount > 0, nil
}

func (r *MovieRepository) GetRecommendedMovies(ctx context.Context) ([]models.Movie, error) {
	var movies []models.Movie

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &movies)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

// CreateMovie inserts a new movie document
func (r *MovieRepository) CreateMovie(ctx context.Context, movie models.Movie) (*mongo.InsertOneResult, error) {
	result, err := r.collection.InsertOne(ctx, movie)
	if err != nil {
		logger.Logger.Error("Failed to insert movie metadata", zap.Error(err))
		return nil, err
	}
	return result, nil
}

// GetMovieByID retrieves a movie by its movie_id
func (r *MovieRepository) GetMovieByID(ctx context.Context, movieID string) (*models.Movie, error) {
	var movie models.Movie
	err := r.collection.FindOne(ctx, bson.M{"movie_id": movieID}).Decode(&movie)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &movie, nil
}

// GetUserMovies retrieves all movies for a specific user
func (r *MovieRepository) GetUserMovies(ctx context.Context, userID string) ([]models.Movie, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var movies []models.Movie
	if err = cursor.All(ctx, &movies); err != nil {
		return nil, err
	}

	if movies == nil {
		movies = []models.Movie{}
	}

	return movies, nil
}

// UpdateMovie updates a movie document
func (r *MovieRepository) UpdateMovie(ctx context.Context, movieID string, updateData bson.M) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"movie_id": movieID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		return err
	}
	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

// DeleteMovie deletes a movie document
func (r *MovieRepository) DeleteMovie(ctx context.Context, movieID string) (bool, error) {
	result, err := r.collection.DeleteOne(ctx, bson.M{"movie_id": movieID})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}
