package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
)

type AuthHandler struct {
	svc *service.AuthService
	env string
}

func NewAuthHandler(svc *service.AuthService, env string) *AuthHandler {
	return &AuthHandler{
		svc: svc,
		env: env,
	}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	out, err := h.svc.Login(c.Request.Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrUnauthorized("invalid credentials"))
		return
	}

	// Calculate Max-Age dynamically based on JWT claims expiration
	secure := h.env == "production"

	maxAgeAccess := 900 // Default 15m
	if accessClaims, err := service.DecodeJWTClaims(out.AccessToken); err == nil {
		if exp, ok := accessClaims["exp"].(float64); ok {
			maxAgeAccess = int(int64(exp) - time.Now().Unix())
			if maxAgeAccess < 0 {
				maxAgeAccess = 0
			}
		}
	}

	maxAgeRefresh := 604800 // Default 7d
	if refreshClaims, err := service.DecodeJWTClaims(out.RefreshToken); err == nil {
		if exp, ok := refreshClaims["exp"].(float64); ok {
			maxAgeRefresh = int(int64(exp) - time.Now().Unix())
			if maxAgeRefresh < 0 {
				maxAgeRefresh = 0
			}
		}
	}

	// Set secure HTTP-only cookies
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("access_token", out.AccessToken, maxAgeAccess, "/", "", secure, true)
	c.SetCookie("refresh_token", out.RefreshToken, maxAgeRefresh, "/", "", secure, true)

	c.JSON(http.StatusOK, gin.H{
		"id":             out.User.ID,
		"first_name":     out.User.FirstName,
		"last_name":      out.User.LastName,
		"email":          out.User.Email,
		"avatar_url":     out.User.AvatarURL,
		"email_verified": out.User.EmailVerified,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	secure := h.env == "production"

	// Get refresh token to invalidate in Keycloak
	refreshToken, err := c.Cookie("refresh_token")
	if err == nil && refreshToken != "" {
		_ = h.svc.Logout(c.Request.Context(), refreshToken)
	}

	// Always clear cookies regardless of Keycloak request success
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("access_token", "", -1, "/", "", secure, true)
	c.SetCookie("refresh_token", "", -1, "/", "", secure, true)

	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		customerrors.Respond(c, customerrors.ErrUnauthorized("unauthorized"))
		return
	}

	user, ok := userVal.(*domain.User)
	if !ok {
		customerrors.Respond(c, customerrors.ErrInternal("invalid user in context"))
		return
	}

	// Mesmo shape do payload de sucesso do login (snake_case esperado pelo frontend)
	c.JSON(http.StatusOK, gin.H{
		"id":             user.ID,
		"first_name":     user.FirstName,
		"last_name":      user.LastName,
		"email":          user.Email,
		"avatar_url":     user.AvatarURL,
		"email_verified": user.EmailVerified,
	})
}

