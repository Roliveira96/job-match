package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/infra/messaging"
	companyRepo "github.com/job-match/backend/internal/module/company/repository"
	jobDomain "github.com/job-match/backend/internal/module/job/domain"
	jobRepo "github.com/job-match/backend/internal/module/job/repository"
	"github.com/job-match/backend/internal/module/match/domain"
	"github.com/job-match/backend/internal/module/match/repository"
	userRepo "github.com/job-match/backend/internal/module/user/repository"
	userService "github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PrematchMinScore é o percentual mínimo de critérios atendidos para o
// candidato entrar no funil da vaga (fase 1 — triagem automatizada).
const PrematchMinScore = 50

const matchCreatedSubject = "jobmatch.match.created"

type RequirementCheck struct {
	Technology      string  `json:"technology"`
	MinMonths       int     `json:"min_months"`
	CandidateMonths float64 `json:"candidate_months"`
	Met             bool    `json:"met"`
}

// CandidateCard é o perfil exibido no componente de swipe da empresa.
type CandidateCard struct {
	UserID            string             `json:"user_id"`
	FirstName         string             `json:"first_name"`
	LastName          string             `json:"last_name"`
	AvatarURL         string             `json:"avatar_url"`
	Title             string             `json:"title"`
	Bio               string             `json:"bio"`
	Score             int                `json:"score"`
	Status            string             `json:"status"`
	CompanyAction     string             `json:"company_action"`
	CandidateAction   string             `json:"candidate_action"`
	LiquidExperiences map[string]float64 `json:"liquid_experiences"`
	Requirements      []RequirementCheck `json:"requirements"`
}

