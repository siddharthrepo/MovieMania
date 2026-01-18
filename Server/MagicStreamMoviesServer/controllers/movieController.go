package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
)

type MovieController struct {
	service   *services.MovieService
	s3Service *services.S3Service
}

func NewMovieController(service *services.MovieService, s3Service *services.S3Service) *MovieController {
	return &MovieController{service: service, s3Service: s3Service}
}

func (ctrl *MovieController) GetMovies(c *gin.Context) {
	movies, err := ctrl.service.GetAllMovies(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movies", "error_msg": err.Error()})
		return
	}

	// Expand poster S3 keys to presigned URLs for UI consumption
	for i := range movies {
		poster := movies[i].Poster
		if poster != "" && !strings.HasPrefix(poster, "http") {
			if url, err := ctrl.s3Service.GenerateStreamURL(c.Request.Context(), poster); err == nil {
				movies[i].Poster = url
			}
		}
	}

	c.JSON(http.StatusOK, movies)
}

func (ctrl *MovieController) GetMovie(c *gin.Context) {
	movieID := c.Param("imdb_id")

	movie, err := ctrl.service.GetMovieByID(c, movieID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movie", "error_msg": err.Error()})
		return
	}

	if movie == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}

	// Expand poster if stored as S3 key
	if movie != nil && movie.Poster != "" && !strings.HasPrefix(movie.Poster, "http") {
		if url, err := ctrl.s3Service.GenerateStreamURL(c.Request.Context(), movie.Poster); err == nil {
			movie.Poster = url
		}
	}

	c.JSON(http.StatusOK, movie)
}

func (ctrl *MovieController) AddMovie(c *gin.Context) {
	var movie struct {
		ImdbID     string      `json:"imdb_id" binding:"required"`
		Title      string      `json:"title" binding:"required"`
		PosterPath string      `json:"poster_path" binding:"required"`
		YouTubeID  string      `json:"youtube_id" binding:"required"`
		Genre      interface{} `json:"genre" binding:"required"`
		Ranking    interface{} `json:"ranking" binding:"required"`
	}

	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "error_msg": err.Error()})
		return
	}

	// Note: This is simplified. You'd need to map the struct properly to models.Movie
	c.JSON(http.StatusBadRequest, gin.H{"error": "Movie creation needs proper implementation with full models.Movie"})
}

func (ctrl *MovieController) GetRecommendedMovies(c *gin.Context) {
	movies, err := ctrl.service.GetRecommendedMovies(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch recommended movies", "error_msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, movies)
}
