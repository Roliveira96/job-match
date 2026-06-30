package domain

import "time"

// User representa o perfil local do usuário no sistema.
// O ID primário é UUIDv7 gerado pelo backend; KeycloakID é a referência no Identity Provider.
type User struct {
	ID               string    `gorm:"primaryKey;type:uuid"`
	KeycloakID       string    `gorm:"uniqueIndex;not null"`
	FirstName        string    `gorm:"not null"`
	LastName         string    `gorm:"not null"`
	Email            string    `gorm:"uniqueIndex;not null"`
	AvatarURL        string
	EmailVerified    bool      `gorm:"default:false"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (User) TableName() string {
	return "project-manager.users"
}
