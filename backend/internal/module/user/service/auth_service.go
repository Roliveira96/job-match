package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/repository"
	"go.uber.org/zap"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	AccessToken  string
	RefreshToken string
	User         *domain.User
}

type AuthService struct {
	repo     repository.UserRepository
	keycloak *identity.KeycloakClient
	logger   *zap.Logger
}

func NewAuthService(
	repo repository.UserRepository,
	keycloak *identity.KeycloakClient,
	logger *zap.Logger,
) *AuthService {
	return &AuthService{
		repo:     repo,
		keycloak: keycloak,
		logger:   logger,
	}
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	// 1. Authenticate against Keycloak
	accessToken, refreshToken, err := s.keycloak.Login(ctx, input.Email, input.Password)
	if err != nil {
		s.logger.Warn("authentication failed", zap.String("email", input.Email), zap.Error(err))
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// 2. Decode claims to get KeycloakID (sub)
	claims, err := DecodeJWTClaims(accessToken)
	if err != nil {
		return nil, fmt.Errorf("decode token claims: %w", err)
	}

	keycloakID, ok := claims["sub"].(string)
	if !ok || keycloakID == "" {
		return nil, fmt.Errorf("keycloakID (sub claim) not found in token")
	}

	// 3. Find user in Postgres database
	user, err := s.repo.FindByKeycloakID(ctx, keycloakID)
	if err != nil {
		s.logger.Error("failed to find user by Keycloak ID", zap.String("keycloakID", keycloakID), zap.Error(err))
		return nil, fmt.Errorf("user not found locally: %w", err)
	}

	return &LoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	// Revoke on Keycloak
	err := s.keycloak.Logout(ctx, refreshToken)
	if err != nil {
		// Log but do not fail the flow to guarantee cookie clearing
		s.logger.Warn("keycloak logout revocation failed", zap.Error(err))
	}
	return nil
}

// DecodeJWTClaims parses the payload of a JWT token string.
func DecodeJWTClaims(tokenStr string) (map[string]interface{}, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}
	payloadSegment := parts[1]
	if l := len(payloadSegment) % 4; l > 0 {
		payloadSegment += strings.Repeat("=", 4-l)
	}
	payloadBytes, err := base64.URLEncoding.DecodeString(payloadSegment)
	if err != nil {
		payloadBytes, err = base64.StdEncoding.DecodeString(payloadSegment)
		if err != nil {
			return nil, fmt.Errorf("decode payload base64: %w", err)
		}
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("unmarshal claims: %w", err)
	}
	return claims, nil
}
