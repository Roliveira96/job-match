package domain

import (
	"time"

	jobDomain "github.com/job-match/backend/internal/module/job/domain"
)

const (
	StatusPrematched = "prematched" // passou na triagem automatizada (fase 1)
	StatusMatched    = "matched"    // interesse mútuo (fase 2)
	StatusRejected   = "rejected"   // descartado por uma das partes

	ActionPending = "pending"
	ActionLiked   = "liked"
	ActionSkipped = "skipped"
)

// JobMatch representa a posição de um candidato no funil de uma vaga.
// Criado pela triagem automatizada; evolui conforme as ações de empresa e candidato.
type JobMatch struct {
	ID              string        `gorm:"primaryKey;type:uuid" json:"id"`
	JobID           string        `gorm:"not null;uniqueIndex:idx_job_user" json:"job_id"`
	UserID          string        `gorm:"not null;uniqueIndex:idx_job_user" json:"user_id"`
	Score           int           `gorm:"not null;default:0" json:"score"`
	Status          string        `gorm:"not null;default:prematched" json:"status"`
	CompanyAction   string        `gorm:"not null;default:pending" json:"company_action"`
	CandidateAction string        `gorm:"not null;default:pending" json:"candidate_action"`
	Job             jobDomain.Job `gorm:"foreignKey:JobID" json:"job"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

func (JobMatch) TableName() string {
	return "project-manager.job_matches"
}
