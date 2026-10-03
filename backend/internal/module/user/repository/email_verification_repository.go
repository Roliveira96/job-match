package repository

import (
	"context"

	"github.com/job-match/backend/internal/module/user/domain"
	"gorm.io/gorm"
)

type EmailVerificationRepository interface {
	Create(ctx context.Context, tx *gorm.DB, verification *domain.EmailVerification) error
	FindByToken(ctx context.Context, token string) (*domain.EmailVerification, error)
	DeleteByToken(ctx context.Context, tx *gorm.DB, token string) error
	DeleteByUserID(ctx context.Context, tx *gorm.DB, userID string) error
}

type emailVerificationRepository struct {
	db *gorm.DB
}

func NewEmailVerificationRepository(db *gorm.DB) EmailVerificationRepository {
	return &emailVerificationRepository{db: db}
}

func (r *emailVerificationRepository) conn(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *emailVerificationRepository) Create(ctx context.Context, tx *gorm.DB, verification *domain.EmailVerification) error {
	return r.conn(tx).WithContext(ctx).Create(verification).Error
}

func (r *emailVerificationRepository) FindByToken(ctx context.Context, token string) (*domain.EmailVerification, error) {
	var verification domain.EmailVerification
	err := r.db.WithContext(ctx).First(&verification, "token = ?", token).Error
	if err != nil {
		return nil, err
	}
	return &verification, nil
}

func (r *emailVerificationRepository) DeleteByToken(ctx context.Context, tx *gorm.DB, token string) error {
	return r.conn(tx).WithContext(ctx).Delete(&domain.EmailVerification{}, "token = ?", token).Error
}

func (r *emailVerificationRepository) DeleteByUserID(ctx context.Context, tx *gorm.DB, userID string) error {
	return r.conn(tx).WithContext(ctx).Delete(&domain.EmailVerification{}, "user_id = ?", userID).Error
}
