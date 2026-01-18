package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/database"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger.Init("dev")
	defer logger.Logger.Sync()

	// Load environment variables
	if err := godotenv.Load(".env"); err != nil {
		logger.Logger.Warn("Warning: unable to find .env file")
	}

	logger.Logger.Info("🎬 Video Processing Worker Starting...")

	// Initialize MongoDB connection
	ctx := context.Background()
	client := database.Connect()
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			logger.Logger.Error("Failed to disconnect from MongoDB", zap.Error(err))
		}
	}()

	if err := client.Ping(ctx, nil); err != nil {
		logger.Logger.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}
	logger.Logger.Info("✅ Connected to MongoDB")

	// Initialize repositories
	videoCollection := database.OpenCollection("videos", client)
	movieCollection := database.OpenCollection("movies", client)

	videoRepo := repositories.NewVideoRepository(videoCollection)
	movieRepo := repositories.NewMovieRepository(movieCollection)

	// Initialize services
	s3Service, err := services.NewS3Service()
	if err != nil {
		logger.Logger.Fatal("Failed to initialize S3 service", zap.Error(err))
	}
	logger.Logger.Info("✅ S3 Service initialized")

	sqsService, err := services.NewSQSService(logger.Logger)
	if err != nil {
		logger.Logger.Fatal("Failed to initialize SQS service", zap.Error(err))
	}
	logger.Logger.Info("✅ SQS Service initialized")

	ffmpegService, err := services.NewFFmpegService()
	if err != nil {
		logger.Logger.Fatal("Failed to initialize FFmpeg service", zap.Error(err))
	}
	logger.Logger.Info("✅ FFmpeg Service initialized")

	// Create worker processor
	processor := NewWorkerProcessor(
		videoRepo,
		movieRepo,
		s3Service,
		sqsService,
		ffmpegService,
		logger.Logger,
	)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start worker
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- processor.Start(ctx)
	}()

	// Wait for shutdown signal or worker error
	select {
	case sig := <-sigChan:
		logger.Logger.Info("📍 Received shutdown signal", zap.String("signal", sig.String()))
		processor.Stop()
		// Give worker time to finish current job
		time.Sleep(5 * time.Second)
	case err := <-workerDone:
		if err != nil {
			logger.Logger.Error("Worker error", zap.Error(err))
			os.Exit(1)
		}
	}

	logger.Logger.Info("👋 Video Processing Worker Stopped")
}
