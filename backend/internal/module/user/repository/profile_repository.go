package repository

import (
	"context"

	"github.com/job-match/backend/internal/module/user/domain"
	"gorm.io/gorm"
)

type ProfileRepository interface {
	SaveProfile(ctx context.Context, tx *gorm.DB, profile *domain.Profile) error
	GetProfileByUserID(ctx context.Context, userID string) (*domain.Profile, error)
	DeleteExperiencesByUserID(ctx context.Context, tx *gorm.DB, userID string) error
	CreateExperiences(ctx context.Context, tx *gorm.DB, experiences []domain.Experience) error
	GetExperiencesByUserID(ctx context.Context, userID string) ([]domain.Experience, error)
	FindTechnologiesByNames(ctx context.Context, names []string) ([]domain.Technology, error)
}

type profileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
	return &profileRepository{db: db}
}

func (r *profileRepository) SaveProfile(ctx context.Context, tx *gorm.DB, profile *domain.Profile) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Save(profile).Error
}

func (r *profileRepository) GetProfileByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	var profile domain.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *profileRepository) DeleteExperiencesByUserID(ctx context.Context, tx *gorm.DB, userID string) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	// Deletes from experiences. CASCADE delete on experience_technologies will trigger automatically.
	return db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.Experience{}).Error
}

func (r *profileRepository) CreateExperiences(ctx context.Context, tx *gorm.DB, experiences []domain.Experience) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	for i := range experiences {
		// Save experience. GORM will automatically insert junction table records since Technologies is populated.
		if err := db.WithContext(ctx).Create(&experiences[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *profileRepository) GetExperiencesByUserID(ctx context.Context, userID string) ([]domain.Experience, error) {
	var experiences []domain.Experience
	// Preload Technologies so we get the associated stacks
	err := r.db.WithContext(ctx).Preload("Technologies").Where("user_id = ?", userID).Order("start_date desc").Find(&experiences).Error
	if err != nil {
		return nil, err
	}
	return experiences, nil
}

func (r *profileRepository) FindTechnologiesByNames(ctx context.Context, names []string) ([]domain.Technology, error) {
	var technologies []domain.Technology
	err := r.db.WithContext(ctx).Where("name IN ?", names).Find(&technologies).Error
	if err != nil {
		return nil, err
	}
	return technologies, nil
}
