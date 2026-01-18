package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/controllers"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/database"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/middleware"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.Use(middleware.AuthMiddleware())

	// Initialize collections
	movieCollection := database.OpenCollection("movies", client)
	videoCollection := database.OpenCollection("videos", client)

	// Initialize repositories
	movieRepo := repositories.NewMovieRepository(movieCollection)
	videoRepo := repositories.NewVideoRepository(videoCollection)

	// Initialize services
	movieService := services.NewMovieService(movieRepo)
	s3Service, err := services.NewS3Service()
	if err != nil {
		panic("Failed to initialize S3 service: " + err.Error())
	}
	sqsService, err := services.NewSQSService(logger.Logger)
	if err != nil {
		panic("Failed to initialize SQS service: " + err.Error())
	}
	videoService := services.NewVideoService(movieRepo, videoRepo, s3Service, sqsService)

	// Initialize controllers
	movieCtrl := controllers.NewMovieController(movieService, s3Service)
	videoCtrl := controllers.NewVideoController(videoService)

	// Movie routes (existing external movie data)
	router.GET("/movie/:imdb_id", movieCtrl.GetMovie)
	router.POST("/addmovie", movieCtrl.AddMovie)
	router.GET("/recommendedmovies", movieCtrl.GetRecommendedMovies)

	// Video/Movie upload routes (user-uploaded content)
	router.POST("/movies/upload", videoCtrl.CreateMovieAndGetUploadURL)
	router.POST("/movies/confirm-upload", videoCtrl.ConfirmVideoUpload)
	router.DELETE("/movies/:movie_id", videoCtrl.DeleteMovie)
	router.GET("/my-movies", videoCtrl.GetUserMovies)
	router.PUT("/movies/:movie_id", videoCtrl.UpdateMovieMetadata)
}
