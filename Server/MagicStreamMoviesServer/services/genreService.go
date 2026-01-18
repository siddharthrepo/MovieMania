package services

import (
	"context"
	"time"

	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
)

type GenreService struct {
	repo *repositories.GenreRepository
}

func NewGenreService(repo *repositories.GenreRepository) *GenreService {
	return &GenreService{repo: repo}
}

func (s *GenreService) GetAllGenres(ctx context.Context) (interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	genres, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	if genres == nil {
		return []interface{}{}, nil
	}

	return genres, nil
}
