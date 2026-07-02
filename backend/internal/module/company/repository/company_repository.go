package repository

import (
	"context"

	"github.com/job-match/backend/internal/module/company/domain"
	"gorm.io/gorm"
)

type CompanyRepository interface {
	Create(ctx context.Context, tx *gorm.DB, company *domain.Company) error
	Update(ctx context.Context, tx *gorm.DB, company *domain.Company) error
	FindByID(ctx context.Context, id string) (*domain.Company, error)
	FindByOwnerUserID(ctx context.Context, ownerUserID string) (*domain.Company, error)
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) Create(ctx context.Context, tx *gorm.DB, company *domain.Company) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(company).Error
}

func (r *companyRepository) Update(ctx context.Context, tx *gorm.DB, company *domain.Company) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Save(company).Error
}

func (r *companyRepository) FindByID(ctx context.Context, id string) (*domain.Company, error) {
	var company domain.Company
	err := r.db.WithContext(ctx).First(&company, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &company, nil
}

func (r *companyRepository) FindByOwnerUserID(ctx context.Context, ownerUserID string) (*domain.Company, error) {
	var company domain.Company
	err := r.db.WithContext(ctx).Where("owner_user_id = ?", ownerUserID).First(&company).Error
	if err != nil {
		return nil, err
	}
	return &company, nil
}
