package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Genre struct {
	GenreID   int    `bson:"genre_id" json:"genre_id" validate:"required"`
	GenreName string `bson:"genre_name" json:"genre_name" validate:"required,min=2,max=100"`
}

type Ranking struct {
	RankingValue int    `bson:"ranking_value" json:"ranking_value" validate:"required"`
	RankingName  string `bson:"ranking_name" json:"ranking_name" validate:"required"`
}

// Movie represents the movie metadata and information
type Movie struct {
	ID          bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	MovieID     string        `json:"movie_id" bson:"movie_id" validate:"required"`
	UserID      string        `json:"user_id" bson:"user_id" validate:"required"`
	Title       string        `json:"title" bson:"title" validate:"required,min=1,max=200"`
	Description string        `json:"description" bson:"description" validate:"max=1000"`
	Genre       interface{}   `json:"genre" bson:"genre" validate:"required"` // Can be string or []string
	Poster      string        `json:"poster" bson:"poster"`
	Thumbnail   string        `json:"thumbnail" bson:"thumbnail"`
	Duration    int           `json:"duration" bson:"duration"` // in seconds
	ReleaseDate time.Time     `json:"release_date" bson:"release_date"`
	ViewCount   int64         `json:"view_count" bson:"view_count"`
	Rating      float64       `json:"rating" bson:"rating"` // average rating (0-10)
	CreatedAt   time.Time     `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" bson:"updated_at"`
}

// MovieUploadRequest for creating a new movie
type MovieUploadRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=1000"`
	Genre       string `json:"genre" validate:"required"`
	FileName    string `json:"file_name" validate:"required"` // Original video file name
	Poster      string `json:"poster"`                         // Base64 or URL for poster image
	ReleaseDate string `json:"release_date"`                  // optional: ISO format (YYYY-MM-DD)
}

// MovieResponse for API responses
type MovieResponse struct {
	MovieID     string      `json:"movie_id"`
	UserID      string      `json:"user_id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Genre       interface{} `json:"genre"` // Can be string or []string
	Poster      string      `json:"poster"`
	Thumbnail   string      `json:"thumbnail"`
	Duration    int         `json:"duration"`
	ReleaseDate time.Time   `json:"release_date"`
	ViewCount   int64       `json:"view_count"`
	Rating      float64     `json:"rating"`
	CreatedAt   time.Time   `json:"created_at"`
}
