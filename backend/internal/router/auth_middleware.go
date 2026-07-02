package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/user/repository"
	"github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
)

func AuthMiddleware(repo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("access_token")
		if err != nil || token == "" {
			customerrors.Respond(c, customerrors.ErrUnauthorized("missing access token"))
			c.Abort()
			return
		}

		claims, err := service.DecodeJWTClaims(token)
		if err != nil {
			customerrors.Respond(c, customerrors.ErrUnauthorized("invalid access token"))
			c.Abort()
			return
		}

		expFloat, ok := claims["exp"].(float64)
		if !ok || time.Now().Unix() > int64(expFloat) {
			customerrors.Respond(c, customerrors.ErrUnauthorized("access token expired"))
			c.Abort()
			return
		}

		keycloakID, ok := claims["sub"].(string)
		if !ok || keycloakID == "" {
			customerrors.Respond(c, customerrors.ErrUnauthorized("invalid token claims"))
			c.Abort()
			return
		}

		user, err := repo.FindByKeycloakID(c.Request.Context(), keycloakID)
		if err != nil {
			customerrors.Respond(c, customerrors.ErrUnauthorized("user not found locally"))
			c.Abort()
			return
		}

		// Set user identity details in Gin context for handlers
		c.Set("user", user)
		c.Set("user_id", user.ID)
		c.Set("keycloak_id", keycloakID)
		c.Next()
	}
}
