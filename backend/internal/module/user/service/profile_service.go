package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/repository"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UpdateExperienceInput struct {
	Company      string     `json:"company"`
	Role         string     `json:"role"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      *time.Time `json:"end_date"`
	Technologies []string   `json:"technologies"`
}

type UpdateProfileInput struct {
	UserID       string                  `json:"-"`
	Bio          string                  `json:"bio"`
	Title        string                  `json:"title"`
	GithubURL    string                  `json:"github_url"`
	LinkedinURL  string                  `json:"linkedin_url"`
	PortfolioURL string                  `json:"portfolio_url"`
	Experiences  []UpdateExperienceInput `json:"experiences"`
}

type UpdateProfileOutput struct {
	Profile           *domain.Profile          `json:"profile"`
	Experiences       []domain.Experience      `json:"experiences"`
	LiquidExperiences map[string]float64       `json:"liquid_experiences"`
}

type ProfileService struct {
	db     *gorm.DB
	repo   repository.ProfileRepository
	rdb    *redis.Client
	logger *zap.Logger
}

func NewProfileService(
	db *gorm.DB,
	repo repository.ProfileRepository,
	rdb *redis.Client,
	logger *zap.Logger,
) *ProfileService {
	return &ProfileService{
		db:     db,
		repo:   repo,
		rdb:    rdb,
		logger: logger,
	}
}

type Interval struct {
	Start time.Time
	End   time.Time
}

func (s *ProfileService) UpdateProfile(ctx context.Context, input UpdateProfileInput) (*UpdateProfileOutput, error) {
	// 1. Cronology validation
	for _, exp := range input.Experiences {
		if exp.EndDate != nil && exp.EndDate.Before(exp.StartDate) {
			return nil, errors.New("end date cannot be before start date")
		}
	}

	// 2. Validate technologies and collect unique names
	techNamesMap := make(map[string]bool)
	var techNames []string
	for _, exp := range input.Experiences {
		for _, tech := range exp.Technologies {
			if !techNamesMap[tech] {
				techNamesMap[tech] = true
				techNames = append(techNames, tech)
			}
		}
	}

	var validTechs []domain.Technology
	if len(techNames) > 0 {
		var err error
		validTechs, err = s.repo.FindTechnologiesByNames(ctx, techNames)
		if err != nil {
			return nil, fmt.Errorf("failed to query technologies: %w", err)
		}
		
		// Build map for verification
		validTechMap := make(map[string]domain.Technology)
		for _, tech := range validTechs {
			validTechMap[tech.Name] = tech
		}
		
		// Check that all input technologies exist in DB
		for _, name := range techNames {
			if _, ok := validTechMap[name]; !ok {
				return nil, fmt.Errorf("technology not allowed: %s", name)
			}
		}
	}

	// Map to lookup technologies by name easily
	techLookup := make(map[string]domain.Technology)
	for _, t := range validTechs {
		techLookup[t.Name] = t
	}

	// 3. Database Transaction
	var profile *domain.Profile
	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 3a. Save or Update Profile
		existingProfile, err := s.repo.GetProfileByUserID(ctx, input.UserID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("check existing profile: %w", err)
		}

		profileID := ""
		if existingProfile != nil {
			profileID = existingProfile.ID
		} else {
			uid, err := uuid.NewV7()
			if err != nil {
				return fmt.Errorf("generate profile uuid: %w", err)
			}
			profileID = uid.String()
		}

		profile = &domain.Profile{
			ID:           profileID,
			UserID:       input.UserID,
			Bio:          input.Bio,
			Title:        input.Title,
			GithubURL:    input.GithubURL,
			LinkedinURL:  input.LinkedinURL,
			PortfolioURL: input.PortfolioURL,
		}

		if err := s.repo.SaveProfile(ctx, tx, profile); err != nil {
			return fmt.Errorf("save profile: %w", err)
		}

		// 3b. Delete existing experiences
		if err := s.repo.DeleteExperiencesByUserID(ctx, tx, input.UserID); err != nil {
			return fmt.Errorf("delete old experiences: %w", err)
		}

		// 3c. Insert new experiences
		var experiences []domain.Experience
		for _, expInput := range input.Experiences {
			expID, err := uuid.NewV7()
			if err != nil {
				return fmt.Errorf("generate experience uuid: %w", err)
			}

			// Associate technologies
			var associatedTechs []domain.Technology
			for _, tName := range expInput.Technologies {
				associatedTechs = append(associatedTechs, techLookup[tName])
			}

			exp := domain.Experience{
				ID:           expID.String(),
				UserID:       input.UserID,
				Company:      expInput.Company,
				Role:         expInput.Role,
				StartDate:    expInput.StartDate,
				EndDate:      expInput.EndDate,
				Technologies: associatedTechs,
			}
			experiences = append(experiences, exp)
		}

		if len(experiences) > 0 {
			if err := s.repo.CreateExperiences(ctx, tx, experiences); err != nil {
				return fmt.Errorf("create experiences: %w", err)
			}
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	// 4. Reload full profile & preloaded experiences from DB to ensure consistency
	fullExperiences, err := s.repo.GetExperiencesByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to load saved experiences: %w", err)
	}

	// 5. Calculate liquid experience for each technology
	liquidExp := s.CalculateLiquidExperience(fullExperiences)

	output := &UpdateProfileOutput{
		Profile:           profile,
		Experiences:       fullExperiences,
		LiquidExperiences: liquidExp,
	}

	// 6. Update cache in Redis
	s.updateCache(ctx, input.UserID, output)

	return output, nil
}

func (s *ProfileService) CalculateLiquidExperience(experiences []domain.Experience) map[string]float64 {
	techIntervals := make(map[string][]Interval)
	for _, exp := range experiences {
		end := time.Now()
		if exp.EndDate != nil {
			end = *exp.EndDate
		}
		interval := Interval{Start: exp.StartDate, End: end}
		if interval.End.Before(interval.Start) {
			continue
		}
		for _, tech := range exp.Technologies {
			techIntervals[tech.Name] = append(techIntervals[tech.Name], interval)
		}
	}

	liquidMonths := make(map[string]float64)
	for techName, intervals := range techIntervals {
		// Sort by Start time
		sort.Slice(intervals, func(i, j int) bool {
			return intervals[i].Start.Before(intervals[j].Start)
		})

		// Merge overlapping intervals
		var merged []Interval
		for _, current := range intervals {
			if len(merged) == 0 {
				merged = append(merged, current)
				continue
			}
			last := &merged[len(merged)-1]
			if current.Start.Before(last.End) || current.Start.Equal(last.End) {
				if current.End.After(last.End) {
					last.End = current.End
				}
			} else {
				merged = append(merged, current)
			}
		}

		// Sum up total duration in months
		var totalDays float64
		for _, interval := range merged {
			totalDays += interval.End.Sub(interval.Start).Hours() / 24.0
		}
		
		// Convert days to average months (30.44 days per month)
		months := totalDays / 30.44
		if months < 0 {
			months = 0
		}
		liquidMonths[techName] = months
	}

	return liquidMonths
}

func (s *ProfileService) updateCache(ctx context.Context, userID string, data *UpdateProfileOutput) {
	cacheKey := fmt.Sprintf("profile:%s", userID)
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		s.logger.Error("failed to marshal profile data for cache", zap.String("userID", userID), zap.Error(err))
		return
	}

	err = s.rdb.Set(ctx, cacheKey, string(jsonBytes), 0).Err()
	if err != nil {
		s.logger.Error("failed to update Redis cache", zap.String("key", cacheKey), zap.Error(err))
		// Fallback: force delete old cache to avoid serving stale data
		s.rdb.Del(ctx, cacheKey)
	}
}
