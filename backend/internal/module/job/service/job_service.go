package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	companyRepo "github.com/job-match/backend/internal/module/company/repository"
	"github.com/job-match/backend/internal/module/job/domain"
	"github.com/job-match/backend/internal/module/job/repository"
	userRepo "github.com/job-match/backend/internal/module/user/repository"
	"github.com/job-match/backend/pkg/customerrors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Screener dispara a triagem automatizada (fase 1 do funil) após a publicação.
// Implementado pelo MatchService; interface local evita acoplamento entre módulos.
type Screener interface {
	ScreenJob(ctx context.Context, jobID string) error
}

type RequirementInput struct {
	Technology string `json:"technology"`
	MinMonths  int    `json:"min_months"`
}

type JobInput struct {
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	WorkModel    string             `json:"work_model"`
	SalaryMin    int                `json:"salary_min"`
	SalaryMax    int                `json:"salary_max"`
	Requirements []RequirementInput `json:"requirements"`
}

type JobService struct {
	db          *gorm.DB
	repo        repository.JobRepository
	companyRepo companyRepo.CompanyRepository
	profileRepo userRepo.ProfileRepository
	screener    Screener
	logger      *zap.Logger
}

func NewJobService(
	db *gorm.DB,
	repo repository.JobRepository,
	companies companyRepo.CompanyRepository,
	profiles userRepo.ProfileRepository,
	screener Screener,
	logger *zap.Logger,
) *JobService {
	return &JobService{
		db:          db,
		repo:        repo,
		companyRepo: companies,
		profileRepo: profiles,
		screener:    screener,
		logger:      logger,
	}
}

// companyOf resolve a empresa do usuário autenticado (dono).
func (s *JobService) companyOf(ctx context.Context, userID string) (string, error) {
	company, err := s.companyRepo.FindByOwnerUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", customerrors.ErrNotFound("user has no company")
		}
		return "", fmt.Errorf("find company: %w", err)
	}
	return company.ID, nil
}

func (s *JobService) validate(ctx context.Context, input JobInput) ([]domain.JobRequirement, error) {
	if input.Title == "" {
		return nil, customerrors.ErrBadRequest("job title is required")
	}
	switch input.WorkModel {
	case domain.WorkModelRemote, domain.WorkModelHybrid, domain.WorkModelOnsite:
	default:
		return nil, customerrors.ErrBadRequest("work_model must be remote, hybrid or onsite")
	}
	if input.SalaryMin < 0 || input.SalaryMax < 0 || (input.SalaryMax > 0 && input.SalaryMax < input.SalaryMin) {
		return nil, customerrors.ErrBadRequest("invalid salary range")
	}
	if len(input.Requirements) == 0 {
		return nil, customerrors.ErrBadRequest("at least one technology requirement is required")
	}

	var names []string
	for _, req := range input.Requirements {
		if req.MinMonths < 0 {
			return nil, customerrors.ErrBadRequest("min_months cannot be negative")
		}
		names = append(names, req.Technology)
	}

	techs, err := s.profileRepo.FindTechnologiesByNames(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("query technologies: %w", err)
	}
	techByName := make(map[string]string, len(techs))
	for _, t := range techs {
		techByName[t.Name] = t.ID
	}

	requirements := make([]domain.JobRequirement, 0, len(input.Requirements))
	seen := make(map[string]bool)
	for _, req := range input.Requirements {
		techID, ok := techByName[req.Technology]
		if !ok {
			return nil, customerrors.ErrBadRequest("technology not allowed: " + req.Technology)
		}
		if seen[techID] {
			return nil, customerrors.ErrBadRequest("duplicated technology requirement: " + req.Technology)
		}
		seen[techID] = true
		requirements = append(requirements, domain.JobRequirement{
			TechnologyID: techID,
			MinMonths:    req.MinMonths,
		})
	}
	return requirements, nil
}

func (s *JobService) Create(ctx context.Context, userID string, input JobInput) (*domain.Job, error) {
	companyID, err := s.companyOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	requirements, err := s.validate(ctx, input)
	if err != nil {
		return nil, err
	}

	uid, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("generate job uuid: %w", err)
	}

	job := &domain.Job{
		ID:          uid.String(),
		CompanyID:   companyID,
		Title:       input.Title,
		Description: input.Description,
		WorkModel:   input.WorkModel,
		SalaryMin:   input.SalaryMin,
		SalaryMax:   input.SalaryMax,
		Status:      domain.StatusDraft,
	}
	for i := range requirements {
		requirements[i].JobID = job.ID
	}

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		job.Requirements = nil
		if err := s.repo.Create(ctx, tx, job); err != nil {
			return fmt.Errorf("create job: %w", err)
		}
		if err := s.repo.ReplaceRequirements(ctx, tx, job.ID, requirements); err != nil {
			return fmt.Errorf("save requirements: %w", err)
		}
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return s.repo.FindByID(ctx, job.ID)
}

func (s *JobService) Update(ctx context.Context, userID, jobID string, input JobInput) (*domain.Job, error) {
	job, err := s.getOwned(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	requirements, err := s.validate(ctx, input)
	if err != nil {
		return nil, err
	}
	for i := range requirements {
		requirements[i].JobID = job.ID
	}

	job.Title = input.Title
	job.Description = input.Description
	job.WorkModel = input.WorkModel
	job.SalaryMin = input.SalaryMin
	job.SalaryMax = input.SalaryMax

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.Update(ctx, tx, job); err != nil {
			return fmt.Errorf("update job: %w", err)
		}
		if err := s.repo.ReplaceRequirements(ctx, tx, job.ID, requirements); err != nil {
			return fmt.Errorf("save requirements: %w", err)
		}
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return s.repo.FindByID(ctx, job.ID)
}

// Publish coloca a vaga no ar e dispara a varredura de triagem em lote.
func (s *JobService) Publish(ctx context.Context, userID, jobID string) (*domain.Job, error) {
	job, err := s.getOwned(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	if job.Status == domain.StatusPublished {
		return nil, customerrors.ErrConflict("job is already published")
	}

	job.Status = domain.StatusPublished
	if err := s.repo.Update(ctx, nil, job); err != nil {
		return nil, fmt.Errorf("publish job: %w", err)
	}

	if err := s.screener.ScreenJob(ctx, job.ID); err != nil {
		// A triagem pode ser reexecutada depois; a publicação em si teve sucesso.
		s.logger.Error("screening after publish failed", zap.String("job_id", job.ID), zap.Error(err))
	}

	return s.repo.FindByID(ctx, job.ID)
}

func (s *JobService) Close(ctx context.Context, userID, jobID string) (*domain.Job, error) {
	job, err := s.getOwned(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}
	job.Status = domain.StatusClosed
	if err := s.repo.Update(ctx, nil, job); err != nil {
		return nil, fmt.Errorf("close job: %w", err)
	}
	return job, nil
}

func (s *JobService) List(ctx context.Context, userID string) ([]domain.Job, error) {
	companyID, err := s.companyOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.FindByCompanyID(ctx, companyID)
}

func (s *JobService) Get(ctx context.Context, userID, jobID string) (*domain.Job, error) {
	return s.getOwned(ctx, userID, jobID)
}

func (s *JobService) getOwned(ctx context.Context, userID, jobID string) (*domain.Job, error) {
	companyID, err := s.companyOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	job, err := s.repo.FindByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("job not found")
		}
		return nil, fmt.Errorf("find job: %w", err)
	}
	if job.CompanyID != companyID {
		return nil, customerrors.ErrNotFound("job not found")
	}
	return job, nil
}
