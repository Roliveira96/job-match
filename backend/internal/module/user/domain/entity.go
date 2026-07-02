package domain

import "time"

// User representa o perfil local do usuário no sistema.
// O ID primário é UUIDv7 gerado pelo backend; KeycloakID é a referência no Identity Provider.
type User struct {
	ID            string    `gorm:"primaryKey;type:uuid"`
	KeycloakID    string    `gorm:"uniqueIndex;not null"`
	FirstName     string    `gorm:"not null"`
	LastName      string    `gorm:"not null"`
	Email         string    `gorm:"uniqueIndex;not null"`
	AvatarURL     string
	EmailVerified bool      `gorm:"default:false"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (User) TableName() string {
	return "project-manager.users"
}

// Profile representa informações adicionais do perfil do candidato.
type Profile struct {
	ID           string    `gorm:"primaryKey;type:uuid"`
	UserID       string    `gorm:"uniqueIndex;not null"`
	Bio          string
	Title        string
	GithubURL    string
	LinkedinURL  string
	PortfolioURL string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Profile) TableName() string {
	return "project-manager.profiles"
}

// Experience representa o histórico profissional em um período fechado.
type Experience struct {
	ID           string       `gorm:"primaryKey;type:uuid"`
	UserID       string       `gorm:"not null"`
	Company      string       `gorm:"not null"`
	Role         string       `gorm:"not null"`
	StartDate    time.Time    `gorm:"not null"`
	EndDate      *time.Time
	Technologies []Technology `gorm:"many2many:project-manager.experience_technologies;joinForeignKey:ExperienceID;JoinReferences:TechnologyID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Experience) TableName() string {
	return "project-manager.experiences"
}

// Technology representa uma tecnologia ou competência do ecossistema.
type Technology struct {
	ID   string `gorm:"primaryKey;type:uuid"`
	Name string `gorm:"uniqueIndex;not null"`
}

func (Technology) TableName() string {
	return "project-manager.technologies"
}
