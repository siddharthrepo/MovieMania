package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/utils"
)

type UserController struct {
	service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{service: service}
}

func (ctrl *UserController) RegisterUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data", "error_msg": err.Error()})
		return
	}

	if err := ctrl.service.RegisterUser(c, user); err != nil {
		// Check error type
		if customErr, ok := err.(*services.CustomError); ok {
			if customErr.Code == "EMAIL_EXISTS" {
				c.JSON(http.StatusConflict, gin.H{"error": customErr.Message})
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user", "error_msg": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

func (ctrl *UserController) LoginUser(c *gin.Context) {
	var userLogin models.UserLogin

	if err := c.ShouldBindJSON(&userLogin); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	user, err := ctrl.service.LoginUser(c, userLogin.Email, userLogin.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Generate tokens
	token, refreshToken, err := utils.GenerateAllTokens(user.Email, user.FirstName, user.LastName, user.Role, user.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate tokens", "error_msg": err.Error()})
		return
	}

	// Update tokens in database
	if err := ctrl.service.UpdateUserTokens(c, user.UserID, token, refreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tokens", "error_msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		UserId:          user.UserID,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		Email:           user.Email,
		Role:            user.Role,
		Token:           token,
		RefreshToken:    refreshToken,
		FavouriteGenres: user.FavouriteGenres,
	})
}

func (ctrl *UserController) LogoutHandler(c *gin.Context) {
	var logoutReq struct {
		UserId string `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&logoutReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Clear tokens
	if err := ctrl.service.UpdateUserTokens(c, logoutReq.UserId, "", ""); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error logging out"})
		return
	}

	// Clear cookies
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
	})

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
	})

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (ctrl *UserController) RefreshTokenHandler(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unable to retrieve refresh token from cookie"})
		return
	}

	claim, err := utils.ValidateRefreshToken(refreshToken)
	if err != nil || claim == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
		return
	}

	user, err := ctrl.service.GetUserByID(c, claim.UserId)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	newToken, newRefreshToken, err := utils.GenerateAllTokens(user.Email, user.FirstName, user.LastName, user.Role, user.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating new tokens"})
		return
	}

	if err := ctrl.service.UpdateUserTokens(c, user.UserID, newToken, newRefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating tokens"})
		return
	}

	c.SetCookie("access_token", newToken, 86400, "/", "localhost", true, true)
	c.SetCookie("refresh_token", newRefreshToken, 604800, "/", "localhost", true, true)

	c.JSON(http.StatusOK, gin.H{"message": "Tokens refreshed"})
}
