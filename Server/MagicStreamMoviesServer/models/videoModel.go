package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Video represents a video file for a movie (different qualities)
type Video struct {
	ID                    bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	VideoID               string        `json:"video_id" bson:"video_id" validate:"required"`
	MovieID               string        `json:"movie_id" bson:"movie_id" validate:"required"` // Reference to Movie
	UserID                string        `json:"user_id" bson:"user_id" validate:"required"`
	Quality               string        `json:"quality" bson:"quality" validate:"required,oneof=360p 480p 720p 1080p"`                    // Video quality
	S3Key                 string        `json:"s3_key" bson:"s3_key" validate:"required"`                                                 // Original file S3 key
	HLSPlaylistURL        string        `json:"hls_playlist_url" bson:"hls_playlist_url"`                                                 // Path to quality.m3u8
	MasterPlaylistURL     string        `json:"master_playlist_url" bson:"master_playlist_url"`                                           // Path to master.m3u8
	FileSize              int64         `json:"file_size" bson:"file_size"`                                                               // Original file size
	TranscodedFileSize    int64         `json:"transcoded_file_size" bson:"transcoded_file_size"`                                         // Size after transcoding
	Status                string        `json:"status" bson:"status" validate:"required,oneof=uploading processing ready failed deleted"` // Status of video
	ProcessingProgress    int           `json:"processing_progress" bson:"processing_progress"`                                           // 0-100
	ProcessingStartedAt   time.Time     `json:"processing_started_at" bson:"processing_started_at"`
	ProcessingCompletedAt time.Time     `json:"processing_completed_at" bson:"processing_completed_at"`
	ErrorMessage          string        `json:"error_message" bson:"error_message"` // If status is failed
	CreatedAt             time.Time     `json:"created_at" bson:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at" bson:"updated_at"`
}

// VideoUploadConfirmRequest confirms the video upload from S3
type VideoUploadConfirmRequest struct {
	MovieID   string `json:"movie_id" validate:"required"`
	S3Key     string `json:"s3_key" validate:"required"`
	Duration  int    `json:"duration"`
	FileSize  int64  `json:"file_size"`
	Thumbnail string `json:"thumbnail"`
	PosterS3Key string `json:"poster_s3_key"` // S3 key for uploaded poster
}

// VideoResponse for API responses
type VideoResponse struct {
	VideoID               string    `json:"video_id"`
	MovieID               string    `json:"movie_id"`
	UserID                string    `json:"user_id"`
	Quality               string    `json:"quality"`
	HLSPlaylistURL        string    `json:"hls_playlist_url"`
	Status                string    `json:"status"`
	ProcessingProgress    int       `json:"processing_progress"`
	ProcessingStartedAt   time.Time `json:"processing_started_at"`
	ProcessingCompletedAt time.Time `json:"processing_completed_at"`
	CreatedAt             time.Time `json:"created_at"`
}

// VideoWithMovieResponse combines movie and video details
type VideoWithMovieResponse struct {
	Movie  *MovieResponse   `json:"movie"`
	Videos []*VideoResponse `json:"videos"` // All quality variants
}
