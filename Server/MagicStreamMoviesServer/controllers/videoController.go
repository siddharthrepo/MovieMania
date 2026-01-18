package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
)

type VideoController struct {
	service *services.VideoService
}

func NewVideoController(service *services.VideoService) *VideoController {
	return &VideoController{
		service: service,
	}
}

// CreateMovieAndGetUploadURL creates a movie and generates a pre-signed URL for uploading video
func (vc *VideoController) CreateMovieAndGetUploadURL(c *gin.Context) {
	var req models.MovieUploadRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	uploadInfo, err := vc.service.CreateMovieAndGetUploadURL(c.Request.Context(), userID.(string), req)
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    uploadInfo,
	})
}

// ConfirmVideoUpload saves video metadata after S3 upload completes and triggers SQS job
func (vc *VideoController) ConfirmVideoUpload(c *gin.Context) {
	var req models.VideoUploadConfirmRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	err := vc.service.ConfirmVideoUpload(c.Request.Context(), userID.(string), req)
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Video upload confirmed and processing started",
	})
}

// GetStreamURL returns HLS playlist URL for video streaming
func (vc *VideoController) GetStreamURL(c *gin.Context) {
	videoID := c.Param("video_id")

	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video ID is required"})
		return
	}

	streamInfo, err := vc.service.GetStreamURL(c.Request.Context(), videoID)
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			if customErr.Code == "VIDEO_NOT_FOUND" {
				c.JSON(http.StatusNotFound, gin.H{"error": customErr.Message})
			} else if customErr.Code == "VIDEO_NOT_READY" {
				c.JSON(http.StatusConflict, gin.H{"error": customErr.Message})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    streamInfo,
	})
}

// DeleteMovie deletes a movie and all associated videos from S3 and database
func (vc *VideoController) DeleteMovie(c *gin.Context) {
	movieID := c.Param("movie_id")

	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	err := vc.service.DeleteMovie(c.Request.Context(), userID.(string), movieID)
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			if customErr.Code == "UNAUTHORIZED" {
				c.JSON(http.StatusForbidden, gin.H{"error": customErr.Message})
			} else if customErr.Code == "MOVIE_NOT_FOUND" {
				c.JSON(http.StatusNotFound, gin.H{"error": customErr.Message})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Movie and all associated videos deleted successfully",
	})
}

// GetUserMovies retrieves all movies uploaded by the user with their video variants
func (vc *VideoController) GetUserMovies(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	movies, err := vc.service.GetUserMovies(c.Request.Context(), userID.(string))
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    movies,
		"count":   len(movies),
	})
}

// UpdateMovieMetadata updates movie information
func (vc *VideoController) UpdateMovieMetadata(c *gin.Context) {
	movieID := c.Param("movie_id")

	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Genre       string `json:"genre"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	err := vc.service.UpdateMovieMetadata(c.Request.Context(), userID.(string), movieID, req.Title, req.Description, req.Genre)
	if err != nil {
		if customErr, ok := err.(*services.CustomError); ok {
			if customErr.Code == "UNAUTHORIZED" {
				c.JSON(http.StatusForbidden, gin.H{"error": customErr.Message})
			} else if customErr.Code == "MOVIE_NOT_FOUND" {
				c.JSON(http.StatusNotFound, gin.H{"error": customErr.Message})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": customErr.Message})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Movie metadata updated successfully",
	})
}
