package domain

import "time"

// Company representa a empresa criada por um usuário recrutador.
// Cada usuário pode ser dono de uma única empresa (owner_user_id UNIQUE).
type Company struct {
	ID          string    `gorm:"primaryKey;type:uuid" json:"id"`
	OwnerUserID string    `gorm:"uniqueIndex;not null" json:"owner_user_id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	WebsiteURL  string    `json:"website_url"`
	LogoURL     string    `json:"logo_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Company) TableName() string {
	return "project-manager.companies"
}
