package repository

import (
	"context"

	"github.com/job-match/backend/internal/module/job/domain"
	"gorm.io/gorm"
)

type JobRepository interface {
	Create(ctx context.Context, tx *gorm.DB, job *domain.Job) error
	Update(ctx context.Context, tx *gorm.DB, job *domain.Job) error
	ReplaceRequirements(ctx context.Context, tx *gorm.DB, jobID string, requirements []domain.JobRequirement) error
	FindByID(ctx context.Context, id string) (*domain.Job, error)
	FindByCompanyID(ctx context.Context, companyID string) ([]domain.Job, error)
	ListPublished(ctx context.Context) ([]domain.Job, error)
}

type jobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(ctx context.Context, tx *gorm.DB, job *domain.Job) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(job).Error
}

func (r *jobRepository) Update(ctx context.Context, tx *gorm.DB, job *domain.Job) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	// Omit associations: requirements são gerenciados via ReplaceRequirements.
	return db.WithContext(ctx).Omit("Requirements").Save(job).Error
}

func (r *jobRepository) ReplaceRequirements(ctx context.Context, tx *gorm.DB, jobID string, requirements []domain.JobRequirement) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	if err := db.WithContext(ctx).Where("job_id = ?", jobID).Delete(&domain.JobRequirement{}).Error; err != nil {
		return err
	}
	if len(requirements) == 0 {
		return nil
	}
	return db.WithContext(ctx).Omit("Technology").Create(&requirements).Error
}

func (r *jobRepository) FindByID(ctx context.Context, id string) (*domain.Job, error) {
	var job domain.Job
	err := r.db.WithContext(ctx).
		Preload("Requirements.Technology").
		First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) FindByCompanyID(ctx context.Context, companyID string) ([]domain.Job, error) {
	var jobs []domain.Job
	err := r.db.WithContext(ctx).
		Preload("Requirements.Technology").
		Where("company_id = ?", companyID).
		Order("created_at desc").
		Find(&jobs).Error
	if err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *jobRepository) ListPublished(ctx context.Context) ([]domain.Job, error) {
	var jobs []domain.Job
	err := r.db.WithContext(ctx).
		Preload("Requirements.Technology").
		Where("status = ?", domain.StatusPublished).
		Order("created_at desc").
		Find(&jobs).Error
	if err != nil {
		return nil, err
	}
	return jobs, nil
}
