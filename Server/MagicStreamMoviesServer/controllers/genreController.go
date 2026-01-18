package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
)

type GenreController struct {
	service *services.GenreService
}

func NewGenreController(service *services.GenreService) *GenreController {
	return &GenreController{service: service}
}

func (ctrl *GenreController) GetGenres(c *gin.Context) {
	genres, err := ctrl.service.GetAllGenres(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch genres", "error_msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, genres)
}
