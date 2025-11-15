package handler

import (
	"net/http"

	"github.com/arjunsingh/auth-service/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles HTTP endpoints for auth service.
type AuthHandler struct {
	Service *service.AuthService // core service
}

// NewAuthHandler factory
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{Service: svc}
}

// LoginRequest payload for /login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"` // user's email
	Password string `json:"password" binding:"required"`     // user's password
}

// LoginResponse payload returned after successful login
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds until access token expiry
}

// Login handles user login, validates credentials, returns tokens.
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	// bind JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload", "details": err.Error()})
		return
	}

	// call service Authenticate
	access, refresh, err := h.Service.Authenticate(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication failed", "details": err.Error()})
		return
	}

	// return tokens and expiry (in seconds)
	c.JSON(http.StatusOK, LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(h.Service.AccessTTL.Seconds()),
	})
}

// RefreshRequest payload for /refresh
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh handles token rotation using refresh token.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	// call service to rotate tokens
	access, refresh, err := h.Service.RefreshTokens(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
		"expires_in":    int64(h.Service.AccessTTL.Seconds()),
	})
}

// LogoutRequest payload for /logout
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Logout invalidates refresh token and blacklists access token.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	// fetch access token from header if present
	auth := c.GetHeader("Authorization")
	accessToken := ""
	if auth != "" {
		parts := []string{}
		parts = append(parts, auth)
		// naive parsing, same format as middleware expects
		if len(auth) > 7 && auth[:7] == "Bearer " {
			accessToken = auth[7:]
		}
	}

	// call service logout
	_ = h.Service.Logout(req.RefreshToken, accessToken)

	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// ProtectedHandler simple test endpoint that requires valid JWT
func (h *AuthHandler) Protected(c *gin.Context) {
	userID, _ := c.Get("user_id")
	email, _ := c.Get("email")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"message": "protected endpoint access granted",
		"user":    userID,
		"email":   email,
		"role":    role,
	})
}
