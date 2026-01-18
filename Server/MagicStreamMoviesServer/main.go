package main

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/database"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/routes"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

func main() {

	logger.Init("dev")

	if err := godotenv.Load(); err != nil {
		logger.Logger.Error("could not read env", zap.Error(err))
	}

	defer logger.Logger.Sync()

	err := godotenv.Load(".env")
	if err != nil {
		logger.Logger.Warn("Warning: unable to find .env file")
	}

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")

	var origins []string
	if allowedOrigins != "" {
		origins = strings.Split(allowedOrigins, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
			logger.Logger.Info("Allowed Origin:" , zap.Any("origin",origins[i]))
		}
	} else {
		origins = []string{"http://localhost:5173"}
		logger.Logger.Info("Allowed Origin: http://localhost:5173")

	}

	config := cors.Config{}
	config.AllowOrigins = origins
	config.AllowMethods = []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"}
	//config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	config.MaxAge = 12 * time.Hour

	router := gin.Default()

	router.Use(cors.New(config))
	router.Use(gin.Logger())

	var client *mongo.Client = database.Connect()

	if err := client.Ping(context.Background(), nil); err != nil {
		logger.Logger.Error("Failed to reach server:" , zap.Error(err))
	}

	defer func() {
		err := client.Disconnect(context.Background())
		if err != nil {
			logger.Logger.Error("Failed to disconnect from MongoDB:" , zap.Error(err))
		}
	}()

	routes.SetupUnProtectedRoutes(router, client)
	routes.SetupProtectedRoutes(router, client)
	
	port := os.Getenv("PORT")
	if err := router.Run(":" + port); err != nil {
		logger.Logger.Error("Error starting server on port ")
	}
}
