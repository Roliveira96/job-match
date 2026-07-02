package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/module/company/domain"
	"github.com/job-match/backend/internal/module/company/repository"
	"github.com/job-match/backend/pkg/customerrors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CompanyInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	WebsiteURL  string `json:"website_url"`
	LogoURL     string `json:"logo_url"`
}

type CompanyService struct {
	repo   repository.CompanyRepository
	logger *zap.Logger
}

func NewCompanyService(repo repository.CompanyRepository, logger *zap.Logger) *CompanyService {
	return &CompanyService{repo: repo, logger: logger}
}

func (s *CompanyService) Create(ctx context.Context, ownerUserID string, input CompanyInput) (*domain.Company, error) {
	if input.Name == "" {
		return nil, customerrors.ErrBadRequest("company name is required")
	}

	existing, err := s.repo.FindByOwnerUserID(ctx, ownerUserID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("check existing company: %w", err)
	}
	if existing != nil {
		return nil, customerrors.ErrConflict("user already owns a company")
	}

	uid, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate company uuid: %w", err)
	}

	company := &domain.Company{
		ID:          uid.String(),
		OwnerUserID: ownerUserID,
		Name:        input.Name,
		Description: input.Description,
		WebsiteURL:  input.WebsiteURL,
		LogoURL:     input.LogoURL,
	}

	if err := s.repo.Create(ctx, nil, company); err != nil {
		return nil, fmt.Errorf("create company: %w", err)
	}

	s.logger.Info("company created", zap.String("company_id", company.ID), zap.String("owner", ownerUserID))
	return company, nil
}

func (s *CompanyService) GetMine(ctx context.Context, ownerUserID string) (*domain.Company, error) {
	company, err := s.repo.FindByOwnerUserID(ctx, ownerUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("user has no company")
		}
		return nil, fmt.Errorf("find company: %w", err)
	}
	return company, nil
}

func (s *CompanyService) Update(ctx context.Context, ownerUserID string, input CompanyInput) (*domain.Company, error) {
	if input.Name == "" {
		return nil, customerrors.ErrBadRequest("company name is required")
	}

	company, err := s.GetMine(ctx, ownerUserID)
	if err != nil {
		return nil, err
	}

	company.Name = input.Name
	company.Description = input.Description
	company.WebsiteURL = input.WebsiteURL
	company.LogoURL = input.LogoURL

	if err := s.repo.Update(ctx, nil, company); err != nil {
		return nil, fmt.Errorf("update company: %w", err)
	}
	return company, nil
}
