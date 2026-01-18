package services

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MovieService struct {
	repo      *repositories.MovieRepository
	validator *validator.Validate
}

func NewMovieService(repo *repositories.MovieRepository) *MovieService {
	return &MovieService{
		repo:      repo,
		validator: validator.New(),
	}
}

func (s *MovieService) GetAllMovies(ctx context.Context) ([]models.Movie, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	movies, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	if movies == nil {
		movies = []models.Movie{}
	}

	return movies, nil
}

func (s *MovieService) GetMovieByID(ctx context.Context, imdbID string) (*models.Movie, error) {
	if imdbID == "" {
		return nil, errMovieIDRequired()
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	movie, err := s.repo.FindByID(ctx, imdbID)
	if err != nil {
		return nil, err
	}

	return movie, nil
}

func (s *MovieService) CreateMovie(ctx context.Context, movie models.Movie) (*mongo.InsertOneResult, error) {
	if err := s.validator.Struct(movie); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	result, err := s.repo.Create(ctx, movie)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *MovieService) UpdateMovieReview(ctx context.Context, imdbID string, adminReview string, rankingName string, rankingValue int) (bool, error) {
	if imdbID == "" {
		return false, errMovieIDRequired()
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	updated, err := s.repo.UpdateReview(ctx, imdbID, adminReview, rankingName, rankingValue)
	if err != nil {
		return false, err
	}

	return updated, nil
}

func (s *MovieService) GetRecommendedMovies(ctx context.Context) ([]models.Movie, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	movies, err := s.repo.GetRecommendedMovies(ctx)
	if err != nil {
		return nil, err
	}

	if movies == nil {
		movies = []models.Movie{}
	}

	return movies, nil
}

// Error helpers
func errMovieIDRequired() error {
	return &CustomError{Code: "MOVIE_ID_REQUIRED", Message: "Movie ID is required"}
}
