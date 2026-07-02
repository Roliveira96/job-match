package repository

import (
	"context"

	"github.com/job-match/backend/internal/module/match/domain"
	userDomain "github.com/job-match/backend/internal/module/user/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MatchRepository interface {
	UpsertPrematches(ctx context.Context, matches []domain.JobMatch) error
	Save(ctx context.Context, match *domain.JobMatch) error
	FindByJobAndUser(ctx context.Context, jobID, userID string) (*domain.JobMatch, error)
	ListByJob(ctx context.Context, jobID string) ([]domain.JobMatch, error)
	ListByUser(ctx context.Context, userID string) ([]domain.JobMatch, error)
	ListCandidateUserIDs(ctx context.Context) ([]string, error)
}

type matchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) MatchRepository {
	return &matchRepository{db: db}
}

// UpsertPrematches insere novos prematches sem sobrescrever decisões já tomadas
// em registros existentes (ON CONFLICT DO NOTHING no par job_id/user_id).
func (r *matchRepository) UpsertPrematches(ctx context.Context, matches []domain.JobMatch) error {
	if len(matches) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Omit("Job").
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "job_id"}, {Name: "user_id"}},
			DoNothing: true,
		}).
		Create(&matches).Error
}

func (r *matchRepository) Save(ctx context.Context, match *domain.JobMatch) error {
	return r.db.WithContext(ctx).Omit("Job").Save(match).Error
}

func (r *matchRepository) FindByJobAndUser(ctx context.Context, jobID, userID string) (*domain.JobMatch, error) {
	var match domain.JobMatch
	err := r.db.WithContext(ctx).
		Where("job_id = ? AND user_id = ?", jobID, userID).
		First(&match).Error
	if err != nil {
		return nil, err
	}
	return &match, nil
}

func (r *matchRepository) ListByJob(ctx context.Context, jobID string) ([]domain.JobMatch, error) {
	var matches []domain.JobMatch
	err := r.db.WithContext(ctx).
		Where("job_id = ?", jobID).
		Order("score desc, created_at asc").
		Find(&matches).Error
	if err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *matchRepository) ListByUser(ctx context.Context, userID string) ([]domain.JobMatch, error) {
	var matches []domain.JobMatch
	err := r.db.WithContext(ctx).
		Preload("Job.Requirements.Technology").
		Where("user_id = ?", userID).
		Order("score desc, created_at asc").
		Find(&matches).Error
	if err != nil {
		return nil, err
	}
	return matches, nil
}

// ListCandidateUserIDs retorna os usuários com pelo menos uma experiência
// cadastrada — o universo elegível para a varredura de triagem.
func (r *matchRepository) ListCandidateUserIDs(ctx context.Context) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&userDomain.Experience{}).
		Distinct("user_id").
		Pluck("user_id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}
