package domain

import (
	"time"

	userDomain "github.com/job-match/backend/internal/module/user/domain"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusClosed    = "closed"

	WorkModelRemote = "remote"
	WorkModelHybrid = "hybrid"
	WorkModelOnsite = "onsite"
)

// Job representa uma vaga publicada por uma empresa, com os critérios
// mínimos obrigatórios usados na triagem automatizada (fase 1 do funil).
type Job struct {
	ID           string           `gorm:"primaryKey;type:uuid" json:"id"`
	CompanyID    string           `gorm:"not null" json:"company_id"`
	Title        string           `gorm:"not null" json:"title"`
	Description  string           `json:"description"`
	WorkModel    string           `gorm:"not null;default:remote" json:"work_model"`
	SalaryMin    int              `gorm:"not null;default:0" json:"salary_min"`
	SalaryMax    int              `gorm:"not null;default:0" json:"salary_max"`
	Status       string           `gorm:"not null;default:draft" json:"status"`
	Requirements []JobRequirement `gorm:"foreignKey:JobID" json:"requirements"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

func (Job) TableName() string {
	return "project-manager.jobs"
}

// JobRequirement vincula uma tecnologia exigida à vaga com o tempo líquido
// mínimo de experiência (em meses) usado na triagem.
type JobRequirement struct {
	JobID        string                `gorm:"primaryKey;type:uuid" json:"job_id"`
	TechnologyID string                `gorm:"primaryKey;type:uuid" json:"technology_id"`
	MinMonths    int                   `gorm:"not null;default:0" json:"min_months"`
	Technology   userDomain.Technology `gorm:"foreignKey:TechnologyID" json:"technology"`
}

func (JobRequirement) TableName() string {
	return "project-manager.job_requirements"
}
