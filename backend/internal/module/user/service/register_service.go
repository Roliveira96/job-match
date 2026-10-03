package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/messaging"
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

// verificationTokenTTL define a validade do token de ativação de conta.
const verificationTokenTTL = 24 * time.Hour

type RegisterService struct {
	db               *gorm.DB
	repo             repository.UserRepository
	verificationRepo repository.EmailVerificationRepository
	keycloak         *identity.KeycloakClient
	minio            *storage.MinIOClient
	nats             *messaging.Client
	logger           *zap.Logger
}

func NewRegisterService(
	db *gorm.DB,
	repo repository.UserRepository,
	verificationRepo repository.EmailVerificationRepository,
	keycloak *identity.KeycloakClient,
	minio *storage.MinIOClient,
	nats *messaging.Client,
	logger *zap.Logger,
) *RegisterService {
	return &RegisterService{
		db:               db,
		repo:             repo,
		verificationRepo: verificationRepo,
		keycloak:         keycloak,
		minio:            minio,
		nats:             nats,
		logger:           logger,
	}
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
	var verificationToken *domain.EmailVerification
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
		if err := s.repo.Create(ctx, tx, user); err != nil {
			return err
		}

		// 2c. Gera token de verificação de e-mail (uso único, 24h)
		verificationToken, err = newEmailVerification(user.ID)
		if err != nil {
			return err
		}
		return s.verificationRepo.Create(ctx, tx, verificationToken)
	})

	// 3. Rollback de compensação: remove do Keycloak se a transação local falhou
	if txErr != nil {
		s.logger.Error("local tx failed, rolling back keycloak user",
			zap.String("keycloakID", keycloakID), zap.Error(txErr))
		_ = s.keycloak.DeleteUser(ctx, keycloakID)
		return nil, txErr
	}

	publishUserRegistered(s.nats, s.logger, user, verificationToken.Token)

	return &RegisterOutput{User: user}, nil
}

// newEmailVerification cria um token UUIDv7 de ativação com validade de 24h.
func newEmailVerification(userID string) (*domain.EmailVerification, error) {
	token, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate verification token: %w", err)
	}
	return &domain.EmailVerification{
		Token:     token.String(),
		UserID:    userID,
		ExpiresAt: time.Now().Add(verificationTokenTTL),
	}, nil
}

// publishUserRegistered dispara o evento que aciona o e-mail de ativação
// (usado no cadastro e no reenvio de verificação).
func publishUserRegistered(nats *messaging.Client, logger *zap.Logger, user *domain.User, verificationToken string) {
	if nats == nil || nats.Conn == nil {
		return
	}
	logger.Info("publishing user registered event", zap.String("userID", user.ID))

	payload, err := json.Marshal(map[string]string{
		"user_id":            user.ID,
		"first_name":         user.FirstName,
		"email":              user.Email,
		"verification_token": verificationToken,
	})
	if err != nil {
		logger.Error("failed to marshal user registered event payload", zap.Error(err))
		return
	}

	if err := nats.Conn.Publish("jobmatch.user.registered", payload); err != nil {
		logger.Error("failed to publish user registered event", zap.Error(err))
	}
}
