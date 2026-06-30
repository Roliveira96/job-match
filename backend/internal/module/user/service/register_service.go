package service

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/storage"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/repository"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type RegisterInput struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
	Avatar    io.Reader
	AvatarExt string
}

type RegisterOutput struct {
	User *domain.User
}

type RegisterService struct {
	db       *gorm.DB
	repo     repository.UserRepository
	keycloak *identity.KeycloakClient
	minio    *storage.MinIOClient
	logger   *zap.Logger
}

func NewRegisterService(
	db *gorm.DB,
	repo repository.UserRepository,
	keycloak *identity.KeycloakClient,
	minio *storage.MinIOClient,
	logger *zap.Logger,
) *RegisterService {
	return &RegisterService{db: db, repo: repo, keycloak: keycloak, minio: minio, logger: logger}
}

func (s *RegisterService) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	// 1. Cria usuário no Keycloak
	keycloakID, err := s.keycloak.CreateUser(ctx, identity.CreateUserRequest{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Username:  input.Email,
		Enabled:   true,
		Credentials: []identity.KeycloakCredential{
			{Type: "password", Value: input.Password, Temporary: false},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create keycloak user: %w", err)
	}

	// 2. Persiste localmente dentro de uma transação
	var user *domain.User
	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 2a. Processa e faz upload do avatar
		avatarURL := ""
		if input.Avatar != nil {
			avatarData, err := io.ReadAll(input.Avatar)
			if err != nil {
				return fmt.Errorf("read avatar: %w", err)
			}

			// TODO: converter para AVIF via govips antes do upload
			objectName := fmt.Sprintf("%s.avif", keycloakID)
			url, err := s.minio.UploadAvatar(ctx, objectName, avatarData, "image/avif")
			if err != nil {
				return fmt.Errorf("upload avatar: %w", err)
			}
			avatarURL = url
		}

		// 2b. Gera UUIDv7 e persiste
		userID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate uuid: %w", err)
		}

		user = &domain.User{
			ID:            userID.String(),
			KeycloakID:    keycloakID,
			FirstName:     input.FirstName,
			LastName:      input.LastName,
			Email:         input.Email,
			AvatarURL:     avatarURL,
			EmailVerified: false,
		}
		return s.repo.Create(ctx, tx, user)
	})

	// 3. Rollback de compensação: remove do Keycloak se a transação local falhou
	if txErr != nil {
		s.logger.Error("local tx failed, rolling back keycloak user",
			zap.String("keycloakID", keycloakID), zap.Error(txErr))
		_ = s.keycloak.DeleteUser(ctx, keycloakID)
		return nil, txErr
	}

	return &RegisterOutput{User: user}, nil
}
