package handler

import (
	"errors"
	"net/http"
	"time"

	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

type UserResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user account.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body validation.RegisterRequest true "Registration data"
// @Success 201 {object} map[string]interface{} "User registered successfully"
// @Failure 400 {object} map[string]string "Invalid user input"
// @Failure 409 {object} map[string]string "Email already used"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RegisterRequest](c)
	if !ok {
		return
	}

	user, err := h.authService.Register(
		c.Request.Context(),
		req.Name,
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
		case errors.Is(err, service.ErrEmailAlreadyUsed):
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
		"data": UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
	})
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return an access token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body validation.LoginRequest true "Login credentials"
// @Success 200 {object} map[string]interface{} "Login successful"
// @Failure 400 {object} map[string]string "Invalid user input"
// @Failure 401 {object} map[string]string "Invalid credentials"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	req, ok := getValidatedRequest[validation.LoginRequest](c)
	if !ok {
		return
	}

	user, accessToken, refreshToken, err := h.authService.Login(
		c.Request.Context(),
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserInput):
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
		case errors.Is(err, service.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login successful",
		"data": LoginResponse{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
		},
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RefreshTokenRequest](c)
	if !ok {
		return
	}

	accessToken, refreshToken, err := h.authService.Refresh(
		c.Request.Context(),
		req.RefreshToken,
	)
	if err != nil {
		handleServiceError(c, err, "refresh token", "Invalid refresh token")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "token refreshed successfully",
		"data": RefreshResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
		},
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	req, ok := getValidatedRequest[validation.LogoutRequest](c)
	if !ok {
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		handleServiceError(c, err, "logout", "Invalid refresh token")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}
