package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/controllers"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/database"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupUnProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	// Initialize repositories
	movieCollection := database.OpenCollection("movies", client)
	userCollection := database.OpenCollection("users", client)
	genreCollection := database.OpenCollection("genres", client)
	videosCollection := database.OpenCollection("videos", client)

	movieRepo := repositories.NewMovieRepository(movieCollection)
	userRepo := repositories.NewUserRepository(userCollection)
	genreRepo := repositories.NewGenreRepository(genreCollection)
	videoRepo := repositories.NewVideoRepository(videosCollection)

	// Initialize services
	movieService := services.NewMovieService(movieRepo)
	userService := services.NewUserService(userRepo)
	genreService := services.NewGenreService(genreRepo)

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
	userCtrl := controllers.NewUserController(userService)
	genreCtrl := controllers.NewGenreController(genreService)
	videoCtrl := controllers.NewVideoController(videoService)

	// Routes
	router.GET("/movies", movieCtrl.GetMovies)
	router.POST("/register", userCtrl.RegisterUser)
	router.POST("/login", userCtrl.LoginUser)
	router.POST("/logout", userCtrl.LogoutHandler)
	router.POST("/refresh", userCtrl.RefreshTokenHandler)
	router.GET("/genres", genreCtrl.GetGenres)

	// Public video streaming routes
	router.GET("/get-stream-url/:video_id", videoCtrl.GetStreamURL)
	router.GET("/videos/:video_id/stream", videoCtrl.GetStreamURL)
}
