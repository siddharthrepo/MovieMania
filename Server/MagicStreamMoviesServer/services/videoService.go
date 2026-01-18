package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type VideoService struct {
	movieRepo  *repositories.MovieRepository
	videoRepo  *repositories.VideoRepository
	s3Service  *S3Service
	sqsService *SQSService
	validator  *validator.Validate
}

func NewVideoService(movieRepo *repositories.MovieRepository, videoRepo *repositories.VideoRepository, s3Service *S3Service, sqsService *SQSService) *VideoService {
	return &VideoService{
		movieRepo:  movieRepo,
		videoRepo:  videoRepo,
		s3Service:  s3Service,
		sqsService: sqsService,
		validator:  validator.New(),
	}
}

// CreateMovieAndGetUploadURL creates a movie and generates a pre-signed URL for uploading video
func (s *VideoService) CreateMovieAndGetUploadURL(ctx context.Context, userID string, req models.MovieUploadRequest) (map[string]interface{}, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, &CustomError{Code: "VALIDATION_ERROR", Message: err.Error()}
	}

	if userID == "" {
		return nil, &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Create movie record
	movieID := bson.NewObjectID().Hex()
	now := time.Now()

	releaseDate := now
	if req.ReleaseDate != "" {
		if parsed, err := time.Parse("2006-01-02", req.ReleaseDate); err == nil {
			releaseDate = parsed
		}
	}

	movie := models.Movie{
		ID:          bson.NewObjectID(),
		MovieID:     movieID,
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Genre:       req.Genre,
		Poster:      "", // Will be set after poster is uploaded
		ReleaseDate: releaseDate,
		ViewCount:   0,
		Rating:      0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	logger.Logger.Info("called CreateMovie")
	_, err := s.movieRepo.CreateMovie(ctx, movie)
	if err != nil {
		return nil, &CustomError{Code: "DB_ERROR", Message: "Failed to create movie record"}
	}

	// Generate upload URL for poster image (if indicated by frontend)
	logger.Logger.Info("poster called")
	var posterUploadURL string
	var posterS3Key string
	if req.Poster != "" { // Frontend sends "upload" to indicate poster will be uploaded
		posterS3Key = fmt.Sprintf("posters/%s/%s/poster.jpg", userID, movieID)
		logger.Logger.Info("poster upload url called")
		posterUploadURL, err = s.s3Service.GenerateUploadURL(ctx, posterS3Key)
		if err != nil {
			// Log but don't fail - poster is optional
			fmt.Printf("Warning: Failed to generate poster upload URL: %v\n", err)
		}
		logger.Logger.Info("poster upload url created")
	}

	// Generate upload URL for first video file
	videoID := bson.NewObjectID().Hex()
	s3Key := fmt.Sprintf("videos/%s/%s/%s", userID, movieID, req.FileName)

	uploadURL, err := s.s3Service.GenerateUploadURL(ctx, s3Key)
	if err != nil {
		return nil, &CustomError{Code: "S3_ERROR", Message: "Failed to generate upload URL"}
	}

	response := map[string]interface{}{
		"movie_id":   movieID,
		"video_id":   videoID,
		"upload_url": uploadURL,
		"s3_key":     s3Key,
	}

	// Include poster upload URL if available
	if posterUploadURL != "" {
		response["poster_upload_url"] = posterUploadURL
		response["poster_s3_key"] = posterS3Key
	}

	return response, nil
}

// ConfirmVideoUpload saves video metadata and triggers SQS job for processing
func (s *VideoService) ConfirmVideoUpload(ctx context.Context, userID string, req models.VideoUploadConfirmRequest) error {
	if err := s.validator.Struct(req); err != nil {
		return &CustomError{Code: "VALIDATION_ERROR", Message: err.Error()}
	}

	if userID == "" {
		return &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Verify movie exists and user owns it
	movie, err := s.movieRepo.GetMovieByID(ctx, req.MovieID)
	if err != nil || movie == nil {
		return &CustomError{Code: "MOVIE_NOT_FOUND", Message: "Movie record not found"}
	}

	if movie.UserID != userID {
		return &CustomError{Code: "UNAUTHORIZED", Message: "Not authorized to confirm this upload"}
	}

	// Create video entries for each quality (will be populated by worker)
	now := time.Now()
	qualities := []string{"360p", "480p", "720p", "1080p"}

	for _, quality := range qualities {
		video := models.Video{
			ID:                 bson.NewObjectID(),
			VideoID:            bson.NewObjectID().Hex(),
			MovieID:            req.MovieID,
			UserID:             userID,
			Quality:            quality,
			S3Key:              req.S3Key,
			Status:             "uploading",
			ProcessingProgress: 0,
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		logger.Logger.Info("checking if video repo is called")
		_, err := s.videoRepo.CreateVideo(ctx, video)
		if err != nil {
			return &CustomError{Code: "DB_ERROR", Message: "Failed to create video record"}
		}
	}

	// Update movie with duration, file size, and poster
	updateData := bson.M{
		"duration":   req.Duration,
		"thumbnail":  req.Thumbnail,
		"updated_at": time.Now(),
	}

	// If poster was uploaded, store its S3 key
	if req.PosterS3Key != "" {
		updateData["poster"] = req.PosterS3Key
	}

	err = s.movieRepo.UpdateMovie(ctx, req.MovieID, updateData)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Failed to update movie metadata"}
	}

	// Trigger SQS job for video processing
	err = s.sqsService.PublishVideoProcessingJob(ctx, req.MovieID, req.S3Key, userID)
	if err != nil {
		// Log error but don't fail - worker might pick up from queue
		fmt.Printf("Warning: Failed to publish SQS job: %v\n", err)
	}

	return nil
}

// GetStreamURL returns HLS playlist URL for video streaming
func (s *VideoService) GetStreamURL(ctx context.Context, videoID string) (map[string]interface{}, error) {
	if videoID == "" {
		return nil, &CustomError{Code: "VIDEO_ID_REQUIRED", Message: "Video ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Helper function to convert S3 URI to HTTP URL
	s3URIToKey := func(s3URI string) string {
		// Convert s3://bucket/path to path
		if len(s3URI) > 5 && s3URI[:5] == "s3://" {
			parts := strings.SplitN(s3URI[5:], "/", 2)
			if len(parts) == 2 {
				return parts[1] // Return just the key part
			}
		}
		return s3URI
	}

	// First try to interpret as movie_id and get all qualities
	videos, err := s.videoRepo.GetVideosByMovieID(ctx, videoID)
	if err == nil && len(videos) > 0 {
		// This is a movie_id, return all available qualities
		qualities := make(map[string]map[string]interface{})
		var masterPlaylistURL string

		for _, video := range videos {
			if video.Status == "ready" {
				// Generate pre-signed URL for quality playlist
				s3Key := s3URIToKey(video.HLSPlaylistURL)
				signedURL, err := s.s3Service.GenerateStreamURL(ctx, s3Key)
				if err != nil {
					continue // Skip this quality if URL generation fails
				}

				qualities[video.Quality] = map[string]interface{}{
					"video_id":            video.VideoID,
					"quality":             video.Quality,
					"hls_url":             signedURL,
					"status":              video.Status,
					"processing_progress": video.ProcessingProgress,
				}
				// All videos share the same master playlist
				if video.MasterPlaylistURL != "" && masterPlaylistURL == "" {
					masterS3Key := s3URIToKey(video.MasterPlaylistURL)
					masterPlaylistURL, _ = s.s3Service.GenerateStreamURL(ctx, masterS3Key)
				}
			}
		}

		if len(qualities) == 0 {
			return nil, &CustomError{Code: "VIDEO_NOT_READY", Message: "Video is still processing"}
		}

		return map[string]interface{}{
			"movie_id":            videoID,
			"qualities":           qualities,
			"master_playlist_url": masterPlaylistURL,
		}, nil
	}

	// Fallback: try as video_id (legacy support)
	video, err := s.videoRepo.GetVideoByID(ctx, videoID)
	if err != nil {
		return nil, &CustomError{Code: "DB_ERROR", Message: "Error fetching video"}
	}

	if video == nil {
		return nil, &CustomError{Code: "VIDEO_NOT_FOUND", Message: "Video not found"}
	}

	if video.Status != "ready" {
		return nil, &CustomError{Code: "VIDEO_NOT_READY", Message: "Video is not ready for streaming. Current status: " + video.Status}
	}

	// Generate pre-signed URL
	s3Key := s3URIToKey(video.HLSPlaylistURL)
	signedURL, err := s.s3Service.GenerateStreamURL(ctx, s3Key)
	if err != nil {
		return nil, &CustomError{Code: "S3_ERROR", Message: "Failed to generate stream URL"}
	}

	// Return HLS playlist URL
	return map[string]interface{}{
		"video_id":            video.VideoID,
		"movie_id":            video.MovieID,
		"quality":             video.Quality,
		"hls_playlist_url":    signedURL,
		"status":              video.Status,
		"processing_progress": video.ProcessingProgress,
	}, nil
}

// DeleteMovie deletes a movie and all associated videos from S3 and database
func (s *VideoService) DeleteMovie(ctx context.Context, userID string, movieID string) error {
	if userID == "" {
		return &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	if movieID == "" {
		return &CustomError{Code: "MOVIE_ID_REQUIRED", Message: "Movie ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Fetch movie metadata
	movie, err := s.movieRepo.GetMovieByID(ctx, movieID)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Error fetching movie"}
	}

	if movie == nil {
		return &CustomError{Code: "MOVIE_NOT_FOUND", Message: "Movie not found"}
	}

	// Verify ownership
	if movie.UserID != userID {
		return &CustomError{Code: "UNAUTHORIZED", Message: "You can only delete your own movies"}
	}

	// Get all videos for this movie
	videos, err := s.videoRepo.GetVideosByMovieID(ctx, movieID)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Error fetching videos"}
	}

	// Delete all videos from S3
	for _, video := range videos {
		if video.S3Key != "" {
			if deleteErr := s.s3Service.DeleteVideoFromS3(ctx, video.S3Key); deleteErr != nil {
				fmt.Printf("Warning: Failed to delete S3 key %s: %v\n", video.S3Key, deleteErr)
			}
		}
	}

	// Delete all video records from database
	err = s.videoRepo.DeleteVideosByMovieID(ctx, movieID)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Failed to delete video metadata"}
	}

	// Delete movie record from database
	deleted, err := s.movieRepo.DeleteMovie(ctx, movieID)
	if err != nil || !deleted {
		return &CustomError{Code: "DB_ERROR", Message: "Failed to delete movie metadata"}
	}

	return nil
}

// GetUserMovies retrieves all movies with their video variants for a user
func (s *VideoService) GetUserMovies(ctx context.Context, userID string) ([]models.VideoWithMovieResponse, error) {
	if userID == "" {
		return nil, &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Get all movies for user
	movies, err := s.movieRepo.GetUserMovies(ctx, userID)
	if err != nil {
		return nil, &CustomError{Code: "DB_ERROR", Message: "Error fetching movies"}
	}

	if movies == nil {
		movies = []models.Movie{}
	}

	var result []models.VideoWithMovieResponse

	// For each movie, get its videos
	for _, movie := range movies {
		// Generate presigned URL for poster if it exists
		posterURL := movie.Poster
		if movie.Poster != "" && !strings.HasPrefix(movie.Poster, "http") {
			// It's an S3 key, generate presigned URL
			signedURL, err := s.s3Service.GenerateStreamURL(ctx, movie.Poster)
			if err != nil {
				logger.Logger.Error("Failed to generate poster URL", zap.Error(err) )
			} else {
				posterURL = signedURL
			}
		}

		movieResp := &models.MovieResponse{
			MovieID:     movie.MovieID,
			UserID:      movie.UserID,
			Title:       movie.Title,
			Description: movie.Description,
			Genre:       movie.Genre,
			Poster:      posterURL, // Use presigned URL
			Thumbnail:   movie.Thumbnail,
			Duration:    movie.Duration,
			ReleaseDate: movie.ReleaseDate,
			ViewCount:   movie.ViewCount,
			Rating:      movie.Rating,
			CreatedAt:   movie.CreatedAt,
		}

		videos, err := s.videoRepo.GetVideosByMovieID(ctx, movie.MovieID)
		if err != nil {
			continue
		}

		var videoResps []*models.VideoResponse
		for _, video := range videos {
			videoResps = append(videoResps, &models.VideoResponse{
				VideoID:               video.VideoID,
				MovieID:               video.MovieID,
				UserID:                video.UserID,
				Quality:               video.Quality,
				HLSPlaylistURL:        video.HLSPlaylistURL,
				Status:                video.Status,
				ProcessingProgress:    video.ProcessingProgress,
				ProcessingStartedAt:   video.ProcessingStartedAt,
				ProcessingCompletedAt: video.ProcessingCompletedAt,
				CreatedAt:             video.CreatedAt,
			})
		}

		result = append(result, models.VideoWithMovieResponse{
			Movie:  movieResp,
			Videos: videoResps,
		})
	}

	return result, nil
}

// UpdateMovieMetadata updates movie information
func (s *VideoService) UpdateMovieMetadata(ctx context.Context, userID string, movieID string, title string, description string, genre string) error {
	if userID == "" {
		return &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	if movieID == "" {
		return &CustomError{Code: "MOVIE_ID_REQUIRED", Message: "Movie ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Fetch movie to verify ownership
	movie, err := s.movieRepo.GetMovieByID(ctx, movieID)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Error fetching movie"}
	}

	if movie == nil {
		return &CustomError{Code: "MOVIE_NOT_FOUND", Message: "Movie not found"}
	}

	if movie.UserID != userID {
		return &CustomError{Code: "UNAUTHORIZED", Message: "You can only update your own movies"}
	}

	updateData := bson.M{
		"updated_at": time.Now(),
	}

	if title != "" {
		updateData["title"] = title
	}
	if description != "" {
		updateData["description"] = description
	}
	if genre != "" {
		updateData["genre"] = genre
	}

	err = s.movieRepo.UpdateMovie(ctx, movieID, updateData)
	if err != nil {
		return &CustomError{Code: "DB_ERROR", Message: "Failed to update movie metadata"}
	}

	return nil
}
