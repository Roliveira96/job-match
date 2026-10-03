package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/messaging"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/repository"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ErrTokenInvalid    = errors.New("token inválido ou expirado")
	ErrAlreadyVerified = errors.New("este e-mail já foi verificado")
	ErrUserNotFound    = errors.New("usuário não localizado")
)

type VerificationService struct {
	db               *gorm.DB
	userRepo         repository.UserRepository
	verificationRepo repository.EmailVerificationRepository
	keycloak         *identity.KeycloakClient
	nats             *messaging.Client
	logger           *zap.Logger
}

func NewVerificationService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	verificationRepo repository.EmailVerificationRepository,
	keycloak *identity.KeycloakClient,
	nats *messaging.Client,
	logger *zap.Logger,
) *VerificationService {
	return &VerificationService{
		db:               db,
		userRepo:         userRepo,
		verificationRepo: verificationRepo,
		keycloak:         keycloak,
		nats:             nats,
		logger:           logger,
	}
}

// Verify ativa a conta associada ao token: marca email_verified no Postgres,
// sincroniza o Keycloak e remove o token para impedir reuso.
func (s *VerificationService) Verify(ctx context.Context, token string) error {
	verification, err := s.verificationRepo.FindByToken(ctx, token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTokenInvalid
		}
		return fmt.Errorf("find verification token: %w", err)
	}

	if verification.Expired(time.Now()) {
		return ErrTokenInvalid
	}

	user, err := s.userRepo.FindByID(ctx, verification.UserID)
	if err != nil {
		return fmt.Errorf("find user for verification: %w", err)
	}

	// A escrita no Keycloak acontece dentro da transação local: se o Keycloak
	// falhar, a transação sofre rollback e o token continua válido para retry.
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.userRepo.SetEmailVerified(ctx, tx, user.ID); err != nil {
			return fmt.Errorf("set email verified: %w", err)
		}
		if err := s.verificationRepo.DeleteByToken(ctx, tx, token); err != nil {
			return fmt.Errorf("delete verification token: %w", err)
		}
		if err := s.keycloak.SetEmailVerified(ctx, user.KeycloakID, true); err != nil {
			s.logger.Error("keycloak email verified sync failed, rolling back local tx",
				zap.String("userID", user.ID), zap.Error(err))
			return fmt.Errorf("sync keycloak: %w", err)
		}
		return nil
	})
}

// Resend invalida tokens anteriores, gera um novo e redispara o e-mail de ativação.
func (s *VerificationService) Resend(ctx context.Context, email string) error {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("find user by email: %w", err)
	}

	if user.EmailVerified {
		return ErrAlreadyVerified
	}

	var verification *domain.EmailVerification
	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.verificationRepo.DeleteByUserID(ctx, tx, user.ID); err != nil {
			return fmt.Errorf("delete previous tokens: %w", err)
		}
		verification, err = newEmailVerification(user.ID)
		if err != nil {
			return err
		}
		return s.verificationRepo.Create(ctx, tx, verification)
	})
	if txErr != nil {
		return txErr
	}

	publishUserRegistered(s.nats, s.logger, user, verification.Token)
	return nil
}