// JobCard é a vaga exibida no feed do candidato (lado dele do funil).
type JobCard struct {
	JobID        string             `json:"job_id"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	CompanyName  string             `json:"company_name"`
	WorkModel    string             `json:"work_model"`
	SalaryMin    int                `json:"salary_min"`
	SalaryMax    int                `json:"salary_max"`
	Score        int                `json:"score"`
	Status       string             `json:"status"`
	Requirements []RequirementCheck `json:"requirements"`
}

// Funnel agrupa o pipeline da vaga por estágio.
type Funnel struct {
	Screening []CandidateCard `json:"screening"` // prematch aguardando avaliação da empresa
	Liked     []CandidateCard `json:"liked"`     // empresa curtiu, aguardando o candidato
	Matched   []CandidateCard `json:"matched"`   // interesse mútuo
	Rejected  []CandidateCard `json:"rejected"`  // descartados
}

type DecisionResult struct {
	Match   *domain.JobMatch `json:"match"`
	Matched bool             `json:"matched"`
}

type MatchService struct {
	repo        repository.MatchRepository
	jobs        jobRepo.JobRepository
	companies   companyRepo.CompanyRepository
	users       userRepo.UserRepository
	profiles    userRepo.ProfileRepository
	profileSvc  *userService.ProfileService
	nats        *messaging.Client
	logger      *zap.Logger
}

func NewMatchService(
	repo repository.MatchRepository,
	jobs jobRepo.JobRepository,
	companies companyRepo.CompanyRepository,
	users userRepo.UserRepository,
	profiles userRepo.ProfileRepository,
	profileSvc *userService.ProfileService,
	nats *messaging.Client,
	logger *zap.Logger,
) *MatchService {
	return &MatchService{
		repo:       repo,
		jobs:       jobs,
		companies:  companies,
		users:      users,
		profiles:   profiles,
		profileSvc: profileSvc,
		nats:       nats,
		logger:     logger,
	}
}

// computeScore compara o tempo líquido do candidato com os critérios da vaga.
func computeScore(requirements []jobDomain.JobRequirement, liquid map[string]float64) (int, []RequirementCheck) {
	if len(requirements) == 0 {
		return 100, nil
	}
	checks := make([]RequirementCheck, 0, len(requirements))
	met := 0
	for _, req := range requirements {
		months := liquid[req.Technology.Name]
		ok := months >= float64(req.MinMonths)
		if ok {
			met++
		}
		checks = append(checks, RequirementCheck{
			Technology:      req.Technology.Name,
			MinMonths:       req.MinMonths,
			CandidateMonths: math.Round(months*10) / 10,
			Met:             ok,
		})
	}
	score := int(math.Round(float64(met) / float64(len(requirements)) * 100))
	return score, checks
}

func (s *MatchService) liquidExperienceOf(ctx context.Context, userID string) (map[string]float64, error) {
	experiences, err := s.profiles.GetExperiencesByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load experiences: %w", err)
	}
	return s.profileSvc.CalculateLiquidExperience(experiences), nil
}

func newPrematch(jobID, userID string, score int) (domain.JobMatch, error) {
	uid, err := uuid.NewV7()
	if err != nil {
		return domain.JobMatch{}, fmt.Errorf("generate match uuid: %w", err)
	}
	return domain.JobMatch{
		ID:              uid.String(),
		JobID:           jobID,
		UserID:          userID,
		Score:           score,
		Status:          domain.StatusPrematched,
		CompanyAction:   domain.ActionPending,
		CandidateAction: domain.ActionPending,
	}, nil
}

// ScreenJob executa a varredura em lote (fase 1): compara todos os candidatos
// elegíveis com os critérios da vaga e pré-seleciona os compatíveis.
func (s *MatchService) ScreenJob(ctx context.Context, jobID string) error {
	job, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("find job: %w", err)
	}
	if job.Status != jobDomain.StatusPublished {
		return nil
	}

	userIDs, err := s.repo.ListCandidateUserIDs(ctx)
	if err != nil {
		return fmt.Errorf("list candidates: %w", err)
	}

	var prematches []domain.JobMatch
	for _, userID := range userIDs {
		liquid, err := s.liquidExperienceOf(ctx, userID)
		if err != nil {
			s.logger.Warn("skipping candidate on screening", zap.String("user_id", userID), zap.Error(err))
			continue
		}
		score, _ := computeScore(job.Requirements, liquid)
		if score < PrematchMinScore {
			continue
		}
		match, err := newPrematch(job.ID, userID, score)
		if err != nil {
			return err
		}
		prematches = append(prematches, match)
	}

	if err := s.repo.UpsertPrematches(ctx, prematches); err != nil {
		return fmt.Errorf("upsert prematches: %w", err)
	}
	s.logger.Info("job screening completed",
		zap.String("job_id", job.ID),
		zap.Int("candidates_scanned", len(userIDs)),
		zap.Int("prematched", len(prematches)),
	)
	return nil
}

// ScreenCandidate compara um candidato com todas as vagas publicadas.
// Chamado ao abrir o feed, garante que vagas novas apareçam sem depender de worker.
func (s *MatchService) ScreenCandidate(ctx context.Context, userID string) error {
	liquid, err := s.liquidExperienceOf(ctx, userID)
	if err != nil {
		return err
	}

	jobs, err := s.jobs.ListPublished(ctx)
	if err != nil {
		return fmt.Errorf("list published jobs: %w", err)
	}

	var prematches []domain.JobMatch
	for _, job := range jobs {
		score, _ := computeScore(job.Requirements, liquid)
		if score < PrematchMinScore {
			continue
		}
		match, err := newPrematch(job.ID, userID, score)
		if err != nil {
			return err
		}
		prematches = append(prematches, match)
	}
	return s.repo.UpsertPrematches(ctx, prematches)
}

// ownedJob garante que a vaga pertence à empresa do usuário autenticado.
func (s *MatchService) ownedJob(ctx context.Context, userID, jobID string) (*jobDomain.Job, error) {
	company, err := s.companies.FindByOwnerUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("user has no company")
		}
		return nil, fmt.Errorf("find company: %w", err)
	}
	job, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("job not found")
		}
		return nil, fmt.Errorf("find job: %w", err)
	}
	if job.CompanyID != company.ID {
		return nil, customerrors.ErrNotFound("job not found")
	}
	return job, nil
}

func (s *MatchService) candidateCard(ctx context.Context, job *jobDomain.Job, match domain.JobMatch) CandidateCard {
	card := CandidateCard{
		UserID:            match.UserID,
		Score:             match.Score,
		Status:            match.Status,
		CompanyAction:     match.CompanyAction,
		CandidateAction:   match.CandidateAction,
		LiquidExperiences: map[string]float64{},
	}

	if user, err := s.users.FindByID(ctx, match.UserID); err == nil {
		card.FirstName = user.FirstName
		card.LastName = user.LastName
		card.AvatarURL = user.AvatarURL
	}
	if profile, err := s.profiles.GetProfileByUserID(ctx, match.UserID); err == nil {
		card.Title = profile.Title
		card.Bio = profile.Bio
	}
	if liquid, err := s.liquidExperienceOf(ctx, match.UserID); err == nil {
		card.LiquidExperiences = liquid
		_, card.Requirements = computeScore(job.Requirements, liquid)
	}
	return card
}

// Queue retorna a fila de perfis prematchados ainda não avaliados pela empresa
// (alimenta o componente de swipe estilo Tinder).
func (s *MatchService) Queue(ctx context.Context, userID, jobID string) ([]CandidateCard, error) {
	job, err := s.ownedJob(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	// Garante que candidatos novos entrem no funil antes de montar a fila.
	if err := s.ScreenJob(ctx, jobID); err != nil {
		s.logger.Warn("on-demand screening failed", zap.String("job_id", jobID), zap.Error(err))
	}

	matches, err := s.repo.ListByJob(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}

	cards := []CandidateCard{}
	for _, match := range matches {
		if match.CompanyAction != domain.ActionPending || match.Status == domain.StatusRejected {
			continue
		}
		cards = append(cards, s.candidateCard(ctx, job, match))
	}
	return cards, nil
}

// GetFunnel retorna o pipeline completo da vaga agrupado por estágio.
func (s *MatchService) GetFunnel(ctx context.Context, userID, jobID string) (*Funnel, error) {
	job, err := s.ownedJob(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	matches, err := s.repo.ListByJob(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}

	funnel := &Funnel{
		Screening: []CandidateCard{},
		Liked:     []CandidateCard{},
		Matched:   []CandidateCard{},
		Rejected:  []CandidateCard{},
	}
	for _, match := range matches {
		card := s.candidateCard(ctx, job, match)
		switch {
		case match.Status == domain.StatusMatched:
			funnel.Matched = append(funnel.Matched, card)
		case match.Status == domain.StatusRejected:
			funnel.Rejected = append(funnel.Rejected, card)
		case match.CompanyAction == domain.ActionLiked:
			funnel.Liked = append(funnel.Liked, card)
		default:
			funnel.Screening = append(funnel.Screening, card)
		}
	}
	return funnel, nil
}

// CompanyDecide registra o like/skip da empresa sobre um candidato do funil.
func (s *MatchService) CompanyDecide(ctx context.Context, userID, jobID, candidateID, action string) (*DecisionResult, error) {
	if action != domain.ActionLiked && action != domain.ActionSkipped {
		return nil, customerrors.ErrBadRequest("action must be liked or skipped")
	}

	job, err := s.ownedJob(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	match, err := s.repo.FindByJobAndUser(ctx, jobID, candidateID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("candidate is not in this job funnel")
		}
		return nil, fmt.Errorf("find match: %w", err)
	}

	match.CompanyAction = action
	s.resolveStatus(match)
	if err := s.repo.Save(ctx, match); err != nil {
		return nil, fmt.Errorf("save decision: %w", err)
	}

	if match.Status == domain.StatusMatched {
		s.publishMatchCreated(job, match)
	}
	return &DecisionResult{Match: match, Matched: match.Status == domain.StatusMatched}, nil
}

// CandidateDecide registra o like/skip do candidato sobre uma vaga do feed.
func (s *MatchService) CandidateDecide(ctx context.Context, userID, jobID, action string) (*DecisionResult, error) {
	if action != domain.ActionLiked && action != domain.ActionSkipped {
		return nil, customerrors.ErrBadRequest("action must be liked or skipped")
	}

	match, err := s.repo.FindByJobAndUser(ctx, jobID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerrors.ErrNotFound("job is not in your funnel")
		}
		return nil, fmt.Errorf("find match: %w", err)
	}

	match.CandidateAction = action
	s.resolveStatus(match)
	if err := s.repo.Save(ctx, match); err != nil {
		return nil, fmt.Errorf("save decision: %w", err)
	}

	if match.Status == domain.StatusMatched {
		if job, err := s.jobs.FindByID(ctx, jobID); err == nil {
			s.publishMatchCreated(job, match)
		}
	}
	return &DecisionResult{Match: match, Matched: match.Status == domain.StatusMatched}, nil
}

// resolveStatus deriva o estágio do funil a partir das ações das duas partes.
func (s *MatchService) resolveStatus(match *domain.JobMatch) {
	switch {
	case match.CompanyAction == domain.ActionSkipped || match.CandidateAction == domain.ActionSkipped:
		match.Status = domain.StatusRejected
	case match.CompanyAction == domain.ActionLiked && match.CandidateAction == domain.ActionLiked:
		match.Status = domain.StatusMatched
	default:
		match.Status = domain.StatusPrematched
	}
}

func (s *MatchService) jobCard(ctx context.Context, match domain.JobMatch, liquid map[string]float64) JobCard {
	card := JobCard{
		JobID:       match.JobID,
		Title:       match.Job.Title,
		Description: match.Job.Description,
		WorkModel:   match.Job.WorkModel,
		SalaryMin:   match.Job.SalaryMin,
		SalaryMax:   match.Job.SalaryMax,
		Score:       match.Score,
		Status:      match.Status,
	}
	if company, err := s.companies.FindByID(ctx, match.Job.CompanyID); err == nil {
		card.CompanyName = company.Name
	}
	_, card.Requirements = computeScore(match.Job.Requirements, liquid)
	return card
}

// CandidateFeed lista as vagas em que o candidato passou na triagem e ainda
// não decidiu (lado do candidato no funil).
func (s *MatchService) CandidateFeed(ctx context.Context, userID string) ([]JobCard, error) {
	if err := s.ScreenCandidate(ctx, userID); err != nil {
		s.logger.Warn("on-demand candidate screening failed", zap.String("user_id", userID), zap.Error(err))
	}

	matches, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}

	liquid, err := s.liquidExperienceOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	cards := []JobCard{}
	for _, match := range matches {
		if match.CandidateAction != domain.ActionPending || match.Status == domain.StatusRejected {
			continue
		}
		if match.Job.Status != jobDomain.StatusPublished {
			continue
		}
		cards = append(cards, s.jobCard(ctx, match, liquid))
	}
	return cards, nil
}

// CandidateMatches lista os matches mútuos do candidato (fila ativa de recrutamento).
func (s *MatchService) CandidateMatches(ctx context.Context, userID string) ([]JobCard, error) {
	matches, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}

	liquid, err := s.liquidExperienceOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	cards := []JobCard{}
	for _, match := range matches {
		if match.Status != domain.StatusMatched {
			continue
		}
		cards = append(cards, s.jobCard(ctx, match, liquid))
	}
	return cards, nil
}

// publishMatchCreated emite o evento assíncrono de match mútuo (fase 2 do funil).
func (s *MatchService) publishMatchCreated(job *jobDomain.Job, match *domain.JobMatch) {
	s.logger.Info("mutual match created",
		zap.String("job_id", match.JobID),
		zap.String("user_id", match.UserID),
	)
	if s.nats == nil || s.nats.Conn == nil {
		return
	}
	payload, err := json.Marshal(map[string]string{
		"match_id":   match.ID,
		"job_id":     match.JobID,
		"user_id":    match.UserID,
		"company_id": job.CompanyID,
	})
	if err != nil {
		return
	}
	if err := s.nats.Conn.Publish(matchCreatedSubject, payload); err != nil {
		s.logger.Error("failed to publish match event", zap.Error(err))
	}
}
