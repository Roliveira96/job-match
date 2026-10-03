package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/job-match/backend/internal/module/user/domain"
)

func TestNewEmailVerification(t *testing.T) {
	userID := "0197fabc-0000-7000-8000-000000000001"

	before := time.Now()
	verification, err := newEmailVerification(userID)
	after := time.Now()

	if err != nil {
		t.Fatalf("newEmailVerification() error = %v", err)
	}
	if verification.UserID != userID {
		t.Errorf("UserID = %s, want %s", verification.UserID, userID)
	}

	token, err := uuid.Parse(verification.Token)
	if err != nil {
		t.Fatalf("Token %q não é um UUID válido: %v", verification.Token, err)
	}
	if token.Version() != 7 {
		t.Errorf("Token version = %d, want 7 (UUIDv7)", token.Version())
	}

	if verification.ExpiresAt.Before(before.Add(verificationTokenTTL)) ||
		verification.ExpiresAt.After(after.Add(verificationTokenTTL)) {
		t.Errorf("ExpiresAt = %v, want ~%v após a criação", verification.ExpiresAt, verificationTokenTTL)
	}
}

func TestEmailVerificationExpired(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		expiresAt   time.Time
		wantExpired bool
	}{
		{
			name:        "token com data futura é válido",
			expiresAt:   now.Add(1 * time.Hour),
			wantExpired: false,
		},
		{
			name:        "token com data passada está expirado",
			expiresAt:   now.Add(-1 * time.Minute),
			wantExpired: true,
		},
		{
			name:        "token criado há mais de 24h está expirado",
			expiresAt:   now.Add(-25 * time.Hour).Add(verificationTokenTTL),
			wantExpired: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &domain.EmailVerification{ExpiresAt: tt.expiresAt}
			if got := v.Expired(now); got != tt.wantExpired {
				t.Errorf("Expired() = %v, want %v", got, tt.wantExpired)
			}
		})
	}
}
