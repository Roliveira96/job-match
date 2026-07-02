package domain

import "time"

// User representa o perfil local do usuário no sistema.
// O ID primário é UUIDv7 gerado pelo backend; KeycloakID é a referência no Identity Provider.
type User struct {
	ID            string    `gorm:"primaryKey;type:uuid" json:"id"`
	KeycloakID    string    `gorm:"uniqueIndex;not null" json:"-"`
	FirstName     string    `gorm:"not null" json:"first_name"`
	LastName      string    `gorm:"not null" json:"last_name"`
	Email         string    `gorm:"uniqueIndex;not null" json:"email"`
	AvatarURL     string    `json:"avatar_url"`
	EmailVerified bool      `gorm:"default:false" json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "project-manager.users"
}

// Profile representa informações adicionais do perfil do candidato.
type Profile struct {
	ID           string    `gorm:"primaryKey;type:uuid" json:"id"`
	UserID       string    `gorm:"uniqueIndex;not null" json:"user_id"`
	Bio          string    `json:"bio"`
	Title        string    `json:"title"`
	GithubURL    string    `json:"github_url"`
	LinkedinURL  string    `json:"linkedin_url"`
	PortfolioURL string    `json:"portfolio_url"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Profile) TableName() string {
	return "project-manager.profiles"
}

// Experience representa o histórico profissional em um período fechado.
type Experience struct {
	ID           string       `gorm:"primaryKey;type:uuid" json:"id"`
	UserID       string       `gorm:"not null" json:"user_id"`
	Company      string       `gorm:"not null" json:"company"`
	Role         string       `gorm:"not null" json:"role"`
	StartDate    time.Time    `gorm:"not null" json:"start_date"`
	EndDate      *time.Time   `json:"end_date"`
	Technologies []Technology `gorm:"many2many:project-manager.experience_technologies;joinForeignKey:ExperienceID;JoinReferences:TechnologyID" json:"technologies"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

func (Experience) TableName() string {
	return "project-manager.experiences"
}

// Technology representa uma tecnologia ou competência do ecossistema.
type Technology struct {
	ID   string `gorm:"primaryKey;type:uuid" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

func (Technology) TableName() string {
	return "project-manager.technologies"
}
